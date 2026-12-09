package task_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/biairmal/go-sdk/lib/auth"
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/biairmal/go-sdk/lib/tracer"
	"github.com/biairmal/go-sdk/lib/validator"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/module/task"
	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
	"github.com/biairmal/ai-empire/server/internal/platform/testkit"
)

var (
	ownerTenant = uuid.MustParse("00000000-0000-4000-8000-0000000000a1")
	ownerID     = uuid.MustParse("00000000-0000-4000-8000-0000000000b1")
)

func serveAs(t *testing.T, db *sqlkit.DB, tenant uuid.UUID) *httptest.Server {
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
	task.New(task.Deps{
		DB: db, V: validator.New(validator.Config{FieldNameTag: "json"}), Tracer: tracer.NewNoOp(),
	}).Register(rt)
	return testkit.Server(t, r)
}

// seed inserts a project (with the given start mode) and one repository of it.
func seed(t *testing.T, db *sqlkit.DB, startMode string) (projectID, repoID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	err := db.Leader().QueryRowContext(ctx,
		`INSERT INTO project (tenant_id, created_by, name, start_mode, merge_approval_required, max_attempts)
		 VALUES ($1, $2, 'P', $3, true, 3) RETURNING id`, ownerTenant, ownerID, startMode).Scan(&projectID)
	if err != nil {
		t.Fatal(err)
	}
	err = db.Leader().QueryRowContext(ctx,
		`INSERT INTO repository (tenant_id, created_by, project_id, clone_url, default_branch, stack)
		 VALUES ($1, $2, $3, 'https://github.com/o/r', 'main', 'go-service') RETURNING id`,
		ownerTenant, ownerID, projectID).Scan(&repoID)
	if err != nil {
		t.Fatal(err)
	}
	return projectID, repoID
}

func create(t *testing.T, srv *httptest.Server, project, repo uuid.UUID) testkit.Response[task.TaskResponse] {
	t.Helper()
	return testkit.Do[task.TaskResponse](t, srv, http.MethodPost, "/v1/tasks", map[string]any{
		"project_id": project.String(), "repository_id": repo.String(), "title": "Do it", "brief": "<b>plain</b>",
	}, nil)
}

func act(t *testing.T, srv *httptest.Server, id, action string) testkit.Response[task.TaskResponse] {
	t.Helper()
	return testkit.Do[task.TaskResponse](t, srv, http.MethodPost, "/v1/tasks/"+id+"/"+action, nil, nil)
}

func TestManualProjectTaskLifecycleIsAudited(t *testing.T) {
	db := testkit.Postgres(t)
	srv := serveAs(t, db, ownerTenant)
	p, r := seed(t, db, "manual")

	c := create(t, srv, p, r)
	if c.Status != http.StatusCreated || c.Data.Status != "backlog" || c.Data.Priority != "normal" {
		t.Fatalf("create = %d %s", c.Status, c.Raw)
	}
	if !slices.Equal(c.Data.Actions, []string{"start", "cancel"}) {
		t.Errorf("backlog actions = %v", c.Data.Actions)
	}
	id := c.Data.ID

	if got := act(t, srv, id, "unstart"); got.Status != http.StatusConflict {
		t.Errorf("unstart a backlog task = %d, want 409: %s", got.Status, got.Raw)
	}
	if got := act(t, srv, id, "start"); got.Status != http.StatusOK || got.Data.Status != "queued" {
		t.Fatalf("start = %d %s", got.Status, got.Raw)
	}
	if got := act(t, srv, id, "start"); got.Status != http.StatusConflict {
		t.Errorf("start twice = %d, want 409", got.Status)
	}
	if got := act(t, srv, id, "unstart"); got.Data.Status != "backlog" {
		t.Errorf("unstart = %s", got.Raw)
	}
	if got := act(t, srv, id, "cancel"); got.Data.Status != "cancelled" || len(got.Data.Actions) != 0 {
		t.Errorf("cancel = %s", got.Raw)
	}
	if got := act(t, srv, id, "cancel"); got.Status != http.StatusConflict {
		t.Errorf("cancel twice = %d, want 409", got.Status)
	}

	a := testkit.Do[task.AuditResponse](t, srv, http.MethodGet, "/v1/tasks/"+id+"/audit", nil, nil)
	var actions, tos []string
	for _, e := range a.Data.Items {
		if e.ActorKind != "owner" || e.ActorID != ownerID.String() || e.CreatedAt.IsZero() {
			t.Errorf("audit event %+v: want the owner as actor, with a time", e)
		}
		actions = append(actions, e.Action)
		if to, ok := e.Data["to"].(string); ok {
			tos = append(tos, to)
		}
	}
	if !slices.Equal(actions, []string{"created", "status_changed", "status_changed", "status_changed"}) ||
		!slices.Equal(tos, []string{"queued", "backlog", "cancelled"}) {
		t.Errorf("audit = %v then %v", actions, tos)
	}
}

