package project_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/biairmal/go-sdk/lib/auth"
	"github.com/biairmal/go-sdk/lib/errorz"
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/biairmal/go-sdk/lib/tracer"
	"github.com/biairmal/go-sdk/lib/validator"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/module/project"
	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
	"github.com/biairmal/ai-empire/server/internal/platform/testkit"
)

// owner is the caller of every request: the one owner in one tenant.
var (
	ownerTenant = uuid.MustParse("00000000-0000-4000-8000-0000000000a1")
	ownerID     = uuid.MustParse("00000000-0000-4000-8000-0000000000b1")
)

type page[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
}

// auditRow is one audit_event as the tests read it.
type auditRow struct {
	actorKind, actorID, subjectType, action, data string
	subjectID                                     uuid.UUID
}

// serve mounts the project module for a caller in tenant and returns the
// server and the database.
func serve(t *testing.T) (*httptest.Server, *sqlkit.DB) {
	t.Helper()
	db := testkit.Postgres(t)
	return serveAs(t, db, ownerTenant), db
}

func serveAs(t *testing.T, db *sqlkit.DB, tenant uuid.UUID) *httptest.Server {
	t.Helper()
	return serveWith(t, db, tenant, &fakeGitHub{})
}

// fakeGitHub stands in for the credential module and GitHub: tokens holds
// each project's token, and a repository is readable with goodToken unless
// its URL names "private".
type fakeGitHub struct {
	tokens  map[uuid.UUID]string
	checked []string
}

const goodToken = "github_pat_good"

func (f *fakeGitHub) GitHubToken(_ context.Context, projectID uuid.UUID) (string, error) {
	tok, ok := f.tokens[projectID]
	if !ok {
		return "", errorz.NotFound()
	}
	return tok, nil
}

func (f *fakeGitHub) CheckAccess(_ context.Context, cloneURL, token string) error {
	f.checked = append(f.checked, cloneURL+" "+token)
	switch {
	case token != goodToken:
		return errors.New("GitHub rejected the token")
	case strings.Contains(cloneURL, "private"):
		return errors.New("repository not found, or the token cannot read it")
	}
	return nil
}

func serveWith(t *testing.T, db *sqlkit.DB, tenant uuid.UUID, gh *fakeGitHub) *httptest.Server {
	t.Helper()
	claims := auth.NewClaims(map[string]any{"sub": ownerID.String(), "tid": tenant.String()})
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(auth.ContextWithClaims(r.Context(), claims)))
		})
	})
	rt := &httpx.Routes{Root: r}
	r.Route("/v1", func(v1 chi.Router) { rt.API = v1 })
	project.New(project.Config{ListMaxSize: 100}, project.Deps{
		DB: db, V: validator.New(validator.Config{FieldNameTag: "json"}), Tracer: tracer.NewNoOp(),
		Tokens: gh, Access: gh,
	}).Register(rt)
	return testkit.Server(t, r)
}

func ifMatch(v int) http.Header { return http.Header{"If-Match": {strconv.Quote(strconv.Itoa(v))}} }

// audits returns the audit events of subject, oldest first.
func audits(t *testing.T, db *sqlkit.DB, subject string) []auditRow {
	t.Helper()
	rows, err := db.Leader().QueryContext(context.Background(),
		`SELECT actor_kind, actor_id, subject_type, subject_id, action, data::text FROM audit_event
		 WHERE subject_id = $1 ORDER BY id`, subject)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []auditRow
	for rows.Next() {
		var a auditRow
		if err := rows.Scan(&a.actorKind, &a.actorID, &a.subjectType, &a.subjectID, &a.action, &a.data); err != nil {
			t.Fatal(err)
		}
		out = append(out, a)
	}
	return out
}

func TestCreateProjectAppliesDefaultsAndAudits(t *testing.T) {
	srv, db := serve(t)
	r := testkit.Do[project.ProjectResponse](t, srv, http.MethodPost, "/v1/projects", map[string]any{"name": "Blog"}, nil)
	if r.Status != http.StatusCreated {
		t.Fatalf("create = %d %s", r.Status, r.Raw)
	}
	p := r.Data
	if p.ClientID != nil || p.StartMode != "manual" || !p.MergeApprovalRequired || p.MaxAttempts != 3 || p.Version != 1 {
		t.Errorf("created = %+v; want personal, manual, approval required, 3 attempts, version 1", p)
	}
	got := audits(t, db, p.ID)
	if len(got) != 1 || got[0].action != "created" || got[0].actorKind != "owner" ||
		got[0].actorID != ownerID.String() || got[0].subjectType != "project" {
		t.Fatalf("audit = %+v; want one created event by the owner", got)
	}
	g := testkit.Do[project.ProjectResponse](t, srv, http.MethodGet, "/v1/projects/"+p.ID, nil, nil)
	if g.Data.Name != "Blog" {
		t.Errorf("read back = %d %s", g.Status, g.Raw)
	}
}

