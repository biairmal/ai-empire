// Package task holds tasks, their state machine and the owner's board.
package task

import (
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/biairmal/go-sdk/lib/tracer"
	"github.com/biairmal/go-sdk/lib/validator"

	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
)

// Deps are what task needs from internal/app.
type Deps struct {
	DB     *sqlkit.DB
	V      validator.Validator
	Tracer tracer.Tracer
}

// Module is the task feature boundary.
type Module struct {
	h *Handler
}

// New builds repository → service → handler.
func New(deps Deps) *Module {
	return &Module{h: NewHandler(NewService(deps.DB, deps.Tracer), deps.V)}
}

// Register mounts /v1/board and /v1/tasks.
func (m *Module) Register(rt *httpx.Routes) {
	rt.API.Route("/board", m.h.RegisterBoard)
	rt.API.Route("/tasks", m.h.RegisterTasks)
}
