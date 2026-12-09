// Package credential holds the secrets the owner stores per project, client or
// tenant. Values are encrypted at rest and never leave through an owner route.
package credential

import (
	"time"

	"github.com/google/uuid"
)

// Kind says what a credential is for.
type Kind string

// Kinds of credential. A project or client has at most one GitHub token. A
// model_subscription is the owner's own subscription token: never a client's,
// and never used by a project with a client (ADR 0003). A model_api_key
// belongs to a project or a client.
const (
	KindGitHubToken       Kind = "github_token"
	KindModelSubscription Kind = "model_subscription"
	KindModelAPIKey       Kind = "model_api_key" //nolint:gosec // a kind name, not a secret
)

// Credential is one credential row without its value. At most one of
// ProjectID and ClientID is set; neither means the tenant's.
type Credential struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	ProjectID *uuid.UUID
	ClientID  *uuid.UUID
	Kind      Kind
	Last4     string
	ExpiresAt *time.Time
	Version   int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewValue is a value to store, already encrypted.
type NewValue struct {
	ProjectID  *uuid.UUID
	ClientID   *uuid.UUID
	Kind       Kind
	Ciphertext string
	Last4      string
	ExpiresAt  *time.Time
}

// auditData is what the audit log records of a stored credential: never the value.
type auditData struct {
	ProjectID *uuid.UUID `json:"project_id"`
	ClientID  *uuid.UUID `json:"client_id"`
	Kind      Kind       `json:"kind"`
	Last4     string     `json:"last4"`
	ExpiresAt *time.Time `json:"expires_at"`
}
