package project

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Tokens reads a project's GitHub token. It returns errorz.NotFound when the
// project has none. internal/app wires the credential module here.
type Tokens interface {
	GitHubToken(ctx context.Context, projectID uuid.UUID) (string, error)
}

// Credential kinds the project module cares about: the values of
// credential.Kind, spelled here because modules do not import each other.
const (
	kindModelSubscription = "model_subscription"
	kindModelAPIKey       = "model_api_key" //nolint:gosec // a kind name, not a secret
)

// ModelCredentials says whose a credential is. It returns errorz.NotFound
// when the caller's tenant has no such credential. At most one of projectID
// and clientID is set; neither means the tenant's. expiresAt is nil when it
// never expires. internal/app wires the credential module here.
type ModelCredentials interface {
	CredentialScope(
		ctx context.Context, id uuid.UUID,
	) (kind string, projectID, clientID *uuid.UUID, expiresAt *time.Time, err error)
}

// AccessChecker asks GitHub whether token can read the repository at
// cloneURL. A non-nil error says why not, in words shown to the owner.
type AccessChecker interface {
	CheckAccess(ctx context.Context, cloneURL, token string) error
}
