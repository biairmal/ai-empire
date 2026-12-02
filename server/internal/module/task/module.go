// Package task holds tasks and the owner's board.
package task

import "github.com/biairmal/ai-empire/server/internal/platform/httpx"

// Module is the task feature boundary.
type Module struct {
	h *Handler
}

// New builds the task module.
func New() *Module {
	return &Module{h: NewHandler()}
}

// Register mounts /v1/board.
func (m *Module) Register(rt *httpx.Routes) {
	rt.API.Route("/board", m.h.Register)
}
