package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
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
		DB: db, V: v, Tracer: tr, Tokens: cred.Service(), Access: gh, Credentials: cred.Service(),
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

// modelFixture serves project and credential wired as buildModules does.
func modelFixture(t *testing.T) (srv *httptest.Server, post func(path string, body any) (int, string, string)) {
	t.Helper()
	db := testkit.Postgres(t)
	cfg := validConfig(t)
	v, tr := validator.New(validator.Config{FieldNameTag: "json"}), tracer.NewNoOp()
	cred := credential.New(cfg.Modules.Credential, credential.Deps{DB: db, V: v, Tracer: tr})
	proj := project.New(cfg.Modules.Project, project.Deps{
		DB: db, V: v, Tracer: tr, Tokens: cred.Service(), Access: &recordingGitHub{}, Credentials: cred.Service(),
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
	srv = testkit.Server(t, r)
	post = func(path string, body any) (int, string, string) {
		res := testkit.Do[struct {
			ID      string `json:"id"`
			Version int    `json:"version"`
		}](t, srv, http.MethodPost, path, body, nil)
		return res.Status, res.Data.ID, string(res.Raw)
	}
	return srv, post
}

// TestDefaultModelCredentialRules sets a project's default model credential
// through the API and checks ADR 0003's rules across both modules.
func TestDefaultModelCredentialRules(t *testing.T) {
	srv, post := modelFixture(t)
	create := func(path string, body map[string]any) string {
		t.Helper()
		status, id, raw := post(path, body)
		if status != http.StatusCreated {
			t.Fatalf("POST %s %v = %d %s", path, body, status, raw)
		}
		return id
	}
	const key = "sk-ant-api03-keyvalue1"
	clientA := create("/v1/clients", map[string]any{"name": "A"})
	clientB := create("/v1/clients", map[string]any{"name": "B"})
	personal := create("/v1/projects", map[string]any{"name": "Blog"})
	otherPersonal := create("/v1/projects", map[string]any{"name": "Other"})
	projA := create("/v1/projects", map[string]any{"name": "Site A", "client_id": clientA})
	projB := create("/v1/projects", map[string]any{"name": "Site B", "client_id": clientB})
	tenantSub := create("/v1/credentials", map[string]any{"kind": "model_subscription", "value": key})
	projectSub := create("/v1/credentials",
		map[string]any{"project_id": personal, "kind": "model_subscription", "value": key})
	otherProjectKey := create("/v1/credentials",
		map[string]any{"project_id": otherPersonal, "kind": "model_api_key", "value": key})
	keyA := create("/v1/credentials", map[string]any{"client_id": clientA, "kind": "model_api_key", "value": key})
	keyB := create("/v1/credentials", map[string]any{"client_id": clientB, "kind": "model_api_key", "value": key})
	projAKey := create("/v1/credentials", map[string]any{"project_id": projA, "kind": "model_api_key", "value": key})
	gh := create("/v1/credentials",
		map[string]any{"project_id": personal, "kind": "github_token", "value": "github_pat_wired0000"})

	set := func(proj, cred string) int {
		t.Helper()
		got := testkit.Do[project.ProjectResponse](t, srv, http.MethodGet, "/v1/projects/"+proj, nil, nil)
		r := testkit.Do[any](t, srv, http.MethodPatch, "/v1/projects/"+proj,
			map[string]any{"model_credential_id": cred},
			http.Header{"If-Match": {`"` + strconv.Itoa(got.Data.Version) + `"`}})
		if r.Status == http.StatusBadRequest && !strings.Contains(string(r.Raw), "model_credential_id") {
			t.Errorf("refusal names no field: %s", r.Raw)
		}
		return r.Status
	}
	tests := []struct {
		name                string
		project, credential string
		want                int
	}{
		{"personal project: tenant subscription", personal, tenantSub, 200},
		{"personal project: its own subscription", personal, projectSub, 200},
		{"client project: its client's key", projA, keyA, 200},
		{"client project: its own key", projA, projAKey, 200},
		{"client project: a tenant subscription", projA, tenantSub, 400},
		{"client project: a project subscription", projA, projectSub, 400},
		{"client project: another client's key", projA, keyB, 400},
		{"another client's project: the first client's key", projB, keyA, 400},
		{"personal project: another project's key", personal, otherProjectKey, 400},
		{"personal project: a client's key", personal, keyA, 400},
		{"a github token", personal, gh, 400},
		{"an unknown credential", personal, uuid.NewString(), 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := set(tt.project, tt.credential); got != tt.want {
				t.Fatalf("status = %d, want %d", got, tt.want)
			}
		})
	}
	got := testkit.Do[project.ProjectResponse](t, srv, http.MethodGet, "/v1/projects/"+projA, nil, nil)
	if got.Data.ModelCredentialID == nil || *got.Data.ModelCredentialID != projAKey {
		t.Errorf("client project default = %v, want its last accepted key %s", got.Data.ModelCredentialID, projAKey)
	}
}

// TestProjectCannotMoveUnderAClient: a project's client is fixed, so a
// project on a subscription cannot be moved under one (ADR 0003).
func TestProjectCannotMoveUnderAClient(t *testing.T) {
	srv, post := modelFixture(t)
	_, client, _ := post("/v1/clients", map[string]any{"name": "A"})
	_, personal, _ := post("/v1/projects", map[string]any{"name": "Blog"})
	post("/v1/credentials", map[string]any{"kind": "model_subscription", "value": "sk-ant-oat01-subtoken1"})
	r := testkit.Do[any](t, srv, http.MethodPatch, "/v1/projects/"+personal,
		map[string]any{"client_id": client}, http.Header{"If-Match": {`"1"`}})
	if r.Status != http.StatusBadRequest {
		t.Fatalf("move = %d %s, want 400", r.Status, r.Raw)
	}
	got := testkit.Do[project.ProjectResponse](t, srv, http.MethodGet, "/v1/projects/"+personal, nil, nil)
	if got.Data.ClientID != nil {
		t.Errorf("project client = %v, want none", got.Data.ClientID)
	}
}
