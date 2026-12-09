package task

import (
	"context"
	"errors"

	"github.com/biairmal/go-sdk/lib/errorz"
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/biairmal/go-sdk/lib/tracer"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/platform/apierr"
	"github.com/biairmal/ai-empire/server/internal/platform/audit"
	"github.com/biairmal/ai-empire/server/internal/platform/database"
	"github.com/biairmal/ai-empire/server/internal/platform/tracing"
)

const (
	subjectTask   = "task"
	actionCreated = "created"
	actionStatus  = "status_changed"
	startModeAuto = "automatic"
)

// Service holds the task rules. Every status change goes through Transition
// and commits with its audit event in one transaction.
type Service struct {
	db   *sqlkit.DB
	repo *Repository
	tr   tracer.Tracer
}

// NewService returns a Service over db, starting spans with tr.
func NewService(db *sqlkit.DB, tr tracer.Tracer) *Service {
	return &Service{db: db, repo: NewRepository(db), tr: tr}
}

// Create stores a backlog task, then starts it when its project is
// automatic, in one transaction. A repository that is not in the project is a
// 400 on repository_id.
func (s *Service) Create(ctx context.Context, v *NewTask) (_ *Task, err error) {
	ctx, span := s.tr.Start(ctx, "task.create")
	defer func() { tracing.End(span, err) }()

	var out *Task
	err = database.WithTx(ctx, s.db, func(ctx context.Context) error {
		mode, err := s.repo.StartModeOf(ctx, v.ProjectID, v.RepositoryID)
		if errors.Is(err, errorz.ErrNotFound) {
			return badField("repository_id", "no such repository in this project")
		}
		if err != nil {
			return err
		}
		if out, err = s.repo.Create(ctx, v); err != nil {
			return err
		}
		if err := audit.Owner(ctx, s.db, subjectTask, out.ID, actionCreated, v); err != nil {
			return err
		}
		if mode == startModeAuto {
			out, err = s.applyLocked(ctx, out, EventStart)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Get returns one task.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (*Task, error) {
	return s.repo.Get(ctx, id, false)
}

// Apply makes ev happen to a task. An event the state machine refuses is a
// 409 ILLEGAL_TRANSITION.
func (s *Service) Apply(ctx context.Context, id uuid.UUID, ev Event) (_ *Task, err error) {
	ctx, span := s.tr.Start(ctx, "task."+string(ev))
	defer func() { tracing.End(span, err) }()

	var out *Task
	err = database.WithTx(ctx, s.db, func(ctx context.Context) error {
		cur, err := s.repo.Get(ctx, id, true)
		if err != nil {
			return err
		}
		out, err = s.applyLocked(ctx, cur, ev)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// applyLocked runs ev on cur, which the caller holds locked in a transaction,
// and audits the change.
func (s *Service) applyLocked(ctx context.Context, cur *Task, ev Event) (*Task, error) {
	next, err := Transition(cur.State, ev)
	if err != nil {
		var ill *IllegalTransitionError
		if errors.As(err, &ill) {
			return nil, apierr.WithMessage(apierr.ReasonIllegalTransition, ill.Error())
		}
		return nil, err
	}
	out, err := s.repo.SetState(ctx, cur.ID, next)
	if err != nil {
		return nil, err
	}
	data := map[string]string{"event": string(ev), "from": string(cur.Status), "to": string(next.Status)}
	if err := audit.Owner(ctx, s.db, subjectTask, cur.ID, actionStatus, data); err != nil {
		return nil, err
	}
	return out, nil
}

// Board returns the tasks to show, optionally of one project.
func (s *Service) Board(ctx context.Context, projectID *uuid.UUID) ([]*Card, error) {
	return s.repo.Board(ctx, projectID)
}

// Audit returns a task's audit events, or errorz.NotFound for a task that is
// not the caller's.
func (s *Service) Audit(ctx context.Context, id uuid.UUID) ([]*AuditEvent, error) {
	if _, err := s.repo.Get(ctx, id, false); err != nil {
		return nil, err
	}
	return s.repo.Audit(ctx, id)
}

// badField is a 400 naming one field in meta.fields.
func badField(field, msg string) error {
	return errorz.BadRequest().WithMessage(field+": "+msg).WithMeta(apierr.MetaFields, map[string]string{field: msg})
}
