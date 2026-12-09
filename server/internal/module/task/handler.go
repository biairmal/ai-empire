package task

import (
	"net/http"

	"github.com/biairmal/go-sdk/lib/errorz"
	"github.com/biairmal/go-sdk/lib/httpkit/response"
	"github.com/biairmal/go-sdk/lib/validator"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
)

// columns are the board's column keys, in display order.
var columns = []string{"backlog", "queued", "in_progress", "waiting_for_you", "done"}

// Handler is the HTTP side of tasks and the board. The owner group already
// checks empire:manage.
type Handler struct {
	svc *Service
	v   validator.Validator
}

// NewHandler returns the task handlers.
func NewHandler(svc *Service, v validator.Validator) *Handler {
	return &Handler{svc: svc, v: v}
}

// RegisterBoard mounts /v1/board.
func (h *Handler) RegisterBoard(r chi.Router) {
	r.Get("/", httpx.Handle(h.board))
}

// RegisterTasks mounts /v1/tasks.
func (h *Handler) RegisterTasks(r chi.Router) {
	r.Post("/", httpx.Handle(h.create))
	r.Get("/{id}", httpx.Handle(h.get))
	r.Get("/{id}/audit", httpx.Handle(h.audit))
	r.Post("/{id}/start", httpx.Handle(h.start))
	r.Post("/{id}/unstart", httpx.Handle(h.unstart))
	r.Post("/{id}/cancel", httpx.Handle(h.cancel))
}

// board answers GET /v1/board with every column and its cards.
//
//	@Summary     The board
//	@Description Every column in display order with its cards, newest first, cancelled tasks left out. Columns:
//	@Description in_progress holds running, checking, reviewing and pr_open; waiting_for_you holds
//	@Description awaiting_merge, blocked and failed. Needs empire:manage.
//	@Tags        board
//	@Produce     json
//	@Param       project_id query string false "Only this project's tasks"
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[task.BoardResponse]
//	@Failure     400 {object} response.BaseResponse[any] "project_id is not a UUID (meta.fields)"
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/board [get]
func (h *Handler) board(r *http.Request) (any, error) {
	var project *uuid.UUID
	if raw := r.URL.Query().Get("project_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return nil, badField("project_id", "must be a UUID")
		}
		project = &id
	}
	cards, err := h.svc.Board(r.Context(), project)
	if err != nil {
		return nil, err
	}
	return newBoardResponse(cards), nil
}

// create answers POST /v1/tasks with 201 and the new task.
//
//	@Summary     Create a task
//	@Description Creates a task in the backlog, or queued when the project starts tasks automatically.
//	@Description The repository must belong to the project. priority defaults to normal. Audited. Needs empire:manage.
//	@Tags        tasks
//	@Accept      json
//	@Produce     json
//	@Param       body body task.CreateTaskRequest true "Request body"
//	@Security    BearerAuth
//	@Success     201 {object} response.BaseResponse[task.TaskResponse]
//	@Failure     400 {object} response.BaseResponse[any] "Invalid body, validation error or repository not in project"
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/tasks [post]
func (h *Handler) create(r *http.Request) (any, error) {
	var in CreateTaskRequest
	if err := httpx.DecodeJSON(r, &in); err != nil {
		return nil, err
	}
	in.trim()
	if err := h.v.ValidateStruct(&in); err != nil {
		return nil, err
	}
	v := &NewTask{
		ProjectID: uuid.MustParse(in.ProjectID), RepositoryID: uuid.MustParse(in.RepositoryID), // validated as UUIDs above
		Title: in.Title, Brief: in.Brief, Priority: Priority(in.Priority),
	}
	if v.Priority == "" {
		v.Priority = PriorityNormal
	}
	t, err := h.svc.Create(r.Context(), v)
	if err != nil {
		return nil, err
	}
	return &response.Success{HTTPStatusCode: http.StatusCreated, Data: newTaskResponse(t)}, nil
}