func TestCreateProjectValidation(t *testing.T) {
	srv, db := serve(t)
	c := testkit.Do[project.ClientResponse](t, srv, http.MethodPost, "/v1/clients", map[string]any{"name": "Acme"}, nil)
	if c.Status != http.StatusCreated {
		t.Fatalf("create client = %d %s", c.Status, c.Raw)
	}
	otherTenantClient := testkit.Do[project.ClientResponse](t, serveAs(t, db, uuid.New()), http.MethodPost,
		"/v1/clients", map[string]any{"name": "Theirs"}, nil).Data.ID
	tests := []struct {
		name string
		body map[string]any
		want int
	}{
		{"client project", map[string]any{
			"name": "Shop", "client_id": c.Data.ID, "start_mode": "automatic",
			"merge_approval_required": false, "max_attempts": 1,
		}, http.StatusCreated},
		{"zero attempts", map[string]any{"name": "x", "max_attempts": 0}, http.StatusBadRequest},
		{"over 100 attempts", map[string]any{"name": "x", "max_attempts": 101}, http.StatusBadRequest},
		{"bad start mode", map[string]any{"name": "x", "start_mode": "sometimes"}, http.StatusBadRequest},
		{"no name", map[string]any{"name": ""}, http.StatusBadRequest},
		{"blank name", map[string]any{"name": "   "}, http.StatusBadRequest},
		{"unknown client", map[string]any{"name": "x", "client_id": uuid.NewString()}, http.StatusBadRequest},
		{"another tenant's client", map[string]any{"name": "x", "client_id": otherTenantClient}, http.StatusBadRequest},
		{"unknown field", map[string]any{"name": "x", "tenant_id": uuid.NewString()}, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := testkit.Do[project.ProjectResponse](t, srv, http.MethodPost, "/v1/projects", tt.body, nil)
			if r.Status != tt.want {
				t.Fatalf("status = %d, want %d: %s", r.Status, tt.want, r.Raw)
			}
			if tt.want == http.StatusCreated && (r.Data.ClientID == nil || *r.Data.ClientID != c.Data.ID ||
				r.Data.StartMode != "automatic" || r.Data.MergeApprovalRequired || r.Data.MaxAttempts != 1) {
				t.Errorf("created = %+v; want the settings sent", r.Data)
			}
		})
	}
	list := testkit.Do[page[project.ProjectResponse]](t, srv, http.MethodGet, "/v1/projects", nil, nil)
	if list.Data.Total != 1 {
		t.Errorf("projects after one good create = %d, want 1 (rejected creates leave nothing)", list.Data.Total)
	}
}

