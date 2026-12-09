package project

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/biairmal/go-sdk/lib/common/dto"
	"github.com/biairmal/go-sdk/lib/errorz"
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/biairmal/go-sdk/lib/tracer"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/platform/apierr"
	"github.com/biairmal/ai-empire/server/internal/platform/audit"
	"github.com/biairmal/ai-empire/server/internal/platform/database"
	"github.com/biairmal/ai-empire/server/internal/platform/listquery"
	"github.com/biairmal/ai-empire/server/internal/platform/tracing"
)

// Audit subjects and actions.
const (
	subjectClient  = "client"
	subjectProject = "project"
	subjectRepo    = "repository"
	actionCreated  = "created"
	actionUpdated  = "updated"
)

// Service holds the client and project rules. Every change and its audit
// event commit in one transaction.
type Service struct {
	db     *sqlkit.DB
	repo   *Repository
	tr     tracer.Tracer
	tokens Tokens
	access AccessChecker
	creds  ModelCredentials
}

// NewService returns a Service over db, starting spans with tr. It checks a
// new repository with access, using the project token from tokens.
func NewService(db *sqlkit.DB, tr tracer.Tracer, tokens Tokens, access AccessChecker,
	creds ModelCredentials,
) *Service {
	return &Service{db: db, repo: NewRepository(db), tr: tr, tokens: tokens, access: access, creds: creds}
}

// CreateClient stores a client.
func (s *Service) CreateClient(ctx context.Context, name string) (*Client, error) {
	return audited(ctx, s, subjectClient, actionCreated, map[string]string{"name": name}, clientID,
		func(ctx context.Context) (*Client, error) { return s.repo.CreateClient(ctx, name) })
}

// GetClient returns one client.
func (s *Service) GetClient(ctx context.Context, id uuid.UUID) (*Client, error) {
	return s.repo.GetClient(ctx, id)
}

// ListClients returns one page of clients, by name unless params sort.
func (s *Service) ListClients(ctx context.Context, params *listquery.ListParams) (*dto.PageResponse[Client], error) {
	opts := listquery.ToListOptions(params)
	rows, total, err := s.repo.ListClients(ctx, opts)
	if err != nil {
		return nil, err
	}
	return dto.NewPageResponse(rows, total, params.Page, opts.Pagination.Limit), nil
}

// RenameClient renames a client whose version is still version. The same
// name again changes nothing: no new version, no audit event.
func (s *Service) RenameClient(ctx context.Context, id uuid.UUID, version int, name string) (*Client, error) {
	cur, err := s.repo.GetClient(ctx, id)
	if err != nil {
		return nil, err
	}
	if cur.Version != version {
		return nil, apierr.New(apierr.ReasonVersionConflict)
	}
	if cur.Name == name {
		return cur, nil
	}
	return audited(ctx, s, subjectClient, actionUpdated, map[string]string{"name": name}, clientID,
		func(ctx context.Context) (*Client, error) { return s.repo.RenameClient(ctx, id, version, name) })
}

// CreateProject stores a project. A client that is not the caller's is a 400
// on client_id.
func (s *Service) CreateProject(ctx context.Context, p *NewProject) (*Project, error) {
	v := p.withDefaults()
	return audited(ctx, s, subjectProject, actionCreated, v, projectID,
		func(ctx context.Context) (*Project, error) {
			if p.ClientID != nil {
				_, err := s.repo.GetClient(ctx, *p.ClientID)
				if errors.Is(err, errorz.ErrNotFound) {
					return nil, badField("client_id", "no such client")
				}
				if err != nil {
					return nil, err
				}
			}
			return s.repo.CreateProject(ctx, v)
		})
}

// GetProject returns one project.
func (s *Service) GetProject(ctx context.Context, id uuid.UUID) (*Project, error) {
	return s.repo.GetProject(ctx, id)
}

// ListProjects returns one page of projects, by name unless params sort.
func (s *Service) ListProjects(ctx context.Context, params *listquery.ListParams) (*dto.PageResponse[Project], error) {
	opts := listquery.ToListOptions(params)
	rows, total, err := s.repo.ListProjects(ctx, opts)
	if err != nil {
		return nil, err
	}
	return dto.NewPageResponse(rows, total, params.Page, opts.Pagination.Limit), nil
}

// UpdateProject applies p to a project whose version is still version. Only
// fields that differ are written and audited; a patch that changes nothing
// returns the project as it is, with no new version and no audit event.
func (s *Service) UpdateProject(ctx context.Context, id uuid.UUID, version int, p *Patch) (*Project, error) {
	cur, err := s.repo.GetProject(ctx, id)
	if err != nil {
		return nil, err
	}
	if cur.Version != version {
		return nil, apierr.New(apierr.ReasonVersionConflict)
	}
	change := p.without(cur)
	if change.empty() {
		return cur, nil
	}
	if change.ModelCredentialID != nil {
		if err := s.checkModelCredential(ctx, cur, *change.ModelCredentialID); err != nil {
			return nil, err
		}
	}
	return audited(ctx, s, subjectProject, actionUpdated, change, projectID,
		func(ctx context.Context) (*Project, error) { return s.repo.UpdateProject(ctx, id, version, change) })
}

