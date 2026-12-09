package credential_test

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/biairmal/go-sdk/lib/auth"
	"github.com/biairmal/go-sdk/lib/crypto"
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/biairmal/go-sdk/lib/tracer"
	"github.com/biairmal/go-sdk/lib/validator"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/module/credential"
	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
	"github.com/biairmal/ai-empire/server/internal/platform/testkit"
)

var (
	ownerTenant = uuid.MustParse("00000000-0000-4000-8000-0000000000a1")
	ownerID     = uuid.MustParse("00000000-0000-4000-8000-0000000000b1")
	testKeys    = credential.Config{Crypto: crypto.Config{
		EncryptionKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))),
		BlindIndexKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("b", 32))),
	}}
)

const token = "github_pat_11AAAAAAA0secretvalue9wxyz"

// serveAs mounts the credential module for the owner in tenant.
func serveAs(t *testing.T, db *sqlkit.DB, tenant uuid.UUID) (*httptest.Server, *credential.Module) {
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
	m := credential.New(testKeys, credential.Deps{
		DB: db, V: validator.New(validator.Config{FieldNameTag: "json"}), Tracer: tracer.NewNoOp(),
	})
	m.Register(rt)
	return testkit.Server(t, r), m
}

// ownerCtx is a context carrying the owner's claims in tenant.
func ownerCtx(tenant uuid.UUID) context.Context {
	return auth.ContextWithClaims(context.Background(),
		auth.NewClaims(map[string]any{"sub": ownerID.String(), "tid": tenant.String()}))
}

// newProject inserts a personal project in tenant. The project module owns
// the table; this test may not import it.
func newProject(t *testing.T, db *sqlkit.DB, tenant uuid.UUID) string {
	t.Helper()
	var id string
	err := db.Leader().QueryRowContext(context.Background(),
		`INSERT INTO project (tenant_id, created_by, name, start_mode, merge_approval_required, max_attempts)
		 VALUES ($1, $2, 'Blog', 'manual', true, 3) RETURNING id`, tenant, ownerID).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestStoredTokenIsEncryptedAndNeverReturned(t *testing.T) {
	db := testkit.Postgres(t)
	srv, m := serveAs(t, db, ownerTenant)
	project := newProject(t, db, ownerTenant)
	expires := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)

	r := testkit.Do[credential.CredentialResponse](t, srv, http.MethodPost, "/v1/credentials",
		map[string]any{"project_id": project, "kind": "github_token", "value": " " + token + " ", "expires_at": expires},
		nil)
	if r.Status != http.StatusCreated || r.Data.Last4 != "wxyz" || r.Data.ExpiresAt == nil ||
		!r.Data.ExpiresAt.Equal(expires) || r.Data.ProjectID == nil || *r.Data.ProjectID != project {
		t.Fatalf("store = %d %s; want 201 with last4 wxyz and the expiry", r.Status, r.Raw)
	}
	list := testkit.Do[[]credential.CredentialResponse](t, srv, http.MethodGet, "/v1/credentials", nil, nil)
	if list.Status != http.StatusOK || len(list.Data) != 1 {
		t.Fatalf("list = %d %s", list.Status, list.Raw)
	}
	for name, raw := range map[string][]byte{"store": r.Raw, "list": list.Raw} {
		if strings.Contains(string(raw), "secretvalue") {
			t.Errorf("%s response holds the value: %s", name, raw)
		}
	}

	var stored, audits string
	ctx := context.Background()
	if err := db.Leader().QueryRowContext(ctx, `SELECT value FROM credential`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored, "secretvalue") {
		t.Errorf("stored value is plaintext: %s", stored)
	}
	if err := db.Leader().QueryRowContext(ctx, `SELECT string_agg(data::text, ' ') FROM audit_event`).
		Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(audits, "secretvalue") || !strings.Contains(audits, "wxyz") {
		t.Errorf("audit data = %s; want last4 and never the value", audits)
	}

	got, err := m.Service().GitHubToken(ownerCtx(ownerTenant), uuid.MustParse(project))
	if err != nil || got != token {
		t.Fatalf("decrypted = %q, %v; want the trimmed token back", got, err)
	}
}

