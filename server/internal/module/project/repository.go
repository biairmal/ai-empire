package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/biairmal/go-sdk/lib/errorz"
	"github.com/biairmal/go-sdk/lib/repository"
	reposql "github.com/biairmal/go-sdk/lib/repository/sql"
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/platform/apierr"
	"github.com/biairmal/ai-empire/server/internal/platform/database"
	"github.com/biairmal/ai-empire/server/internal/platform/scope"
)

// Repository stores clients and projects. Every call is limited to the
// caller's tenant; a row outside it is not found. Calls join the context
// transaction when there is one.
type Repository struct {
	db *sqlkit.DB
}

// NewRepository returns the SQL Repository over db.
func NewRepository(db *sqlkit.DB) *Repository {
	return &Repository{db: db}
}

const (
	clientColumns  = `id, tenant_id, name, version, created_at, updated_at`
	projectColumns = `id, tenant_id, client_id, name, start_mode, merge_approval_required, max_attempts,
		model_credential_id, version, created_at, updated_at`
)

type scanner interface{ Scan(dest ...any) error }

// CreateClient inserts a client in the caller's tenant, created by the caller.
func (r *Repository) CreateClient(ctx context.Context, name string) (*Client, error) {
	tenant, creator, err := tenantAndCaller(ctx)
	if err != nil {
		return nil, err
	}
	return scanClient(database.Leader(ctx, r.db).QueryRowContext(ctx,
		`INSERT INTO client (tenant_id, created_by, name) VALUES ($1, $2, $3) RETURNING `+clientColumns,
		tenant, creator, name))
}

// tenantAndCaller is the caller's tenant and user ID, for a new row.
func tenantAndCaller(ctx context.Context) (tenant, caller uuid.UUID, err error) {
	if tenant, err = scope.Tenant(ctx); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	caller, err = scope.Owner(ctx)
	return tenant, caller, err
}

// GetClient returns one client, or errorz.NotFound.
func (r *Repository) GetClient(ctx context.Context, id uuid.UUID) (*Client, error) {
	return getRow(ctx, r.db, "client", clientColumns, id, scanClient)
}

// ListClients returns one page of clients and the total.
func (r *Repository) ListClients(ctx context.Context, opts *repository.ListOptions) ([]*Client, int64, error) {
	return listRows(ctx, r.db, "client", clientColumns, opts, scanClient)
}

// RenameClient sets the client's name provided its version is still version.
func (r *Repository) RenameClient(ctx context.Context, id uuid.UUID, version int, name string) (*Client, error) {
	return updateRow(ctx, r.db, "client", clientColumns, id, version, []string{"name"}, []any{name}, scanClient)
}

