package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCheckAccess(t *testing.T) {
	const good = "github_pat_good"
	var gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
		user, pass, ok := r.BasicAuth()
		switch {
		case strings.Contains(r.URL.Path, "/missing"):
			w.WriteHeader(http.StatusNotFound)
		case strings.Contains(r.URL.Path, "/forbidden"):
			w.WriteHeader(http.StatusForbidden)
		case strings.Contains(r.URL.Path, "/broken"):
			w.WriteHeader(http.StatusBadGateway)
		case strings.Contains(r.URL.Path, "/html"):
			w.Header().Set("Content-Type", "text/html")
		case !ok || user != "x-access-token" || pass != good:
			w.WriteHeader(http.StatusUnauthorized)
		default:
			w.Header().Set("Content-Type", "application/x-git-receive-pack-advertisement")
		}
	}))
	t.Cleanup(srv.Close)
	unreachable := httptest.NewServer(http.NotFoundHandler())
	unreachable.Close()

	c := Client{HTTP: srv.Client()}
	tests := []struct {
		name, url, token, wantErr string
	}{
		{"pass", srv.URL + "/o/r.git", good, ""},
		{"pass without .git", srv.URL + "/o/r", good, ""},
		{"bad token", srv.URL + "/o/r.git", "nope", "rejected the token"},
		{"no such repository", srv.URL + "/o/missing.git", good, "not found"},
		{"forbidden", srv.URL + "/o/forbidden.git", good, "cannot push"},
		{"server error", srv.URL + "/o/broken.git", good, "502"},
		{"not a git server", srv.URL + "/o/html.git", good, "not a git repository"},
		{"unreachable", unreachable.URL + "/o/r.git", good, "could not reach"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := c.CheckAccess(context.Background(), tt.url, tt.token)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("err = %v, want nil", err)
				}
				if gotPath != "/o/r.git/info/refs" || gotQuery != "service=git-receive-pack" {
					t.Errorf("request = %s?%s, want /o/r.git/info/refs?service=git-receive-pack", gotPath, gotQuery)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want it to mention %q", err, tt.wantErr)
			}
			if strings.Contains(err.Error(), tt.token) {
				t.Errorf("err %q holds the token", err)
			}
		})
	}
}