// get answers GET /v1/tasks/{id}.
//
//	@Summary     Get a task
//	@Description One task with the owner actions allowed now. Needs empire:manage.
//	@Tags        tasks
//	@Produce     json
//	@Param       id path string true "Task ID"
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[task.TaskResponse]
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     404 {object} response.BaseResponse[any] "No such task"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/tasks/{id} [get]
func (h *Handler) get(r *http.Request) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	t, err := h.svc.Get(r.Context(), id)
	if err != nil {
		return nil, err
	}
	return newTaskResponse(t), nil
}

// audit answers GET /v1/tasks/{id}/audit.
//
//	@Summary     A task's audit log
//	@Description Every change recorded about the task, oldest first, with actor and time. Rows cannot be altered.
//	@Description Needs empire:manage.
//	@Tags        tasks
//	@Produce     json
//	@Param       id path string true "Task ID"
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[task.AuditResponse]
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     404 {object} response.BaseResponse[any] "No such task"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/tasks/{id}/audit [get]
func (h *Handler) audit(r *http.Request) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	rows, err := h.svc.Audit(r.Context(), id)
	if err != nil {
		return nil, err
	}
	out := &AuditResponse{Items: make([]AuditEventResponse, len(rows))}
	for i, a := range rows {
		out.Items[i] = AuditEventResponse{
			ActorKind: a.ActorKind, ActorID: a.ActorID, Action: a.Action, Data: a.Data, CreatedAt: a.CreatedAt.UTC(),
		}
	}
	return out, nil
}

// act applies ev to the task named in the path and returns it.
func (h *Handler) act(r *http.Request, ev Event) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	t, err := h.svc.Apply(r.Context(), id, ev)
	if err != nil {
		return nil, err
	}
	return newTaskResponse(t), nil
}

// start answers POST /v1/tasks/{id}/start.
//
//	@Summary     Start a task
//	@Description Moves a backlog task, held by an agent, to queued. Audited. Needs empire:manage.
//	@Tags        tasks
//	@Produce     json
//	@Param       id path string true "Task ID"
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[task.TaskResponse]
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     404 {object} response.BaseResponse[any] "No such task"
//	@Failure     409 {object} response.BaseResponse[any] "ILLEGAL_TRANSITION: the task is not startable"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/tasks/{id}/start [post]
func (h *Handler) start(r *http.Request) (any, error) { return h.act(r, EventStart) }

// unstart answers POST /v1/tasks/{id}/unstart.
//
//	@Summary     Move a task back
//	@Description Moves a queued task back to the backlog. Audited. Needs empire:manage.
//	@Tags        tasks
//	@Produce     json
//	@Param       id path string true "Task ID"
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[task.TaskResponse]
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     404 {object} response.BaseResponse[any] "No such task"
//	@Failure     409 {object} response.BaseResponse[any] "ILLEGAL_TRANSITION: the task is not queued"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/tasks/{id}/unstart [post]
func (h *Handler) unstart(r *http.Request) (any, error) { return h.act(r, EventUnstart) }

// cancel answers POST /v1/tasks/{id}/cancel.
//
//	@Summary     Cancel a task
//	@Description Cancels any task that is not done or already cancelled. Audited. Needs empire:manage.
//	@Tags        tasks
//	@Produce     json
//	@Param       id path string true "Task ID"
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[task.TaskResponse]
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     404 {object} response.BaseResponse[any] "No such task"
//	@Failure     409 {object} response.BaseResponse[any] "ILLEGAL_TRANSITION: the task is done or cancelled"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/tasks/{id}/cancel [post]
func (h *Handler) cancel(r *http.Request) (any, error) { return h.act(r, EventCancel) }

// pathID reads the {id} path parameter. A malformed ID names no row: 404.
func pathID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return uuid.Nil, errorz.NotFound().WithMessage("not found")
	}
	return id, nil
}