func TestStoringAgainReplacesTheToken(t *testing.T) {
	db := testkit.Postgres(t)
	srv, m := serveAs(t, db, ownerTenant)
	project := newProject(t, db, ownerTenant)
	body := func(v string) map[string]any {
		return map[string]any{"project_id": project, "kind": "github_token", "value": v}
	}

	first := testkit.Do[credential.CredentialResponse](t, srv, http.MethodPost, "/v1/credentials", body(token), nil)
	second := testkit.Do[credential.CredentialResponse](t, srv, http.MethodPost, "/v1/credentials",
		body("github_pat_newer0000"), nil)
	if second.Status != http.StatusOK || second.Data.ID != first.Data.ID || second.Data.Version != 2 ||
		second.Data.Last4 != "0000" || second.Data.ExpiresAt != nil {
		t.Fatalf("replace = %d %s; want 200, same id, version 2, new last4, no expiry", second.Status, second.Raw)
	}
	got, err := m.Service().GitHubToken(ownerCtx(ownerTenant), uuid.MustParse(project))
	if err != nil || got != "github_pat_newer0000" {
		t.Fatalf("decrypted = %q, %v; want the newer token", got, err)
	}
	var actions string
	if err := db.Leader().QueryRowContext(context.Background(),
		`SELECT string_agg(action, ',' ORDER BY id) FROM audit_event WHERE subject_type = 'credential'`,
	).Scan(&actions); err != nil || actions != "created,replaced" {
		t.Errorf("audit actions = %q, %v; want created,replaced", actions, err)
	}
}

func TestStoreValidation(t *testing.T) {
	db := testkit.Postgres(t)
	srv, _ := serveAs(t, db, ownerTenant)
	project := newProject(t, db, ownerTenant)
	theirs := newProject(t, db, uuid.New())
	tests := []struct {
		name string
		body map[string]any
	}{
		{"unknown project", map[string]any{"project_id": uuid.NewString(), "kind": "github_token", "value": token}},
		{"another tenant's project", map[string]any{"project_id": theirs, "kind": "github_token", "value": token}},
		{"unknown kind", map[string]any{"project_id": project, "kind": "password", "value": token}},
		{"short value", map[string]any{"project_id": project, "kind": "github_token", "value": "  abc  "}},
		{"no value", map[string]any{"project_id": project, "kind": "github_token"}},
		{"unknown field", map[string]any{"project_id": project, "kind": "github_token", "value": token, "last4": "x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := testkit.Do[any](t, srv, http.MethodPost, "/v1/credentials", tt.body, nil)
			if r.Status != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", r.Status, r.Raw)
			}
		})
	}
	var n int
	if err := db.Leader().QueryRowContext(context.Background(), `SELECT count(*) FROM credential`).Scan(&n); err != nil ||
		n != 0 {
		t.Errorf("credentials after rejected stores = %d, %v; want 0", n, err)
	}
}

func TestAnotherTenantSeesNoCredential(t *testing.T) {
	db := testkit.Postgres(t)
	srv, m := serveAs(t, db, ownerTenant)
	project := newProject(t, db, ownerTenant)
	testkit.Do[any](t, srv, http.MethodPost, "/v1/credentials",
		map[string]any{"project_id": project, "kind": "github_token", "value": token}, nil)
	other, _ := serveAs(t, db, uuid.New())
	if r := testkit.Do[[]credential.CredentialResponse](t, other, http.MethodGet, "/v1/credentials", nil,
		nil); len(r.Data) != 0 {
		t.Errorf("other tenant list = %s, want empty", r.Raw)
	}
	if _, err := m.Service().GitHubToken(ownerCtx(uuid.New()), uuid.MustParse(project)); err == nil {
		t.Error("other tenant read the token, want not found")
	}
}

