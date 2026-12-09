package project

import (
	"strings"
	"time"

	"github.com/biairmal/go-sdk/lib/common/dto"
)

// ClientRequest is the body of POST /v1/clients and PATCH /v1/clients/{id}.
type ClientRequest struct {
	Name string `json:"name" validate:"required,max=200"`
}

// ClientResponse is one client. Version goes back in If-Match on the next PATCH.
type ClientResponse struct {
	ID        string    `json:"id" validate:"required"`
	Name      string    `json:"name" validate:"required"`
	Version   int       `json:"version" validate:"required"`
	CreatedAt time.Time `json:"created_at" validate:"required"`
	UpdatedAt time.Time `json:"updated_at" validate:"required"`
}

// ClientPageResponse is the data of GET /v1/clients.
type ClientPageResponse = dto.PageResponse[ClientResponse]

func newClientResponse(c *Client) *ClientResponse {
	return &ClientResponse{
		ID: c.ID.String(), Name: c.Name, Version: c.Version, CreatedAt: c.CreatedAt.UTC(), UpdatedAt: c.UpdatedAt.UTC(),
	}
}

// CreateProjectRequest is the body of POST /v1/projects. No client_id makes a
// personal project. Absent settings take their defaults: manual start, merges
// need approval, 3 attempts.
type CreateProjectRequest struct {
	ClientID              *string `json:"client_id" validate:"omitnil,uuid"`
	Name                  string  `json:"name" validate:"required,max=200"`
	StartMode             string  `json:"start_mode" validate:"omitempty,oneof=automatic manual"`
	MergeApprovalRequired *bool   `json:"merge_approval_required"`
	MaxAttempts           *int    `json:"max_attempts" validate:"omitnil,min=1,max=100"`
}

// UpdateProjectRequest is the body of PATCH /v1/projects/{id}. Absent fields
// keep their value; the client cannot change. The version comes from If-Match.
type UpdateProjectRequest struct {
	Name                  *string `json:"name" validate:"omitnil,min=1,max=200"`
	StartMode             *string `json:"start_mode" validate:"omitnil,oneof=automatic manual"`
	MergeApprovalRequired *bool   `json:"merge_approval_required"`
	MaxAttempts           *int    `json:"max_attempts" validate:"omitnil,min=1,max=100"`
	// ModelCredentialID sets the default model credential: the project's own, its
	// client's, or for a project with no client a tenant subscription.
	ModelCredentialID *string `json:"model_credential_id" validate:"omitnil,uuid"`
}

// ProjectResponse is one project. ClientID is null for a personal project.
type ProjectResponse struct { //nolint:revive // named for its resource: the package holds clients too
	ID                    string    `json:"id" validate:"required"`
	ClientID              *string   `json:"client_id"`
	Name                  string    `json:"name" validate:"required"`
	StartMode             string    `json:"start_mode" validate:"required" enums:"automatic,manual"`
	MergeApprovalRequired bool      `json:"merge_approval_required" validate:"required"`
	MaxAttempts           int       `json:"max_attempts" validate:"required"`
	ModelCredentialID     *string   `json:"model_credential_id"`
	Version               int       `json:"version" validate:"required"`
	CreatedAt             time.Time `json:"created_at" validate:"required"`
	UpdatedAt             time.Time `json:"updated_at" validate:"required"`
}

// ProjectPageResponse is the data of GET /v1/projects.
type ProjectPageResponse = dto.PageResponse[ProjectResponse] //nolint:revive // resource-named DTO

func newProjectResponse(p *Project) *ProjectResponse {
	out := &ProjectResponse{
		ID: p.ID.String(), Name: p.Name, StartMode: string(p.StartMode), MergeApprovalRequired: p.MergeApprovalRequired,
		MaxAttempts: p.MaxAttempts, Version: p.Version, CreatedAt: p.CreatedAt.UTC(), UpdatedAt: p.UpdatedAt.UTC(),
	}
	if p.ClientID != nil {
		id := p.ClientID.String()
		out.ClientID = &id
	}
	if p.ModelCredentialID != nil {
		id := p.ModelCredentialID.String()
		out.ModelCredentialID = &id
	}
	return out
}

// pageOf maps a page of rows to a page of responses.
func pageOf[R, T any](p *dto.PageResponse[R], to func(*R) *T) *dto.PageResponse[T] {
	items := make([]*T, len(p.Items))
	for i, r := range p.Items {
		items[i] = to(r)
	}
	return &dto.PageResponse[T]{
		Items: items, Total: p.Total, Page: p.Page, Size: p.Size, TotalPages: p.TotalPages,
		HasPrev: p.HasPrev, HasNext: p.HasNext,
	}
}

// trim drops surrounding spaces from names before validation, so a name of
// only spaces is refused as empty.
func (r *ClientRequest) trim() { r.Name = strings.TrimSpace(r.Name) }

func (r *CreateProjectRequest) trim() { r.Name = strings.TrimSpace(r.Name) }

func (r *UpdateProjectRequest) trim() {
	if r.Name != nil {
		name := strings.TrimSpace(*r.Name)
		r.Name = &name
	}
}

// CreateRepositoryRequest is the body of POST /v1/repositories. The clone
// URL is a GitHub HTTPS URL; check_command, when set, replaces the stack's.
type CreateRepositoryRequest struct {
	ProjectID     string  `json:"project_id" validate:"required,uuid"`
	CloneURL      string  `json:"clone_url" validate:"required,max=500"`
	DefaultBranch string  `json:"default_branch" validate:"required,max=255"`
	Stack         string  `json:"stack" validate:"required,oneof=go-service nextjs-web"`
	CheckCommand  *string `json:"check_command" validate:"omitnil,max=1000"`
}

// RepositoryResponse is one repository. CheckCommand is null when the
// stack's own check command runs.
type RepositoryResponse struct {
	ID            string    `json:"id" validate:"required"`
	ProjectID     string    `json:"project_id" validate:"required"`
	CloneURL      string    `json:"clone_url" validate:"required"`
	DefaultBranch string    `json:"default_branch" validate:"required"`
	Stack         string    `json:"stack" validate:"required" enums:"go-service,nextjs-web"`
	CheckCommand  *string   `json:"check_command"`
	Version       int       `json:"version" validate:"required"`
	CreatedAt     time.Time `json:"created_at" validate:"required"`
	UpdatedAt     time.Time `json:"updated_at" validate:"required"`
}

func newRepositoryResponse(r *Repo) *RepositoryResponse {
	return &RepositoryResponse{
		ID: r.ID.String(), ProjectID: r.ProjectID.String(), CloneURL: r.CloneURL, DefaultBranch: r.DefaultBranch,
		Stack: string(r.Stack), CheckCommand: r.CheckCommand, Version: r.Version, CreatedAt: r.CreatedAt.UTC(),
		UpdatedAt: r.UpdatedAt.UTC(),
	}
}

// trim drops surrounding spaces and a trailing slash, and clears a blank
// check command so the stack's applies.
func (r *CreateRepositoryRequest) trim() {
	r.CloneURL = strings.TrimSuffix(strings.TrimSpace(r.CloneURL), "/")
	r.DefaultBranch = strings.TrimSpace(r.DefaultBranch)
	if r.CheckCommand != nil {
		if c := strings.TrimSpace(*r.CheckCommand); c != "" {
			r.CheckCommand = &c
		} else {
			r.CheckCommand = nil
		}
	}
}
