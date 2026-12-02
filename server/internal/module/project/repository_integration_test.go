package project_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/module/project"
	"github.com/biairmal/ai-empire/server/internal/platform/testkit"
)

func TestAddRepositoryRunsTheAccessCheck(t *testing.T) {
	db := testkit.Postgres(t)
	gh := &fakeGitHub{tokens: map[uuid.UUID]string{}}
	srv := serveWith(t, db, ownerTenant, gh)
	p := createProject(t, srv)
	gh.tokens[uuid.MustParse(p.ID)] = goodToken

	r := testkit.Do[project.RepositoryResponse](t, srv, http.MethodPost, "/v1/repositories", map[string]any{
		"project_id": p.ID, "clone_url": " https://github.com/acme/api/ ", "default_branch": "main",
		"stack": "go-service", "check_command": "  ",
	}, nil)
	if r.Status != http.StatusCreated || r.Data.CloneURL != "https://github.com/acme/api" ||
		r.Data.Stack != "go-service" || r.Data.CheckCommand != nil || r.Data.ProjectID != p.ID {
		t.Fatalf("add = %d %s; want 201, trimmed URL, the stack's check command", r.Status, r.Raw)
	}
	if len(gh.checked) != 1 || gh.checked[0] != "https://github.com/acme/api "+goodToken {
		t.Errorf("access checks = %q; want one with the project's token", gh.checked)
	}
	if got := audits(t, db, r.Data.ID); len(got) != 1 || got[0].action != "created" ||
		got[0].subjectType != "repository" {
		t.Errorf("audit = %+v; want one created repository event", got)
	}

	withCommand := testkit.Do[project.RepositoryResponse](t, srv, http.MethodPost, "/v1/repositories",
		map[string]any{
			"project_id": p.ID, "clone_url": "https://github.com/acme/web.git", "default_branch": "develop",
			"stack": "nextjs-web", "check_command": "bun run check",
		}, nil)
	if withCommand.Status != http.StatusCreated || withCommand.Data.CheckCommand == nil ||
		*withCommand.Data.CheckCommand != "bun run check" {
		t.Fatalf("add with override = %d %s", withCommand.Status, withCommand.Raw)
	}

	list := testkit.Do[[]project.RepositoryResponse](t, srv, http.MethodGet, "/v1/repositories?project_id="+p.ID,
		nil, nil)
	if list.Status != http.StatusOK || len(list.Data) != 2 || list.Data[0].CloneURL != "https://github.com/acme/api" {
		t.Errorf("list = %d %s; want both, by clone URL", list.Status, list.Raw)
	}
}

func TestAddRepositoryRefusals(t *testing.T) {
	db := testkit.Postgres(t)
	gh := &fakeGitHub{tokens: map[uuid.UUID]string{}}
	srv := serveWith(t, db, ownerTenant, gh)
	withToken, badToken, noToken := createProject(t, srv), createProject(t, srv), createProject(t, srv)
	gh.tokens[uuid.MustParse(withToken.ID)] = goodToken
	gh.tokens[uuid.MustParse(badToken.ID)] = "github_pat_revoked"
	theirs := createProject(t, serveAs(t, db, uuid.New()))
	add := func(projectID, url string) map[string]any {
		return map[string]any{"project_id": projectID, "clone_url": url, "default_branch": "main", "stack": "go-service"}
	}
	if r := testkit.Do[any](t, srv, http.MethodPost, "/v1/repositories", add(withToken.ID,
		"https://github.com/acme/api"), nil); r.Status != http.StatusCreated {
		t.Fatalf("first add = %d %s", r.Status, r.Raw)
	}

	tests := []struct {
		name, field, reason string
		body                map[string]any
	}{
		{"bad token", "clone_url", "ACCESS_CHECK_FAILED", add(badToken.ID, "https://github.com/acme/api")},
		{"no token", "clone_url", "ACCESS_CHECK_FAILED", add(noToken.ID, "https://github.com/acme/api")},
		{
			"repository the token cannot read", "clone_url", "ACCESS_CHECK_FAILED",
			add(withToken.ID, "https://github.com/acme/private"),
		},
		{"already added", "clone_url", "", add(withToken.ID, "https://github.com/acme/api")},
		{"not GitHub", "clone_url", "", add(withToken.ID, "https://gitlab.com/acme/api")},
		{"not https", "clone_url", "", add(withToken.ID, "http://github.com/acme/api")},
		{"credentials in the URL", "clone_url", "", add(withToken.ID, "https://x:y@github.com/acme/api")},
		{"owner only", "clone_url", "", add(withToken.ID, "https://github.com/acme")},
		{"unknown project", "project_id", "", add(uuid.NewString(), "https://github.com/acme/x")},
		{"another tenant's project", "project_id", "", add(theirs.ID, "https://github.com/acme/x")},
		{"unknown stack", "stack", "", map[string]any{
			"project_id": withToken.ID, "clone_url": "https://github.com/acme/x", "default_branch": "main",
			"stack": "rails",
		}},
		{"no branch", "default_branch", "", map[string]any{
			"project_id": withToken.ID, "clone_url": "https://github.com/acme/x", "stack": "go-service",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := testkit.Do[any](t, srv, http.MethodPost, "/v1/repositories", tt.body, nil)
			if r.Status != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", r.Status, r.Raw)
			}
			fields, _ := r.Error.Meta["fields"].(map[string]any)
			if msg, _ := fields[tt.field].(string); msg == "" {
				t.Errorf("meta.fields = %v, want a message on %s", r.Error.Meta, tt.field)
			}
			if tt.reason != "" && r.Error.Meta["reason"] != tt.reason {
				t.Errorf("reason = %v, want %s", r.Error.Meta["reason"], tt.reason)
			}
		})
	}
	for _, p := range []project.ProjectResponse{withToken, badToken, noToken} {
		list := testkit.Do[[]project.RepositoryResponse](t, srv, http.MethodGet, "/v1/repositories?project_id="+p.ID,
			nil, nil)
		if want := map[string]int{withToken.ID: 1}[p.ID]; len(list.Data) != want {
			t.Errorf("repositories of %s = %d, want %d (refused adds store nothing)", p.ID, len(list.Data), want)
		}
	}
}

func TestListRepositoriesNeedsAProjectAndStaysInTheTenant(t *testing.T) {
	db := testkit.Postgres(t)
	gh := &fakeGitHub{tokens: map[uuid.UUID]string{}}
	srv := serveWith(t, db, ownerTenant, gh)
	p := createProject(t, srv)
	gh.tokens[uuid.MustParse(p.ID)] = goodToken
	testkit.Do[any](t, srv, http.MethodPost, "/v1/repositories", map[string]any{
		"project_id": p.ID, "clone_url": "https://github.com/acme/api", "default_branch": "main", "stack": "go-service",
	}, nil)
	if r := testkit.Do[any](t, srv, http.MethodGet, "/v1/repositories", nil, nil); r.Status != http.StatusBadRequest {
		t.Errorf("list without project_id = %d, want 400", r.Status)
	}
	other := serveAs(t, db, uuid.New())
	if r := testkit.Do[[]project.RepositoryResponse](t, other, http.MethodGet, "/v1/repositories?project_id="+p.ID,
		nil, nil); r.Status != http.StatusOK || len(r.Data) != 0 {
		t.Errorf("other tenant list = %d %s, want empty", r.Status, r.Raw)
	}
}