// newClient inserts a client in tenant, and newClientProject a project under it.
func newClient(t *testing.T, db *sqlkit.DB, tenant uuid.UUID) string {
	t.Helper()
	var id string
	err := db.Leader().QueryRowContext(context.Background(),
		`INSERT INTO client (tenant_id, created_by, name) VALUES ($1, $2, 'Acme') RETURNING id`,
		tenant, ownerID).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func newClientProject(t *testing.T, db *sqlkit.DB, tenant uuid.UUID, client string) string {
	t.Helper()
	var id string
	err := db.Leader().QueryRowContext(context.Background(),
		`INSERT INTO project (tenant_id, created_by, client_id, name, start_mode, merge_approval_required, max_attempts)
		 VALUES ($1, $2, $3, 'Site', 'manual', true, 3) RETURNING id`, tenant, ownerID, client).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestCredentialScopeRules(t *testing.T) {
	db := testkit.Postgres(t)
	srv, _ := serveAs(t, db, ownerTenant)
	personal := newProject(t, db, ownerTenant)
	client := newClient(t, db, ownerTenant)
	clientProject := newClientProject(t, db, ownerTenant, client)
	theirClient := newClient(t, db, uuid.New())
	const key = "sk-ant-api03-keyvalue1"
	tests := []struct {
		name string
		body map[string]any
		want int
	}{
		{"subscription on a personal project", map[string]any{"project_id": personal, "kind": "model_subscription"}, 201},
		{"subscription for the tenant", map[string]any{"kind": "model_subscription"}, 201},
		{"api key on a project", map[string]any{"project_id": personal, "kind": "model_api_key"}, 201},
		{"api key on a client project", map[string]any{"project_id": clientProject, "kind": "model_api_key"}, 201},
		{"api key on a client", map[string]any{"client_id": client, "kind": "model_api_key"}, 201},
		{"github token on a client", map[string]any{"client_id": client, "kind": "github_token"}, 201},
		{
			"subscription on a project with a client",
			map[string]any{"project_id": clientProject, "kind": "model_subscription"},
			400,
		},
		{"subscription on a client", map[string]any{"client_id": client, "kind": "model_subscription"}, 400},
		{"api key for the tenant", map[string]any{"kind": "model_api_key"}, 400},
		{"github token for the tenant", map[string]any{"kind": "github_token"}, 400},
		{
			"project and client together",
			map[string]any{"project_id": personal, "client_id": client, "kind": "model_api_key"},
			400,
		},
		{"another tenant's client", map[string]any{"client_id": theirClient, "kind": "model_api_key"}, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.body["value"] = key
			r := testkit.Do[any](t, srv, http.MethodPost, "/v1/credentials", tt.body, nil)
			if r.Status != tt.want {
				t.Fatalf("status = %d, want %d: %s", r.Status, tt.want, r.Raw)
			}
			if tt.want == 400 && !strings.Contains(string(r.Raw), "fields") {
				t.Errorf("refusal names no field: %s", r.Raw)
			}
		})
	}
}

func TestSubscriptionOnAClientIsRefusedByTheDatabaseToo(t *testing.T) {
	db := testkit.Postgres(t)
	client := newClient(t, db, ownerTenant)
	_, err := db.Leader().ExecContext(context.Background(),
		`INSERT INTO credential (tenant_id, created_by, client_id, kind, value, last4)
		 VALUES ($1, $2, $3, 'model_subscription', 'x', 'x')`, ownerTenant, ownerID, client)
	if err == nil {
		t.Fatal("database accepted a client-scoped subscription")
	}
}

func TestProjectUsesItsClientsGitHubToken(t *testing.T) {
	db := testkit.Postgres(t)
	srv, m := serveAs(t, db, ownerTenant)
	client := newClient(t, db, ownerTenant)
	project := newClientProject(t, db, ownerTenant, client)
	ctx, id := ownerCtx(ownerTenant), uuid.MustParse(project)
	testkit.Do[any](t, srv, http.MethodPost, "/v1/credentials",
		map[string]any{"client_id": client, "kind": "github_token", "value": "github_pat_client0000"}, nil)
	if got, err := m.Service().GitHubToken(ctx, id); err != nil || got != "github_pat_client0000" {
		t.Fatalf("token = %q, %v; want the client's", got, err)
	}
	testkit.Do[any](t, srv, http.MethodPost, "/v1/credentials",
		map[string]any{"project_id": project, "kind": "github_token", "value": "github_pat_project000"}, nil)
	if got, err := m.Service().GitHubToken(ctx, id); err != nil || got != "github_pat_project000" {
		t.Fatalf("token = %q, %v; want the project's own first", got, err)
	}
}