// checkModelCredential is nil when p may use credential id as its default
// (ADR 0003): its own, its client's, or with no client a tenant subscription.
// A subscription is never usable by a project with a client, and another
// client's or project's credential never is. Otherwise a 400 on
// model_credential_id.
func (s *Service) checkModelCredential(ctx context.Context, p *Project, id uuid.UUID) error {
	const field = "model_credential_id"
	kind, projectID, clientID, expiresAt, err := s.creds.CredentialScope(ctx, id)
	if errors.Is(err, errorz.ErrNotFound) {
		return badField(field, "no such credential")
	}
	if err != nil {
		return err
	}
	if expiresAt != nil && !expiresAt.After(time.Now()) {
		return badField(field, "this credential has expired")
	}
	return checkModelScope(p, kind, projectID, clientID)
}

// checkModelScope is nil when a model credential of kind, owned by projectID or
// clientID (neither: the tenant), is one p may use.
func checkModelScope(p *Project, kind string, projectID, clientID *uuid.UUID) error {
	const field = "model_credential_id"
	if kind != kindModelSubscription && kind != kindModelAPIKey {
		return badField(field, "must be a model credential")
	}
	if kind == kindModelSubscription && p.ClientID != nil {
		return badField(field, "a subscription credential cannot be used by a project with a client: use an API key")
	}
	own := projectID != nil && *projectID == p.ID
	clients := clientID != nil && p.ClientID != nil && *clientID == *p.ClientID
	tenants := projectID == nil && clientID == nil && kind == kindModelSubscription
	if !own && !clients && !tenants {
		return badField(field, "this credential belongs to another project or client")
	}
	return nil
}

// audited runs change in a transaction and records, in the same transaction,
// that the owner did action to the row change returns (named by id), with
// data. A failed change or audit write rolls both back.
func audited[T any](
	ctx context.Context, s *Service, subject, action string, data any, id func(*T) uuid.UUID,
	change func(ctx context.Context) (*T, error),
) (_ *T, err error) {
	ctx, span := s.tr.Start(ctx, "project."+subject+"."+action)
	defer func() { tracing.End(span, err) }()

	var out *T
	err = database.WithTx(ctx, s.db, func(ctx context.Context) error {
		var err error
		if out, err = change(ctx); err != nil {
			return err
		}
		return audit.Owner(ctx, s.db, subject, id(out), action, data)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// CreateRepository adds a repository to a project once the project's GitHub
// token can read it. A project that is not the caller's is a 400 on
// project_id; a URL already added, or a failed access check, is a 400 on
// clone_url.
func (s *Service) CreateRepository(ctx context.Context, v *NewRepo) (*Repo, error) {
	if _, err := s.repo.GetProject(ctx, v.ProjectID); err != nil {
		if errors.Is(err, errorz.ErrNotFound) {
			return nil, badField("project_id", "no such project")
		}
		return nil, err
	}
	if !isGitHubCloneURL(v.CloneURL) {
		return nil, badField("clone_url", "must be https://github.com/<owner>/<repository>")
	}
	dup, err := s.repo.RepositoryExists(ctx, v.ProjectID, v.CloneURL)
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, badField("clone_url", "this project already has this repository")
	}
	if err := s.checkAccess(ctx, v.ProjectID, v.CloneURL); err != nil {
		return nil, err
	}
	return audited(ctx, s, subjectRepo, actionCreated, v, repoID,
		func(ctx context.Context) (*Repo, error) { return s.repo.CreateRepository(ctx, v) })
}

// ListRepositories returns every repository of a project in the caller's
// tenant; another tenant's project has none.
func (s *Service) ListRepositories(ctx context.Context, projectID uuid.UUID) ([]*Repo, error) {
	return s.repo.ListRepositories(ctx, projectID)
}

// checkAccess is nil when the project's GitHub token can read cloneURL, else
// ACCESS_CHECK_FAILED with the reason on clone_url.
func (s *Service) checkAccess(ctx context.Context, projectID uuid.UUID, cloneURL string) (err error) {
	ctx, span := s.tr.Start(ctx, "project.repository.check_access")
	defer func() { tracing.End(span, err) }()
	token, err := s.tokens.GitHubToken(ctx, projectID)
	if errors.Is(err, errorz.ErrNotFound) {
		return accessFailed("this project has no GitHub token yet: store one first")
	}
	if err != nil {
		return err
	}
	if err := s.access.CheckAccess(ctx, cloneURL, token); err != nil {
		return accessFailed(err.Error())
	}
	return nil
}

func accessFailed(why string) error {
	return apierr.WithFields(apierr.ReasonAccessCheckFailed, map[string]string{"clone_url": why})
}

func repoID(r *Repo) uuid.UUID       { return r.ID }
func clientID(c *Client) uuid.UUID   { return c.ID }
func projectID(p *Project) uuid.UUID { return p.ID }

// badField is a 400 naming one field in meta.fields.
func badField(field, msg string) error {
	return errorz.BadRequest().WithMessage(field+": "+msg).WithMeta(apierr.MetaFields, map[string]string{field: msg})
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
