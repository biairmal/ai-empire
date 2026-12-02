// Package credential holds the secrets the owner stores per project. Values
// are encrypted at rest and never leave through an owner route.
package credential

import (
	"time"

	"github.com/google/uuid"
)

// Kind says what a credential is for.
type Kind string

// KindGitHubToken is a project's fine-grained GitHub token. A project has at
// most one.
const KindGitHubToken Kind = "github_token"

// Credential is one credential row without its value.
type Credential struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	ProjectID uuid.UUID
	Kind      Kind
	Last4     string
	ExpiresAt *time.Time
	Version   int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewValue is a value to store, already encrypted.
type NewValue struct {
	ProjectID  uuid.UUID
	Kind       Kind
	Ciphertext string
	Last4      string
	ExpiresAt  *time.Time
}

// auditData is what the audit log records of a stored credential: never the value.
type auditData struct {
	ProjectID uuid.UUID  `json:"project_id"`
	Kind      Kind       `json:"kind"`
	Last4     string     `json:"last4"`
	ExpiresAt *time.Time `json:"expires_at"`
}
