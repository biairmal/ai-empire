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
	// Tokens reads a project's GitHub token; Access asks GitHub whether it
	// can read a repository.
	Tokens Tokens
	Access AccessChecker
	// Credentials checks a project's default model credential.
	Credentials ModelCredentials
}

// Module is the project feature boundary: clients and projects.
type Module struct {
	h *Handler
}

// New builds repository → service → handler from the modules.project block.
func New(cfg Config, deps Deps) *Module { //nolint:gocritic // one options struct, built once at startup
	svc := NewService(deps.DB, deps.Tracer, deps.Tokens, deps.Access, deps.Credentials)
	return &Module{h: NewHandler(cfg, svc, deps.V)}
}

// Register mounts /v1/clients, /v1/projects and /v1/repositories.
func (m *Module) Register(rt *httpx.Routes) {
	rt.API.Route("/clients", m.h.RegisterClients)
	rt.API.Route("/projects", m.h.RegisterProjects)
	rt.API.Route("/repositories", m.h.RegisterRepositories)
}