func TestEditProjectWithIfMatch(t *testing.T) {
	srv, db := serve(t)
	p := createProject(t, srv)
	path := "/v1/projects/" + p.ID

	r := testkit.Do[project.ProjectResponse](t, srv, http.MethodPatch, path,
		map[string]any{"start_mode": "automatic", "max_attempts": 5}, ifMatch(1))
	if r.Status != http.StatusOK || r.Data.StartMode != "automatic" || r.Data.MaxAttempts != 5 ||
		r.Data.Name != "Blog" || !r.Data.MergeApprovalRequired || r.Data.Version != 2 {
		t.Fatalf("edit = %d %+v; want only start mode and attempts changed, version 2", r.Status, r.Data)
	}
	got := audits(t, db, p.ID)
	if len(got) != 2 || got[1].action != "updated" || got[1].data != `{"start_mode": "automatic", "max_attempts": 5}` {
		t.Fatalf("audit = %+v; want created then updated with the changed fields", got)
	}

	tests := []struct {
		name   string
		body   map[string]any
		header http.Header
		want   int
	}{
		{"stale version", map[string]any{"name": "Late"}, ifMatch(1), http.StatusConflict},
		{"no If-Match", map[string]any{"name": "Late"}, nil, http.StatusPreconditionRequired},
		{"zero attempts", map[string]any{"max_attempts": 0}, ifMatch(2), http.StatusBadRequest},
		{"client cannot change", map[string]any{"client_id": uuid.NewString()}, ifMatch(2), http.StatusBadRequest},
		{"empty body", map[string]any{}, ifMatch(2), http.StatusBadRequest},
		{"blank name", map[string]any{"name": " "}, ifMatch(2), http.StatusBadRequest},
		{"unknown project", map[string]any{"name": "x"}, ifMatch(1), http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := path
			if tt.want == http.StatusNotFound {
				target = "/v1/projects/" + uuid.NewString()
			}
			r := testkit.Do[project.ProjectResponse](t, srv, http.MethodPatch, target, tt.body, tt.header)
			if r.Status != tt.want {
				t.Fatalf("status = %d, want %d: %s", r.Status, tt.want, r.Raw)
			}
			if tt.want == http.StatusConflict && r.Error.Meta["reason"] != "VERSION_CONFLICT" {
				t.Errorf("conflict reason = %v", r.Error.Meta)
			}
		})
	}
	g := testkit.Do[project.ProjectResponse](t, srv, http.MethodGet, path, nil, nil).Data
	if g.Name != "Blog" || g.Version != 2 {
		t.Errorf("after rejected edits = %+v; want unchanged at version 2", g)
	}
	if n := len(audits(t, db, p.ID)); n != 2 {
		t.Errorf("audit events after rejected edits = %d, want 2", n)
	}
}

func TestEditClientWithIfMatch(t *testing.T) {
	srv, db := serve(t)
	c := testkit.Do[project.ClientResponse](t, srv, http.MethodPost, "/v1/clients",
		map[string]any{"name": "Acme"}, nil).Data
	path := "/v1/clients/" + c.ID
	if r := testkit.Do[project.ClientResponse](t, srv, http.MethodPatch, path, map[string]any{"name": "Acme Ltd"},
		ifMatch(1)); r.Status != http.StatusOK || r.Data.Name != "Acme Ltd" || r.Data.Version != 2 {
		t.Fatalf("rename = %d %+v", r.Status, r.Data)
	}
	if r := testkit.Do[project.ClientResponse](t, srv, http.MethodPatch, path, map[string]any{"name": "Late"},
		ifMatch(1)); r.Status != http.StatusConflict {
		t.Fatalf("stale rename = %d %s, want 409", r.Status, r.Raw)
	}
	got := audits(t, db, c.ID)
	if len(got) != 2 || got[0].action != "created" || got[1].action != "updated" || got[1].subjectType != "client" ||
		got[1].data != `{"name": "Acme Ltd"}` {
		t.Fatalf("audit = %+v; want created and one updated", got)
	}
	list := testkit.Do[page[project.ClientResponse]](t, srv, http.MethodGet, "/v1/clients", nil, nil)
	if list.Status != http.StatusOK || list.Data.Total != 1 || list.Data.Items[0].Name != "Acme Ltd" {
		t.Errorf("list = %d %s", list.Status, list.Raw)
	}
}

func TestAnotherTenantSeesNothing(t *testing.T) {
	srv, db := serve(t)
	p := createProject(t, srv)
	c := testkit.Do[project.ClientResponse](t, srv, http.MethodPost, "/v1/clients",
		map[string]any{"name": "Acme"}, nil).Data
	other := serveAs(t, db, uuid.New())
	for _, base := range []string{"/v1/projects/" + p.ID, "/v1/clients/" + c.ID} {
		if r := testkit.Do[any](t, other, http.MethodGet, base, nil, nil); r.Status != http.StatusNotFound {
			t.Errorf("other tenant GET %s = %d, want 404", base, r.Status)
		}
		if r := testkit.Do[any](t, other, http.MethodPatch, base, map[string]any{"name": "x"},
			ifMatch(1)); r.Status != http.StatusNotFound {
			t.Errorf("other tenant PATCH %s = %d, want 404 (not a conflict)", base, r.Status)
		}
	}
	for _, list := range []string{"/v1/projects", "/v1/clients"} {
		r := testkit.Do[page[any]](t, other, http.MethodGet, list, nil, nil)
		if r.Data.Total != 0 {
			t.Errorf("other tenant %s total = %d, want 0", list, r.Data.Total)
		}
	}
	got := testkit.Do[project.ClientResponse](t, srv, http.MethodGet, "/v1/clients/"+c.ID, nil, nil).Data
	if got.Name != "Acme" {
		t.Errorf("client after the other tenant's rename = %+v, want unchanged", got)
	}
}