func TestAutomaticProjectQueuesOnCreation(t *testing.T) {
	db := testkit.Postgres(t)
	srv := serveAs(t, db, ownerTenant)
	p, r := seed(t, db, "automatic")
	c := create(t, srv, p, r)
	if c.Status != http.StatusCreated || c.Data.Status != "queued" {
		t.Fatalf("create = %d %s", c.Status, c.Raw)
	}
	a := testkit.Do[task.AuditResponse](t, srv, http.MethodGet, "/v1/tasks/"+c.Data.ID+"/audit", nil, nil)
	if len(a.Data.Items) != 2 {
		t.Errorf("audit = %+v, want created and queued", a.Data.Items)
	}
}

func TestCreateValidation(t *testing.T) {
	db := testkit.Postgres(t)
	srv := serveAs(t, db, ownerTenant)
	p, r := seed(t, db, "manual")
	otherProject, _ := seed(t, db, "manual")
	ok := func() map[string]any {
		return map[string]any{"project_id": p.String(), "repository_id": r.String(), "title": "t", "brief": "b"}
	}
	tests := []struct {
		name string
		edit func(map[string]any)
	}{
		{"repository of another project", func(m map[string]any) { m["project_id"] = otherProject.String() }},
		{"unknown repository", func(m map[string]any) { m["repository_id"] = uuid.NewString() }},
		{"blank title", func(m map[string]any) { m["title"] = "   " }},
		{"no brief", func(m map[string]any) { m["brief"] = "" }},
		{"bad priority", func(m map[string]any) { m["priority"] = "urgent" }},
		{"unknown field", func(m map[string]any) { m["status"] = "done" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := ok()
			tt.edit(body)
			got := testkit.Do[task.TaskResponse](t, srv, http.MethodPost, "/v1/tasks", body, nil)
			if got.Status != http.StatusBadRequest {
				t.Errorf("status = %d, want 400: %s", got.Status, got.Raw)
			}
		})
	}
}

func TestOtherTenantCannotSeeOrChangeATask(t *testing.T) {
	db := testkit.Postgres(t)
	p, r := seed(t, db, "manual")
	c := create(t, serveAs(t, db, ownerTenant), p, r)
	other := serveAs(t, db, uuid.New())
	if got := act(t, other, c.Data.ID, "cancel"); got.Status != http.StatusNotFound {
		t.Errorf("cancel as another tenant = %d, want 404", got.Status)
	}
	got := testkit.Do[task.AuditResponse](t, other, http.MethodGet, "/v1/tasks/"+c.Data.ID+"/audit", nil, nil)
	if got.Status != http.StatusNotFound {
		t.Errorf("audit as another tenant = %d, want 404", got.Status)
	}
}

