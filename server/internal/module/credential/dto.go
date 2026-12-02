package credential

import (
	"strings"
	"time"
)

// StoreRequest is the body of POST /v1/credentials. A project's GitHub token
// replaces the one it had.
type StoreRequest struct {
	ProjectID string     `json:"project_id" validate:"required,uuid"`
	Kind      string     `json:"kind" validate:"required,oneof=github_token"`
	Value     string     `json:"value" validate:"required,min=8,max=500"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// CredentialResponse is one credential: never its value, only its last four
// characters and expiry.
type CredentialResponse struct { //nolint:revive // named for its resource
	ID        string     `json:"id" validate:"required"`
	ProjectID string     `json:"project_id" validate:"required"`
	Kind      string     `json:"kind" validate:"required" enums:"github_token"`
	Last4     string     `json:"last4" validate:"required"`
	ExpiresAt *time.Time `json:"expires_at"`
	Version   int        `json:"version" validate:"required"`
	CreatedAt time.Time  `json:"created_at" validate:"required"`
	UpdatedAt time.Time  `json:"updated_at" validate:"required"`
}

func newCredentialResponse(c *Credential) *CredentialResponse {
	out := &CredentialResponse{
		ID: c.ID.String(), ProjectID: c.ProjectID.String(), Kind: string(c.Kind), Last4: c.Last4,
		Version: c.Version, CreatedAt: c.CreatedAt.UTC(), UpdatedAt: c.UpdatedAt.UTC(),
	}
	if c.ExpiresAt != nil {
		at := c.ExpiresAt.UTC()
		out.ExpiresAt = &at
	}
	return out
}

// trim drops spaces a paste may carry around the value.
func (r *StoreRequest) trim() { r.Value = strings.TrimSpace(r.Value) }