func TestEditThatChangesNothingIsNotAVersion(t *testing.T) {
	srv, db := serve(t)
	p := createProject(t, srv)
	c := testkit.Do[project.ClientResponse](t, srv, http.MethodPost, "/v1/clients",
		map[string]any{"name": "Acme"}, nil).Data
	tests := []struct {
		name, path string
		body       map[string]any
		version    int
		want       int
	}{
		{
			"same project values", "/v1/projects/" + p.ID,
			map[string]any{"name": "Blog", "start_mode": "manual", "max_attempts": 3},
			1, http.StatusOK,
		},
		{"same values on a stale version", "/v1/projects/" + p.ID, map[string]any{"name": "Blog"}, 9, http.StatusConflict},
		{"same client name", "/v1/clients/" + c.ID, map[string]any{"name": "Acme"}, 1, http.StatusOK},
		{"same name on a stale version", "/v1/clients/" + c.ID, map[string]any{"name": "Acme"}, 9, http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := testkit.Do[project.ClientResponse](t, srv, http.MethodPatch, tt.path, tt.body, ifMatch(tt.version))
			if r.Status != tt.want {
				t.Fatalf("status = %d, want %d: %s", r.Status, tt.want, r.Raw)
			}
			if tt.want == http.StatusOK && r.Data.Version != 1 {
				t.Errorf("version = %d, want 1 (nothing changed)", r.Data.Version)
			}
		})
	}
	for _, id := range []string{p.ID, c.ID} {
		if got := audits(t, db, id); len(got) != 1 {
			t.Errorf("audit events of %s = %d, want only created", id, len(got))
		}
	}
}

func TestFailedAuditWriteRollsTheChangeBack(t *testing.T) {
	srv, db := serve(t)
	ctx := context.Background()
	// Make the audit insert fail for one name only.
	for _, stmt := range []string{
		`CREATE FUNCTION fail_audit() RETURNS trigger LANGUAGE plpgsql AS $$
		 BEGIN IF NEW.data->>'name' = 'Doomed' THEN RAISE EXCEPTION 'audit refused'; END IF; RETURN NEW; END; $$`,
		`CREATE TRIGGER fail_audit BEFORE INSERT ON audit_event FOR EACH ROW EXECUTE FUNCTION fail_audit()`,
	} {
		if _, err := db.Leader().ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		_, _ = db.Leader().ExecContext(ctx, `DROP TRIGGER fail_audit ON audit_event; DROP FUNCTION fail_audit()`)
	})

	if r := testkit.Do[any](t, srv, http.MethodPost, "/v1/projects", map[string]any{"name": "Doomed"},
		nil); r.Status != http.StatusInternalServerError {
		t.Fatalf("create with a failing audit write = %d, want 500", r.Status)
	}
	p := createProject(t, srv)
	if r := testkit.Do[any](t, srv, http.MethodPatch, "/v1/projects/"+p.ID, map[string]any{"name": "Doomed"},
		ifMatch(1)); r.Status != http.StatusInternalServerError {
		t.Fatalf("edit with a failing audit write = %d, want 500", r.Status)
	}
	list := testkit.Do[page[project.ProjectResponse]](t, srv, http.MethodGet, "/v1/projects", nil, nil).Data
	if list.Total != 1 || list.Items[0].Name != "Blog" || list.Items[0].Version != 1 {
		t.Errorf("projects = %+v; want only Blog, unchanged at version 1", list)
	}
}

func TestAuditEventsCannotBeAltered(t *testing.T) {
	srv, db := serve(t)
	testkit.Do[any](t, srv, http.MethodPost, "/v1/clients", map[string]any{"name": "Acme"}, nil)
	for _, stmt := range []string{`UPDATE audit_event SET action = 'x'`, `DELETE FROM audit_event`} {
		if _, err := db.Leader().ExecContext(context.Background(), stmt); err == nil {
			t.Errorf("%s succeeded, want refused", stmt)
		}
	}
}

// createProject creates a personal project named Blog.
func createProject(t *testing.T, srv *httptest.Server) project.ProjectResponse {
	t.Helper()
	r := testkit.Do[project.ProjectResponse](t, srv, http.MethodPost, "/v1/projects", map[string]any{"name": "Blog"}, nil)
	if r.Status != http.StatusCreated {
		t.Fatalf("create project = %d %s", r.Status, r.Raw)
	}
	return r.Data
}
