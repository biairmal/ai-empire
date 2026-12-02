package project

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/biairmal/go-sdk/lib/errorz"
	"github.com/biairmal/go-sdk/lib/httpkit/response"
	"github.com/biairmal/go-sdk/lib/validator"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
	"github.com/biairmal/ai-empire/server/internal/platform/listquery"
)

// Handler is the HTTP side of clients, projects and repositories. The owner group already
// checks empire:manage.
type Handler struct {
	svc  *Service
	v    validator.Validator
	list listquery.ListParseConfig
}

// NewHandler returns the client and project handlers.
func NewHandler(cfg Config, svc *Service, v validator.Validator) *Handler {
	return &Handler{svc: svc, v: v, list: listquery.ListParseConfig{
		MaxSize:           cfg.ListMaxSize,
		AllowedSortFields: []string{"name", "created_at", "updated_at"},
	}}
}

// RegisterClients mounts /v1/clients.
func (h *Handler) RegisterClients(r chi.Router) {
	r.Post("/", httpx.Handle(h.createClient))
	r.Get("/", httpx.Handle(h.listClients))
	r.Get("/{id}", httpx.Handle(h.getClient))
	r.Patch("/{id}", httpx.Handle(h.updateClient))
}

// RegisterProjects mounts /v1/projects.
func (h *Handler) RegisterProjects(r chi.Router) {
	r.Post("/", httpx.Handle(h.createProject))
	r.Get("/", httpx.Handle(h.listProjects))
	r.Get("/{id}", httpx.Handle(h.getProject))
	r.Patch("/{id}", httpx.Handle(h.updateProject))
}

// createClient answers POST /v1/clients with 201 and the new client.
//
//	@Summary     Create a client
//	@Description Creates a client. Audited. Needs empire:manage.
//	@Tags        clients
//	@Accept      json
//	@Produce     json
//	@Param       body body project.ClientRequest true "Request body"
//	@Security    BearerAuth
//	@Success     201 {object} response.BaseResponse[project.ClientResponse]
//	@Failure     400 {object} response.BaseResponse[any] "Invalid body or validation error (meta.fields)"
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/clients [post]
func (h *Handler) createClient(r *http.Request) (any, error) {
	var in ClientRequest
	if err := h.decode(r, &in); err != nil {
		return nil, err
	}
	c, err := h.svc.CreateClient(r.Context(), in.Name)
	if err != nil {
		return nil, err
	}
	return &response.Success{HTTPStatusCode: http.StatusCreated, Data: newClientResponse(c)}, nil
}

// listClients answers GET /v1/clients with one page of clients.
//
//	@Summary     List clients
//	@Description One page of clients. Sortable: name, created_at, updated_at; default name. Needs empire:manage.
//	@Tags        clients
//	@Produce     json
//	@Param       page query int      false "Page, 1-based"
//	@Param       size query int      false "Page size, max 100"
//	@Param       sort query []string false "field,ASC|DESC; repeatable" collectionFormat(multi)
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[project.ClientPageResponse]
//	@Failure     400 {object} response.BaseResponse[any] "Unknown key, bad page, size or sort"
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/clients [get]
func (h *Handler) listClients(r *http.Request) (any, error) {
	params, err := listquery.ParseListParams(r.URL.Query(), &h.list)
	if err != nil {
		return nil, err
	}
	page, err := h.svc.ListClients(r.Context(), params)
	if err != nil {
		return nil, err
	}
	return pageOf(page, newClientResponse), nil
}

// getClient answers GET /v1/clients/{id}.
//
//	@Summary     Get a client
//	@Description One client. Needs empire:manage.
//	@Tags        clients
//	@Produce     json
//	@Param       id path string true "Client ID"
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[project.ClientResponse]
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     404 {object} response.BaseResponse[any] "No such client"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/clients/{id} [get]
func (h *Handler) getClient(r *http.Request) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	c, err := h.svc.GetClient(r.Context(), id)
	if err != nil {
		return nil, err
	}
	return newClientResponse(c), nil
}