// CreateProject inserts a project in the caller's tenant, created by the caller.
func (r *Repository) CreateProject(ctx context.Context, p *projectValues) (*Project, error) {
	tenant, creator, err := tenantAndCaller(ctx)
	if err != nil {
		return nil, err
	}
	return scanProject(database.Leader(ctx, r.db).QueryRowContext(ctx,
		`INSERT INTO project (tenant_id, created_by, client_id, name, start_mode, merge_approval_required, max_attempts)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+projectColumns,
		tenant, creator, p.ClientID, p.Name, p.StartMode, p.MergeApprovalRequired, p.MaxAttempts))
}

// GetProject returns one project, or errorz.NotFound.
func (r *Repository) GetProject(ctx context.Context, id uuid.UUID) (*Project, error) {
	return getRow(ctx, r.db, "project", projectColumns, id, scanProject)
}

// ListProjects returns one page of projects and the total.
func (r *Repository) ListProjects(ctx context.Context, opts *repository.ListOptions) ([]*Project, int64, error) {
	return listRows(ctx, r.db, "project", projectColumns, opts, scanProject)
}

// UpdateProject writes the patch's columns provided the project's version is
// still version.
func (r *Repository) UpdateProject(ctx context.Context, id uuid.UUID, version int, p *Patch) (*Project, error) {
	var cols []string
	var vals []any
	add := func(col string, v any) { cols, vals = append(cols, col), append(vals, v) }
	if p.Name != nil {
		add("name", *p.Name)
	}
	if p.StartMode != nil {
		add("start_mode", *p.StartMode)
	}
	if p.MergeApprovalRequired != nil {
		add("merge_approval_required", *p.MergeApprovalRequired)
	}
	if p.MaxAttempts != nil {
		add("max_attempts", *p.MaxAttempts)
	}
	if p.ModelCredentialID != nil {
		add("model_credential_id", *p.ModelCredentialID)
	}
	return updateRow(ctx, r.db, "project", projectColumns, id, version, cols, vals, scanProject)
}

// getRow reads one row of table by id in the caller's tenant.
func getRow[T any](
	ctx context.Context, db *sqlkit.DB, table, columns string, id uuid.UUID, scan func(scanner) (*T, error),
) (*T, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, err
	}
	// table and columns are package constants, never input.
	// nosemgrep: go.lang.security.audit.database.string-formatted-query.string-formatted-query
	return scan(database.Leader(ctx, db).QueryRowContext(ctx,
		`SELECT `+columns+` FROM `+table+` WHERE id = $1 AND tenant_id = $2`, id, tenant))
}

// updateRow sets cols to vals and bumps the version, provided the stored
// version is still version: NotFound when the row is not in the tenant,
// VERSION_CONFLICT when it is there with another version.
func updateRow[T any](
	ctx context.Context, db *sqlkit.DB, table, columns string, id uuid.UUID, version int,
	cols []string, vals []any, scan func(scanner) (*T, error),
) (*T, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, err
	}
	args := []any{id, tenant, version}
	sets := []string{"version = version + 1", "updated_at = now()"}
	for i, c := range cols {
		args = append(args, vals[i])
		sets = append(sets, fmt.Sprintf("%s = $%d", c, len(args)))
	}
	// table, columns and cols are package constants, never input.
	// nosemgrep: go.lang.security.audit.database.string-formatted-query.string-formatted-query
	row, err := scan(database.Leader(ctx, db).QueryRowContext(ctx, `UPDATE `+table+` SET `+strings.Join(sets, ", ")+
		` WHERE id = $1 AND tenant_id = $2 AND version = $3 RETURNING `+columns, args...))
	if !errors.Is(err, errorz.ErrNotFound) {
		return row, err
	}
	if _, err := getRow(ctx, db, table, columns, id, scan); err != nil {
		return nil, err
	}
	return nil, apierr.New(apierr.ReasonVersionConflict)
}

// listRows returns one page of table in the caller's tenant, ordered by opts
// (name by default) and then id, so pages keep one order.
func listRows[T any](
	ctx context.Context, db *sqlkit.DB, table, columns string, opts *repository.ListOptions,
	scan func(scanner) (*T, error),
) (out []*T, total int64, err error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, 0, err
	}
	conn := database.Leader(ctx, db)
	// nosemgrep: go.lang.security.audit.database.string-formatted-query.string-formatted-query
	err = conn.QueryRowContext(ctx, `SELECT count(*) FROM `+table+` WHERE tenant_id = $1`, tenant).Scan(&total)
	if err != nil {
		return nil, 0, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage(table + ": count")
	}
	order := reposql.BuildOrderByClause(opts.Sorts)
	if order == "" {
		order = "ORDER BY name"
	}
	page, pageArgs := reposql.BuildPaginationClause(reposql.Postgres{}, opts.Pagination, 1)
	// nosemgrep: go.lang.security.audit.database.string-formatted-query.string-formatted-query
	rs, err := conn.QueryContext(ctx, `SELECT `+columns+` FROM `+table+` WHERE tenant_id = $1 `+order+`, id `+page,
		append([]any{tenant}, pageArgs...)...)
	if err != nil {
		return nil, 0, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage(table + ": list")
	}
	defer func() { _ = rs.Close() }()
	for rs.Next() {
		v, err := scan(rs)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, v)
	}
	if err := rs.Err(); err != nil {
		return nil, 0, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage(table + ": list rows")
	}
	return out, total, nil
}

func scanClient(row scanner) (*Client, error) {
	var c Client
	err := row.Scan(&c.ID, &c.TenantID, &c.Name, &c.Version, &c.CreatedAt, &c.UpdatedAt)
	return &c, scanErr(err, "client")
}

func scanProject(row scanner) (*Project, error) {
	var p Project
	err := row.Scan(&p.ID, &p.TenantID, &p.ClientID, &p.Name, &p.StartMode, &p.MergeApprovalRequired, &p.MaxAttempts,
		&p.ModelCredentialID, &p.Version, &p.CreatedAt, &p.UpdatedAt)
	return &p, scanErr(err, "project")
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

const repoColumns = `id, tenant_id, project_id, clone_url, default_branch, stack, check_command, version,
	created_at, updated_at`

// CreateRepository inserts a repository in the caller's tenant, created by
// the caller.
func (r *Repository) CreateRepository(ctx context.Context, v *NewRepo) (*Repo, error) {
	tenant, creator, err := tenantAndCaller(ctx)
	if err != nil {
		return nil, err
	}
	return scanRepo(database.Leader(ctx, r.db).QueryRowContext(ctx,
		`INSERT INTO repository (tenant_id, created_by, project_id, clone_url, default_branch, stack, check_command)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+repoColumns,
		tenant, creator, v.ProjectID, v.CloneURL, v.DefaultBranch, v.Stack, v.CheckCommand))
}

// RepositoryExists reports whether the project already has cloneURL.
func (r *Repository) RepositoryExists(ctx context.Context, projectID uuid.UUID, cloneURL string) (bool, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return false, err
	}
	var ok bool
	err = database.Leader(ctx, r.db).QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM repository WHERE project_id = $1 AND clone_url = $2 AND tenant_id = $3)`,
		projectID, cloneURL, tenant).Scan(&ok)
	if err != nil {
		return false, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("repository: lookup")
	}
	return ok, nil
}

// ListRepositories returns every repository of the project, by clone URL.
func (r *Repository) ListRepositories(ctx context.Context, projectID uuid.UUID) ([]*Repo, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, err
	}
	rs, err := database.Leader(ctx, r.db).QueryContext(ctx,
		`SELECT `+repoColumns+` FROM repository WHERE project_id = $1 AND tenant_id = $2 ORDER BY clone_url`,
		projectID, tenant)
	if err != nil {
		return nil, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("repository: list")
	}
	defer func() { _ = rs.Close() }()
	out := []*Repo{}
	for rs.Next() {
		v, err := scanRepo(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if err := rs.Err(); err != nil {
		return nil, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("repository: list rows")
	}
	return out, nil
}

func scanRepo(row scanner) (*Repo, error) {
	var v Repo
	err := row.Scan(&v.ID, &v.TenantID, &v.ProjectID, &v.CloneURL, &v.DefaultBranch, &v.Stack, &v.CheckCommand,
		&v.Version, &v.CreatedAt, &v.UpdatedAt)
	return &v, scanErr(err, "repository")
}
