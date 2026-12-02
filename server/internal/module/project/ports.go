package project

import (
	"context"

	"github.com/google/uuid"
)

// Tokens reads a project's GitHub token. It returns errorz.NotFound when the
// project has none. internal/app wires the credential module here.
type Tokens interface {
	GitHubToken(ctx context.Context, projectID uuid.UUID) (string, error)
}

// AccessChecker asks GitHub whether token can read the repository at
// cloneURL. A non-nil error says why not, in words shown to the owner.
type AccessChecker interface {
	CheckAccess(ctx context.Context, cloneURL, token string) error
}
