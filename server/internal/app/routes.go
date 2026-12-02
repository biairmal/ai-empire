package app

import (
	"context"
	"net/http"

	"github.com/biairmal/go-sdk/lib/authz"
	"github.com/biairmal/go-sdk/lib/errorz"
	"github.com/biairmal/go-sdk/lib/httpkit"
	"github.com/biairmal/go-sdk/lib/httpkit/handler"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "github.com/biairmal/ai-empire/server/api/swagger" // registers the generated spec with http-swagger
	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
)

// routes mounts the middleware chain, the operational endpoints, the route
// groups, then every module onto r. Unknown paths and methods get the go-sdk
// error envelope.
func (a *App) routes(r chi.Router, modules []Module, chain []func(http.Handler) http.Handler) chi.Router {
	r.Use(chain...)
	// Set before any group is mounted: chi copies them into subrouters at mount time.
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		handler.WriteErrorResponse(w, http.StatusNotFound, errorz.NotFound().WithMessage("route not found"))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		handler.WriteErrorResponse(w, http.StatusMethodNotAllowed,
			errorz.New("method not allowed").WithCode(codeMethodNotAllowed))
	})

	r.Get("/healthz", httpkit.Health())
	r.Get("/readyz", httpkit.Readiness(a.readiness))
	r.Get("/version", httpkit.Version(a.cfg.Service.Version))
	if a.cfg.Swagger.Enabled {
		creds := map[string]string{a.cfg.Swagger.Username: a.cfg.Swagger.Password}
		r.With(chimw.BasicAuth("swagger", creds)).Get("/swagger/*", httpSwagger.Handler())
	}
	if a.cfg.Metrics.Enabled {
		r.Method(http.MethodGet, a.cfg.Metrics.Path, promhttp.HandlerFor(a.metrics, promhttp.HandlerOpts{}))
	}

	rt := groups(r, a.authz)
	for _, m := range modules {
		m.Register(&rt)
	}
	return r
}

// PermManage is the one permission key of AI Empire: it guards every owner
// route. Register it in identity's modules.rbac.permissions.
const PermManage = "empire:manage"

// groups mounts /v1 and its audience groups. A group's own middleware is
// added here and nowhere else. Every /v1 route except /v1/internal is an
// owner route and needs PermManage.
func groups(r chi.Router, az authz.Authorizer) httpx.Routes {
	rt := httpx.Routes{Root: r}
	r.Route("/v1", func(v1 chi.Router) {
		v1.Route("/internal", func(g chi.Router) {
			g.Use(httpx.RequireServiceToken)
			rt.Internal = g
		})
		v1.Group(func(owner chi.Router) {
			owner.Use(httpx.RequirePermission(az, PermManage))
			rt.API = owner
			owner.Route("/me", func(g chi.Router) { rt.Me = g })
			owner.Route("/admin", func(g chi.Router) {
				g.Use(httpx.DenyUnchecked)
				rt.Admin = g
			})
		})
	})
	return rt
}

// codeMethodNotAllowed is the error code of the 405 envelope; errorz has no
// code for it, and the status is written directly, so it never maps to 500.
const codeMethodNotAllowed = "ERR_METHOD_NOT_ALLOWED"

// readiness fails while the service is starting or shutting down, or while
// the leader database is unhealthy.
func (a *App) readiness(context.Context) error {
	if !a.ready.Load() {
		return errorz.ServiceUnavailable().WithMessage("not ready")
	}
	if !a.db.IsHealthy() {
		return errorz.ServiceUnavailable().WithMessage("database unavailable")
	}
	return nil
}
