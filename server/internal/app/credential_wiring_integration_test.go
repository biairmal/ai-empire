package app

import (
	"context"
	"net/http"
	"testing"

	"github.com/biairmal/go-sdk/lib/auth"
	"github.com/biairmal/go-sdk/lib/tracer"
	"github.com/biairmal/go-sdk/lib/validator"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/module/credential"
	"github.com/biairmal/ai-empire/server/internal/module/project"
	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
	"github.com/biairmal/ai-empire/server/internal/platform/testkit"
)

// recordingGitHub passes every access check and keeps the tokens it was given.
type recordingGitHub struct{ tokens []string }

func (g *recordingGitHub) CheckAccess(_ context.Context, _, token string) error {
	g.tokens = append(g.tokens, token)
	return nil
}

// TestStoredTokenReachesTheAccessCheck wires credential into project as
// buildModules does: the token stored encrypted through the API is the one
// the access check receives, decrypted.
func TestStoredTokenReachesTheAccessCheck(t *testing.T) {
	db := testkit.Postgres(t)
	cfg := validConfig(t)
	v, tr := validator.New(validator.Config{FieldNameTag: "json"}), tracer.NewNoOp()
	gh := &recordingGitHub{}
	cred := credential.New(cfg.Modules.Credential, credential.Deps{DB: db, V: v, Tracer: tr})
	proj := project.New(cfg.Modules.Project, project.Deps{
		DB: db, V: v, Tracer: tr, Tokens: cred.Service(), Access: gh,
	})

	claims := auth.NewClaims(map[string]any{"sub": uuid.NewString(), "tid": uuid.NewString()})
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(auth.ContextWithClaims(r.Context(), claims)))
		})
	})
	rt := &httpx.Routes{Root: r}
	r.Route("/v1", func(v1 chi.Router) {
		rt.API = v1
		proj.Register(rt)
		cred.Register(rt)
	})
	srv := testkit.Server(t, r)

	p := testkit.Do[project.ProjectResponse](t, srv, http.MethodPost, "/v1/projects", map[string]any{"name": "Blog"}, nil)
	const token = "github_pat_wired0000"
	if r := testkit.Do[any](t, srv, http.MethodPost, "/v1/credentials",
		map[string]any{"project_id": p.Data.ID, "kind": "github_token", "value": token},
		nil); r.Status != http.StatusCreated {
		t.Fatalf("store = %d %s", r.Status, r.Raw)
	}
	add := testkit.Do[any](t, srv, http.MethodPost, "/v1/repositories", map[string]any{
		"project_id": p.Data.ID, "clone_url": "https://github.com/acme/blog", "default_branch": "main",
		"stack": "go-service",
	}, nil)
	if add.Status != http.StatusCreated || len(gh.tokens) != 1 || gh.tokens[0] != token {
		t.Fatalf("add = %d %s, checked with %q; want 201 checked with the stored token", add.Status, add.Raw, gh.tokens)
	}
}
