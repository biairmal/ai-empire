// Package project holds the owner's clients and projects.
package project

import (
	"time"

	"github.com/google/uuid"
)

// Start modes of a project: automatic queues a new task at once, manual
// leaves it in the backlog until the owner starts it.
const (
	StartAutomatic = "automatic"
	StartManual    = "manual"
)

// DefaultMaxAttempts is a project's attempt limit when the owner sets none.
const DefaultMaxAttempts = 3

// Client groups a customer's projects so their work stays apart.
type Client struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	Name      string
	Version   int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Project is one project row. ClientID is nil for a personal project.
type Project struct {
	ID                    uuid.UUID
	TenantID              uuid.UUID
	ClientID              *uuid.UUID
	Name                  string
	StartMode             string
	MergeApprovalRequired bool
	MaxAttempts           int
	Version               int
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// NewProject is what CreateProject writes, with defaults already applied.
// Its JSON form is the audit event's data.
type NewProject struct {
	ClientID              *uuid.UUID `json:"client_id"`
	Name                  string     `json:"name"`
	StartMode             string     `json:"start_mode"`
	MergeApprovalRequired bool       `json:"merge_approval_required"`
	MaxAttempts           int        `json:"max_attempts"`
}

// Patch names the columns an update writes; a nil field is left
// untouched. Its JSON form is the audit event's data.
type Patch struct {
	Name                  *string `json:"name,omitempty"`
	StartMode             *string `json:"start_mode,omitempty"`
	MergeApprovalRequired *bool   `json:"merge_approval_required,omitempty"`
	MaxAttempts           *int    `json:"max_attempts,omitempty"`
}
