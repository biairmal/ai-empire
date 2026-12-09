package credential

import (
	"strings"
	"time"
)

// StoreRequest is the body of POST /v1/credentials. Set project_id or
// client_id, or neither for a tenant-wide model_subscription. A GitHub token
// replaces the one its project or client had.
type StoreRequest struct {
	ProjectID *string    `json:"project_id" validate:"omitnil,uuid"`
	ClientID  *string    `json:"client_id" validate:"omitnil,uuid"`
	Kind      string     `json:"kind" validate:"required,oneof=github_token model_subscription model_api_key"`
	Value     string     `json:"value" validate:"required,min=8,max=500"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// CredentialResponse is one credential: never its value, only its last four
// characters and expiry. project_id and client_id are both null for a tenant's.
type CredentialResponse struct { //nolint:revive // named for its resource
	ID        string     `json:"id" validate:"required"`
	ProjectID *string    `json:"project_id"`
	ClientID  *string    `json:"client_id"`
	Kind      string     `json:"kind" validate:"required" enums:"github_token,model_subscription,model_api_key"`
	Last4     string     `json:"last4" validate:"required"`
	ExpiresAt *time.Time `json:"expires_at"`
	Version   int        `json:"version" validate:"required"`
	CreatedAt time.Time  `json:"created_at" validate:"required"`
	UpdatedAt time.Time  `json:"updated_at" validate:"required"`
}

func newCredentialResponse(c *Credential) *CredentialResponse {
	out := &CredentialResponse{
		ID: c.ID.String(), Kind: string(c.Kind), Last4: c.Last4,
		Version: c.Version, CreatedAt: c.CreatedAt.UTC(), UpdatedAt: c.UpdatedAt.UTC(),
	}
	if c.ProjectID != nil {
		id := c.ProjectID.String()
		out.ProjectID = &id
	}
	if c.ClientID != nil {
		id := c.ClientID.String()
		out.ClientID = &id
	}
	if c.ExpiresAt != nil {
		at := c.ExpiresAt.UTC()
		out.ExpiresAt = &at
	}
	return out
}

// trim drops spaces a paste may carry around the value.
func (r *StoreRequest) trim() { r.Value = strings.TrimSpace(r.Value) }
