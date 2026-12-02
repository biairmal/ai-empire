package task

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
)

func TestBoardShowsEveryColumnEmpty(t *testing.T) {
	r := chi.NewRouter()
	New().Register(routesOn(r))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/board", http.NoBody))

	var body struct {
		Data BoardResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/board = %d %s (%v)", rec.Code, rec.Body, err)
	}
	keys := make([]string, len(body.Data.Columns))
	for i, c := range body.Data.Columns {
		keys[i] = c.Key
	}
	want := []string{"backlog", "queued", "in_progress", "waiting_for_you", "done"}
	if !slices.Equal(keys, want) {
		t.Errorf("columns = %v, want %v", keys, want)
	}
	// An empty column is [], never null, so the web app can map over it.
	if n := strings.Count(rec.Body.String(), `"cards":[]`); n != len(want) {
		t.Errorf("empty card lists = %d, want %d: %s", n, len(want), rec.Body)
	}
}

// routesOn mounts /v1 on r and returns it as the module's API group.
func routesOn(r chi.Router) *httpx.Routes {
	rt := &httpx.Routes{Root: r}
	r.Route("/v1", func(v1 chi.Router) { rt.API = v1 })
	return rt
}