func TestBoardColumnsAndProjectFilter(t *testing.T) {
	db := testkit.Postgres(t)
	srv := serveAs(t, db, ownerTenant)
	p1, r1 := seed(t, db, "manual")
	p2, r2 := seed(t, db, "automatic")
	a := create(t, srv, p1, r1) // backlog
	create(t, srv, p2, r2)      // queued
	gone := create(t, srv, p1, r1)
	act(t, srv, gone.Data.ID, "cancel")
	// A blocked task is "waiting for you"; no API blocks a task yet.
	if _, err := db.Leader().ExecContext(context.Background(),
		`UPDATE task SET status = 'blocked' WHERE id = $1`, a.Data.ID); err != nil {
		t.Fatal(err)
	}

	counts := func(path string) map[string]int {
		b := testkit.Do[task.BoardResponse](t, srv, http.MethodGet, path, nil, nil)
		if b.Status != http.StatusOK {
			t.Fatalf("%s = %d %s", path, b.Status, b.Raw)
		}
		out := map[string]int{}
		for _, c := range b.Data.Columns {
			out[c.Key] = len(c.Cards)
		}
		return out
	}
	all := counts("/v1/board")
	if all["waiting_for_you"] != 1 || all["queued"] != 1 || all["backlog"] != 0 || all["done"] != 0 {
		t.Errorf("board = %v; want blocked under waiting_for_you, queued 1, cancelled hidden", all)
	}
	if one := counts("/v1/board?project_id=" + p2.String()); one["queued"] != 1 || one["waiting_for_you"] != 0 {
		t.Errorf("project board = %v", one)
	}
	bad := testkit.Do[task.BoardResponse](t, srv, http.MethodGet, "/v1/board?project_id=x", nil, nil)
	if got := bad; got.Status != http.StatusBadRequest {
		t.Errorf("bad project_id = %d, want 400", got.Status)
	}
}

func TestAuditRowsCannotBeAltered(t *testing.T) {
	db := testkit.Postgres(t)
	srv := serveAs(t, db, ownerTenant)
	p, r := seed(t, db, "manual")
	create(t, srv, p, r)
	for _, q := range []string{`UPDATE audit_event SET action = 'x'`, `DELETE FROM audit_event`} {
		if _, err := db.Leader().ExecContext(context.Background(), q); err == nil {
			t.Errorf("%q succeeded; the audit log must be append-only", q)
		}
	}
}

func TestRacingActionsHaveOneWinner(t *testing.T) {
	db := testkit.Postgres(t)
	srv := serveAs(t, db, ownerTenant)
	p, r := seed(t, db, "manual")
	id := create(t, srv, p, r).Data.ID

	const racers = 6
	codes := make(chan int, racers)
	for range racers {
		go func() { codes <- act(t, srv, id, "start").Status }()
	}
	ok, conflict := 0, 0
	for range racers {
		switch <-codes {
		case http.StatusOK:
			ok++
		case http.StatusConflict:
			conflict++
		}
	}
	if ok != 1 || conflict != racers-1 {
		t.Errorf("start x%d: %d ok, %d conflict; want one winner", racers, ok, conflict)
	}
	a := testkit.Do[task.AuditResponse](t, srv, http.MethodGet, "/v1/tasks/"+id+"/audit", nil, nil)
	if len(a.Data.Items) != 2 {
		t.Errorf("audit rows = %d, want created and one status change", len(a.Data.Items))
	}
}

func TestBoardKeepsOldOpenTasksBehindManyDone(t *testing.T) {
	db := testkit.Postgres(t)
	srv := serveAs(t, db, ownerTenant)
	p, r := seed(t, db, "manual")
	old := create(t, srv, p, r)
	for range 60 {
		d := create(t, srv, p, r)
		q := `UPDATE task SET status = 'done' WHERE id = $1`
		if _, err := db.Leader().ExecContext(context.Background(), q, d.Data.ID); err != nil {
			t.Fatal(err)
		}
	}
	b := testkit.Do[task.BoardResponse](t, srv, http.MethodGet, "/v1/board", nil, nil)
	got := map[string]int{}
	for _, c := range b.Data.Columns {
		got[c.Key] = len(c.Cards)
	}
	if got["backlog"] != 1 || got["done"] != 50 {
		t.Errorf("board = %v; want the old backlog task and 50 done", got)
	}
	_ = old
}
