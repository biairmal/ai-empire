package project

import (
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/biairmal/go-sdk/lib/tracer"
	"github.com/biairmal/go-sdk/lib/validator"

	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
)

// Deps are what project needs from internal/app.
type Deps struct {
	DB     *sqlkit.DB
	V      validator.Validator
	Tracer tracer.Tracer
}

// Module is the project feature boundary: clients and projects.
type Module struct {
	h *Handler
}

// New builds repository → service → handler from the modules.project block.
func New(cfg Config, deps Deps) *Module {
	return &Module{h: NewHandler(cfg, NewService(deps.DB, deps.Tracer), deps.V)}
}

// Register mounts /v1/clients and /v1/projects.
func (m *Module) Register(rt *httpx.Routes) {
	rt.API.Route("/clients", m.h.RegisterClients)
	rt.API.Route("/projects", m.h.RegisterProjects)
}
