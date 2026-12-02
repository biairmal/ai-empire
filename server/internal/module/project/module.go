package project

import (
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/biairmal/go-sdk/lib/tracer"
	"github.com/biairmal/go-sdk/lib/validator"

	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
)

// Module is the project feature boundary: clients and projects.
type Module struct {
	h *Handler
}

// New builds service → handler over db.
func New(db *sqlkit.DB, v validator.Validator, tr tracer.Tracer) *Module {
	return &Module{h: NewHandler(NewService(db, tr), v)}
}

// Register mounts /v1/clients and /v1/projects.
func (m *Module) Register(rt *httpx.Routes) {
	rt.API.Route("/clients", m.h.RegisterClients)
	rt.API.Route("/projects", m.h.RegisterProjects)
}
