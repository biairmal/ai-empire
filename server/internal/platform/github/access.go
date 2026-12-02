// Package github talks to GitHub over plain HTTP, so the server needs no git
// binary.
package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Client calls GitHub with HTTP.
type Client struct {
	HTTP *http.Client
}

// NewClient returns a Client whose requests give up after 10 seconds.
func NewClient() Client { return Client{HTTP: &http.Client{Timeout: 10 * time.Second}} }

// CheckAccess asks the git host whether token can push to the repository at
// cloneURL, with the smart-HTTP ref advertisement git push starts with. Push,
// not fetch: a public repository answers a fetch for any valid token, but a
// push only for one granted on it. A nil error means it can; otherwise the
// error says why in words the owner can act on, and never holds the token.
func (c Client) CheckAccess(ctx context.Context, cloneURL, token string) error {
	u := strings.TrimSuffix(cloneURL, "/")
	if !strings.HasSuffix(u, ".git") {
		u += ".git"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u+"/info/refs?service=git-receive-pack", http.NoBody)
	if err != nil {
		return errors.New("the clone URL is not a valid URL")
	}
	req.SetBasicAuth("x-access-token", token)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach %s", req.URL.Host)
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusOK:
		if !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/x-git-receive-pack-advertisement") {
			return errors.New("the clone URL is not a git repository")
		}
		return nil
	case http.StatusUnauthorized:
		return errors.New("GitHub rejected the token: it is wrong, expired or revoked")
	case http.StatusForbidden:
		return errors.New("the token cannot push to this repository: give it Contents read and write on it")
	case http.StatusNotFound:
		return errors.New("repository not found, or the token has no access to it")
	default:
		return fmt.Errorf("GitHub answered %d; try again later", resp.StatusCode)
	}
}
