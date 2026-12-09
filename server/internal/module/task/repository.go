package task

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/biairmal/go-sdk/lib/errorz"
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/platform/database"
	"github.com/biairmal/ai-empire/server/internal/platform/scope"
)

// Repository stores tasks. Every call is limited to the caller's tenant; a
// row outside it is not found. Calls join the context transaction.
type Repository struct {
	db *sqlkit.DB
}

// NewRepository returns the SQL Repository over db.
func NewRepository(db *sqlkit.DB) *Repository {
	return &Repository{db: db}
}

const taskColumns = `id, tenant_id, project_id, repository_id, title, brief, priority, status, held_by, run_mode,
	version, created_at, updated_at`

type scanner interface{ Scan(dest ...any) error }

func scanTask(row scanner) (*Task, error) {
	var t Task
	err := row.Scan(&t.ID, &t.TenantID, &t.ProjectID, &t.RepositoryID, &t.Title, &t.Brief, &t.Priority, &t.Status,
		&t.HeldBy, &t.RunMode, &t.Version, &t.CreatedAt, &t.UpdatedAt)
	return &t, scanErr(err, "task")
}

// scanErr maps no rows to errorz.NotFound and anything else to a 500.
func scanErr(err error, what string) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, sql.ErrNoRows):
		return errorz.NotFound().WithMessage(what + ": not found")
	default:
		return errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage(what + ": scan")
	}
}

// StartModeOf returns the start mode of the project, provided repositoryID is
// one of its repositories; errorz.NotFound otherwise.
//
// shortcut: reads project and repository rows directly instead of through a port; the composite foreign key
// already ties the tables together, move to a port when project's tables change shape.
func (r *Repository) StartModeOf(ctx context.Context, projectID, repositoryID uuid.UUID) (string, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return "", err
	}
	var mode string
	err = database.Leader(ctx, r.db).QueryRowContext(ctx,
		`SELECT p.start_mode FROM repository r JOIN project p ON p.id = r.project_id AND p.tenant_id = r.tenant_id
		 WHERE r.id = $1 AND r.project_id = $2 AND r.tenant_id = $3`, repositoryID, projectID, tenant).Scan(&mode)
	return mode, scanErr(err, "repository")
}

// Create inserts a backlog task in the caller's tenant, created by the caller.
func (r *Repository) Create(ctx context.Context, v *NewTask) (*Task, error) {
	tenant, creator, err := tenantAndCaller(ctx)
	if err != nil {
		return nil, err
	}
	return scanTask(database.Leader(ctx, r.db).QueryRowContext(ctx,
		`INSERT INTO task (tenant_id, created_by, project_id, repository_id, title, brief, priority, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, 'backlog') RETURNING `+taskColumns,
		tenant, creator, v.ProjectID, v.RepositoryID, v.Title, v.Brief, v.Priority))
}

func tenantAndCaller(ctx context.Context) (tenant, caller uuid.UUID, err error) {
	if tenant, err = scope.Tenant(ctx); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	caller, err = scope.Owner(ctx)
	return tenant, caller, err
}

// Get returns one task, or errorz.NotFound. With lock it holds the row until
// the transaction ends, so two actions on one task run one after the other.
func (r *Repository) Get(ctx context.Context, id uuid.UUID, lock bool) (*Task, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, err
	}
	q := `SELECT ` + taskColumns + ` FROM task WHERE id = $1 AND tenant_id = $2`
	if lock {
		q += ` FOR UPDATE`
	}
	return scanTask(database.Leader(ctx, r.db).QueryRowContext(ctx, q, id, tenant))
}

// SetState writes the state the transition function chose and bumps the version.
func (r *Repository) SetState(ctx context.Context, id uuid.UUID, s State) (*Task, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, err
	}
	return scanTask(database.Leader(ctx, r.db).QueryRowContext(ctx,
		`UPDATE task SET status = $3, held_by = $4, run_mode = $5, version = version + 1, updated_at = now()
		 WHERE id = $1 AND tenant_id = $2 RETURNING `+taskColumns,
		id, tenant, s.Status, s.HeldBy, s.RunMode))
}

// doneOnBoard caps the done column, which only grows; every other column shows all its tasks.
const doneOnBoard = 50

// Board returns the newest tasks that are not cancelled, with their project
// and repository, optionally only those of one project.
func (r *Repository) Board(ctx context.Context, projectID *uuid.UUID) ([]*Card, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, err
	}
	rs, err := database.Leader(ctx, r.db).QueryContext(ctx,
		`SELECT t.id, t.tenant_id, t.project_id, t.repository_id, t.title, t.brief, t.priority, t.status, t.held_by,
		        t.run_mode, t.version, t.created_at, t.updated_at, p.name, r.clone_url
		 FROM task t
		 JOIN project p ON p.id = t.project_id AND p.tenant_id = t.tenant_id
		 JOIN repository r ON r.id = t.repository_id AND r.tenant_id = t.tenant_id
		 WHERE t.tenant_id = $1 AND t.status <> 'cancelled' AND ($2::uuid IS NULL OR t.project_id = $2)
		   AND (t.status <> 'done' OR t.id IN (
		       SELECT d.id FROM task d WHERE d.tenant_id = $1 AND d.status = 'done'
		       AND ($2::uuid IS NULL OR d.project_id = $2) ORDER BY d.updated_at DESC LIMIT $3))
		 ORDER BY t.created_at DESC, t.id`, tenant, projectID, doneOnBoard)
	if err != nil {
		return nil, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("task: board")
	}
	defer func() { _ = rs.Close() }()
	out := []*Card{}
	for rs.Next() {
		var c Card
		t := &c.Task
		if err := rs.Scan(&t.ID, &t.TenantID, &t.ProjectID, &t.RepositoryID, &t.Title, &t.Brief, &t.Priority, &t.Status,
			&t.HeldBy, &t.RunMode, &t.Version, &t.CreatedAt, &t.UpdatedAt, &c.ProjectName, &c.CloneURL); err != nil {
			return nil, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("task: board scan")
		}
		out = append(out, &c)
	}
	if err := rs.Err(); err != nil {
		return nil, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("task: board rows")
	}
	return out, nil
}

// Audit returns the audit events of a task, oldest first.
func (r *Repository) Audit(ctx context.Context, id uuid.UUID) ([]*AuditEvent, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, err
	}
	rs, err := database.Leader(ctx, r.db).QueryContext(ctx,
		`SELECT actor_kind, actor_id, action, data, created_at FROM audit_event
		 WHERE tenant_id = $1 AND subject_type = 'task' AND subject_id = $2 ORDER BY id`, tenant, id)
	if err != nil {
		return nil, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("task: audit")
	}
	defer func() { _ = rs.Close() }()
	out := []*AuditEvent{}
	for rs.Next() {
		var a AuditEvent
		var raw []byte
		if err := rs.Scan(&a.ActorKind, &a.ActorID, &a.Action, &raw, &a.CreatedAt); err != nil {
			return nil, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("task: audit scan")
		}
		if err := json.Unmarshal(raw, &a.Data); err != nil {
			return nil, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("task: audit data")
		}
		out = append(out, &a)
	}
	if err := rs.Err(); err != nil {
		return nil, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("task: audit rows")
	}
	return out, nil
}
