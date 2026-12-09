package app

import (
	"github.com/biairmal/go-sdk/lib/authz"
	"github.com/biairmal/go-sdk/lib/logger"
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/biairmal/go-sdk/lib/tracer"
	"github.com/biairmal/go-sdk/lib/validator"

	"github.com/biairmal/ai-empire/server/internal/module/credential"
	"github.com/biairmal/ai-empire/server/internal/module/project"
	"github.com/biairmal/ai-empire/server/internal/module/task"
	"github.com/biairmal/ai-empire/server/internal/platform/database"
	"github.com/biairmal/ai-empire/server/internal/platform/github"
	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
)

// Deps are the shared dependencies handed to every module's New.
type Deps struct {
	DB  *sqlkit.DB
	Log logger.Logger
	V   validator.Validator
	// Authz answers permission checks for the caller in the request context.
	Authz  authz.Authorizer
	Outbox *database.Outbox
	// Tracer starts spans; it is a NoOp when tracing is off.
	Tracer tracer.Tracer
}

// Module is a feature boundary. internal/app only sees this: it builds each
// module with New(cfg, deps) and mounts its routes. Modules never import each
// other; when one needs another's data it declares a port and app wires an
// adapter.
type Module interface {
	Register(rt *httpx.Routes)
}

// buildModules constructs every module, in the order their routes are
// registered. Adding a module adds one entry here.
func buildModules(cfg *Config, deps *Deps) []Module {
	cred := credential.New(cfg.Modules.Credential, credential.Deps{DB: deps.DB, V: deps.V, Tracer: deps.Tracer})
	return []Module{
		task.New(task.Deps{DB: deps.DB, V: deps.V, Tracer: deps.Tracer}),
		project.New(cfg.Modules.Project, project.Deps{
			DB: deps.DB, V: deps.V, Tracer: deps.Tracer, Tokens: cred.Service(), Access: github.NewClient(),
			Credentials: cred.Service(),
		}),
		cred,
	}
}