// updateClient answers PATCH /v1/clients/{id} with the renamed client.
//
//	@Summary     Rename a client
//	@Description If-Match carries the version read last; a stale one is 409. The same name again changes
//	@Description nothing. Audited. Needs empire:manage.
//	@Tags        clients
//	@Accept      json
//	@Produce     json
//	@Param       id       path   string                true "Client ID"
//	@Param       If-Match header string                true "Version, e.g. \"3\""
//	@Param       body     body   project.ClientRequest true "New name"
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[project.ClientResponse]
//	@Failure     400 {object} response.BaseResponse[any] "Invalid body or validation error (meta.fields)"
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     404 {object} response.BaseResponse[any] "No such client"
//	@Failure     409 {object} response.BaseResponse[any] "VERSION_CONFLICT"
//	@Failure     428 {object} response.BaseResponse[any] "No If-Match"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/clients/{id} [patch]
func (h *Handler) updateClient(r *http.Request) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	version, err := httpx.Version(r, nil)
	if err != nil {
		return nil, err
	}
	var in ClientRequest
	if err := h.decode(r, &in); err != nil {
		return nil, err
	}
	c, err := h.svc.RenameClient(r.Context(), id, version, in.Name)
	if err != nil {
		return nil, err
	}
	return newClientResponse(c), nil
}

// createProject answers POST /v1/projects with 201 and the new project.
//
//	@Summary     Create a project
//	@Description Creates a project, personal without client_id. Defaults: manual start, merges need approval,
//	@Description max_attempts 3 (1 to 100). Audited. Needs empire:manage.
//	@Tags        projects
//	@Accept      json
//	@Produce     json
//	@Param       body body project.CreateProjectRequest true "Request body"
//	@Security    BearerAuth
//	@Success     201 {object} response.BaseResponse[project.ProjectResponse]
//	@Failure     400 {object} response.BaseResponse[any] "Invalid body, validation error or unknown client (meta.fields)"
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/projects [post]
func (h *Handler) createProject(r *http.Request) (any, error) {
	var in CreateProjectRequest
	if err := h.decode(r, &in); err != nil {
		return nil, err
	}
	p := &NewProject{
		Name: in.Name, StartMode: StartMode(in.StartMode), MergeApprovalRequired: in.MergeApprovalRequired,
		MaxAttempts: in.MaxAttempts,
	}
	if in.ClientID != nil {
		id := uuid.MustParse(*in.ClientID) // validated as a UUID above
		p.ClientID = &id
	}
	out, err := h.svc.CreateProject(r.Context(), p)
	if err != nil {
		return nil, err
	}
	return &response.Success{HTTPStatusCode: http.StatusCreated, Data: newProjectResponse(out)}, nil
}

// listProjects answers GET /v1/projects with one page of projects.
//
//	@Summary     List projects
//	@Description One page of projects. Sortable: name, created_at, updated_at; default name. Needs empire:manage.
//	@Tags        projects
//	@Produce     json
//	@Param       page query int      false "Page, 1-based"
//	@Param       size query int      false "Page size, max 100"
//	@Param       sort query []string false "field,ASC|DESC; repeatable" collectionFormat(multi)
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[project.ProjectPageResponse]
//	@Failure     400 {object} response.BaseResponse[any] "Unknown key, bad page, size or sort"
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/projects [get]
func (h *Handler) listProjects(r *http.Request) (any, error) {
	params, err := listquery.ParseListParams(r.URL.Query(), &h.list)
	if err != nil {
		return nil, err
	}
	page, err := h.svc.ListProjects(r.Context(), params)
	if err != nil {
		return nil, err
	}
	return pageOf(page, newProjectResponse), nil
}

// getProject answers GET /v1/projects/{id}.
//
//	@Summary     Get a project
//	@Description One project. Needs empire:manage.
//	@Tags        projects
//	@Produce     json
//	@Param       id path string true "Project ID"
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[project.ProjectResponse]
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     404 {object} response.BaseResponse[any] "No such project"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/projects/{id} [get]
func (h *Handler) getProject(r *http.Request) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	p, err := h.svc.GetProject(r.Context(), id)
	if err != nil {
		return nil, err
	}
	return newProjectResponse(p), nil
}

// updateProject answers PATCH /v1/projects/{id} with the changed project.
//
//	@Summary     Update a project
//	@Description Changes the fields sent; the client cannot change. If-Match carries the version read last; a
//	@Description stale one is 409. Fields that already hold the value sent are not written; a body that
//	@Description changes nothing returns the project unchanged. max_attempts is 1 to 100. Audited. Needs empire:manage.
//	@Tags        projects
//	@Accept      json
//	@Produce     json
//	@Param       id       path   string                       true "Project ID"
//	@Param       If-Match header string                       true "Version, e.g. \"3\""
//	@Param       body     body   project.UpdateProjectRequest true "Fields to change"
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[project.ProjectResponse]
//	@Failure     400 {object} response.BaseResponse[any] "Invalid body or validation error (meta.fields)"
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     404 {object} response.BaseResponse[any] "No such project"
//	@Failure     409 {object} response.BaseResponse[any] "VERSION_CONFLICT"
//	@Failure     428 {object} response.BaseResponse[any] "No If-Match"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/projects/{id} [patch]
func (h *Handler) updateProject(r *http.Request) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	version, err := httpx.Version(r, nil)
	if err != nil {
		return nil, err
	}
	var in UpdateProjectRequest
	if err := h.decode(r, &in); err != nil {
		return nil, err
	}
	if in == (UpdateProjectRequest{}) {
		return nil, errorz.BadRequest().WithMessage("body must set at least one field")
	}
	patch := &Patch{Name: in.Name, MergeApprovalRequired: in.MergeApprovalRequired, MaxAttempts: in.MaxAttempts}
	if in.StartMode != nil {
		mode := StartMode(*in.StartMode)
		patch.StartMode = &mode
	}
	p, err := h.svc.UpdateProject(r.Context(), id, version, patch)
	if err != nil {
		return nil, err
	}
	return newProjectResponse(p), nil
}

