// Package project holds the owner's clients, projects and repositories.
package project

import (
	"time"

	"github.com/google/uuid"
)

// StartMode says whether a new task starts by itself.
type StartMode string

// Start modes of a project: automatic queues a new task at once, manual
// leaves it in the backlog until the owner starts it.
const (
	StartAutomatic StartMode = "automatic"
	StartManual    StartMode = "manual"
)

// Defaults of a new project, and the bounds of its attempt limit. The
// service applies them; the database only checks the bounds.
const (
	DefaultStartMode             = StartManual
	DefaultMergeApprovalRequired = true
	DefaultMaxAttempts           = 3
	MinAttempts                  = 1
	MaxAttempts                  = 100
)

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
	StartMode             StartMode
	MergeApprovalRequired bool
	MaxAttempts           int
	ModelCredentialID     *uuid.UUID
	Version               int
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// NewProject is what CreateProject is asked for. A nil or empty setting
// takes its default.
type NewProject struct {
	ClientID              *uuid.UUID
	Name                  string
	StartMode             StartMode
	MergeApprovalRequired *bool
	MaxAttempts           *int
}

// projectValues is a new project with every default applied: what is
// inserted, and the created audit event's data.
type projectValues struct {
	ClientID              *uuid.UUID `json:"client_id"`
	Name                  string     `json:"name"`
	StartMode             StartMode  `json:"start_mode"`
	MergeApprovalRequired bool       `json:"merge_approval_required"`
	MaxAttempts           int        `json:"max_attempts"`
}

// withDefaults fills the settings p leaves out.
func (p *NewProject) withDefaults() *projectValues {
	v := &projectValues{
		ClientID: p.ClientID, Name: p.Name, StartMode: p.StartMode,
		MergeApprovalRequired: DefaultMergeApprovalRequired, MaxAttempts: DefaultMaxAttempts,
	}
	if v.StartMode == "" {
		v.StartMode = DefaultStartMode
	}
	if p.MergeApprovalRequired != nil {
		v.MergeApprovalRequired = *p.MergeApprovalRequired
	}
	if p.MaxAttempts != nil {
		v.MaxAttempts = *p.MaxAttempts
	}
	return v
}

// Patch names the columns an update writes; a nil field is left untouched.
// Its JSON form is the updated audit event's data.
type Patch struct {
	Name                  *string    `json:"name,omitempty"`
	StartMode             *StartMode `json:"start_mode,omitempty"`
	MergeApprovalRequired *bool      `json:"merge_approval_required,omitempty"`
	MaxAttempts           *int       `json:"max_attempts,omitempty"`
	ModelCredentialID     *uuid.UUID `json:"model_credential_id,omitempty"`
}

// without returns p minus the fields that already hold their value in cur.
func (p *Patch) without(cur *Project) *Patch {
	out := &Patch{}
	if p.Name != nil && *p.Name != cur.Name {
		out.Name = p.Name
	}
	if p.StartMode != nil && *p.StartMode != cur.StartMode {
		out.StartMode = p.StartMode
	}
	if p.MergeApprovalRequired != nil && *p.MergeApprovalRequired != cur.MergeApprovalRequired {
		out.MergeApprovalRequired = p.MergeApprovalRequired
	}
	if p.MaxAttempts != nil && *p.MaxAttempts != cur.MaxAttempts {
		out.MaxAttempts = p.MaxAttempts
	}
	if p.ModelCredentialID != nil && (cur.ModelCredentialID == nil || *p.ModelCredentialID != *cur.ModelCredentialID) {
		out.ModelCredentialID = p.ModelCredentialID
	}
	return out
}

// empty reports whether p changes nothing.
func (p *Patch) empty() bool { return *p == Patch{} }

// Stack names the toolchain a repository is built with; it picks the image a
// task runs in and the default check command.
type Stack string

// Stacks a repository can have.
const (
	StackGoService Stack = "go-service"
	StackNextJSWeb Stack = "nextjs-web"
)

// Repo is one repository row. CheckCommand nil means the stack's own.
type Repo struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	ProjectID     uuid.UUID
	CloneURL      string
	DefaultBranch string
	Stack         Stack
	CheckCommand  *string
	Version       int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// NewRepo is a repository to add: what is inserted, and the created audit
// event's data.
type NewRepo struct {
	ProjectID     uuid.UUID `json:"project_id"`
	CloneURL      string    `json:"clone_url"`
	DefaultBranch string    `json:"default_branch"`
	Stack         Stack     `json:"stack"`
	CheckCommand  *string   `json:"check_command"`
}