// RegisterRepositories mounts /v1/repositories.
func (h *Handler) RegisterRepositories(r chi.Router) {
	r.Post("/", httpx.Handle(h.createRepository))
	r.Get("/", httpx.Handle(h.listRepositories))
}

// createRepository answers POST /v1/repositories with 201 and the new
// repository, once the project's GitHub token can read it.
//
//	@Summary     Add a repository
//	@Description Adds a GitHub repository to a project after an access check: a smart-HTTP info/refs request
//	@Description with the project's GitHub token. A failed check is 400 ACCESS_CHECK_FAILED with the reason in
//	@Description meta.fields.clone_url, and nothing is stored. Audited. Needs empire:manage.
//	@Tags        repositories
//	@Accept      json
//	@Produce     json
//	@Param       body body project.CreateRepositoryRequest true "Request body"
//	@Security    BearerAuth
//	@Success     201 {object} response.BaseResponse[project.RepositoryResponse]
//	@Failure     400 {object} response.BaseResponse[any] "Validation error, unknown project, ACCESS_CHECK_FAILED"
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/repositories [post]
func (h *Handler) createRepository(r *http.Request) (any, error) {
	var in CreateRepositoryRequest
	if err := h.decode(r, &in); err != nil {
		return nil, err
	}
	if !isGitHubCloneURL(in.CloneURL) {
		return nil, badField("clone_url", "must be https://github.com/<owner>/<repository>")
	}
	out, err := h.svc.CreateRepository(r.Context(), &NewRepo{
		ProjectID: uuid.MustParse(in.ProjectID), CloneURL: in.CloneURL, DefaultBranch: in.DefaultBranch,
		Stack: Stack(in.Stack), CheckCommand: in.CheckCommand,
	})
	if err != nil {
		return nil, err
	}
	return &response.Success{HTTPStatusCode: http.StatusCreated, Data: newRepositoryResponse(out)}, nil
}

// listRepositories answers GET /v1/repositories?project_id= with every
// repository of the project.
//
//	@Summary     List a project's repositories
//	@Description Every repository of one project, by clone URL. Needs empire:manage.
//	@Tags        repositories
//	@Produce     json
//	@Param       project_id query string true "Project ID"
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[[]project.RepositoryResponse]
//	@Failure     400 {object} response.BaseResponse[any] "Missing or malformed project_id"
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/repositories [get]
func (h *Handler) listRepositories(r *http.Request) (any, error) {
	id, err := uuid.Parse(r.URL.Query().Get("project_id"))
	if err != nil {
		return nil, badField("project_id", "must be a project ID")
	}
	rows, err := h.svc.ListRepositories(r.Context(), id)
	if err != nil {
		return nil, err
	}
	out := make([]*RepositoryResponse, len(rows))
	for i, v := range rows {
		out[i] = newRepositoryResponse(v)
	}
	return out, nil
}

// isGitHubCloneURL reports whether s is https://github.com/<owner>/<repo>,
// with or without .git. The project token is only ever sent to GitHub.
func isGitHubCloneURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" || u.Host != "github.com" || u.User != nil || u.RawQuery != "" ||
		u.Fragment != "" {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
	return len(parts) == 2 && parts[0] != "" && strings.TrimSuffix(parts[1], ".git") != "" &&
		!strings.HasPrefix(parts[1], ".")
}

// decode reads a strict JSON body into in and validates it.
func (h *Handler) decode(r *http.Request, in interface{ trim() }) error {
	if err := httpx.DecodeJSON(r, in); err != nil {
		return err
	}
	in.trim()
	return h.v.ValidateStruct(in)
}

// pathID reads the {id} path parameter. A malformed ID names no row: 404.
func pathID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return uuid.Nil, errorz.NotFound().WithMessage("not found")
	}
	return id, nil
}
