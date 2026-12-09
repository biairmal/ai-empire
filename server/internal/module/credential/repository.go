package credential

import (
	"context"
	"database/sql"
	"errors"

	"github.com/biairmal/go-sdk/lib/errorz"
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/platform/database"
	"github.com/biairmal/ai-empire/server/internal/platform/scope"
)

// Repository stores credentials. Every call is limited to the caller's
// tenant and joins the context transaction when there is one.
type Repository struct {
	db *sqlkit.DB
}

// NewRepository returns the SQL Repository over db.
func NewRepository(db *sqlkit.DB) *Repository { return &Repository{db: db} }

const columns = `id, tenant_id, project_id, client_id, kind, last4, expires_at, version, created_at, updated_at`

type scanner interface{ Scan(dest ...any) error }

// ProjectClient reports whether the project is in the caller's tenant and, if
// so, its client (nil for a personal project).
func (r *Repository) ProjectClient(ctx context.Context, id uuid.UUID) (client *uuid.UUID, found bool, err error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, false, err
	}
	err = database.Leader(ctx, r.db).QueryRowContext(ctx,
		`SELECT client_id FROM project WHERE id = $1 AND tenant_id = $2`, id, tenant).Scan(&client)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, false, nil
	case err != nil:
		return nil, false, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("credential: project lookup")
	}
	return client, true, nil
}

// ClientExists reports whether the client is in the caller's tenant.
func (r *Repository) ClientExists(ctx context.Context, id uuid.UUID) (bool, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return false, err
	}
	var ok bool
	err = database.Leader(ctx, r.db).QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM client WHERE id = $1 AND tenant_id = $2)`, id, tenant).Scan(&ok)
	if err != nil {
		return false, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("credential: client lookup")
	}
	return ok, nil
}

// Store inserts a credential. A GitHub token replaces the one its project or
// client has (bumping its version); other kinds always insert. replaced says
// which happened.
func (r *Repository) Store(ctx context.Context, v *NewValue) (c *Credential, replaced bool, err error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, false, err
	}
	creator, err := scope.Owner(ctx)
	if err != nil {
		return nil, false, err
	}
	conflict := ""
	if v.Kind == KindGitHubToken {
		target := "project_id"
		if v.ClientID != nil {
			target = "client_id"
		}
		conflict = `ON CONFLICT (` + target + `) WHERE kind = 'github_token' DO UPDATE SET
		   value = EXCLUDED.value, last4 = EXCLUDED.last4, expires_at = EXCLUDED.expires_at,
		   version = credential.version + 1, updated_at = now()
		 WHERE credential.tenant_id = EXCLUDED.tenant_id`
	}
	var inserted bool
	c = &Credential{}
	// conflict is built from constants above, never input.
	// nosemgrep: go.lang.security.audit.database.string-formatted-query.string-formatted-query
	err = database.Leader(ctx, r.db).QueryRowContext(ctx,
		`INSERT INTO credential (tenant_id, created_by, project_id, client_id, kind, value, last4, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) `+conflict+`
		 RETURNING `+columns+`, (xmax = 0)`,
		tenant, creator, v.ProjectID, v.ClientID, v.Kind, v.Ciphertext, v.Last4, v.ExpiresAt,
	).Scan(&c.ID, &c.TenantID, &c.ProjectID, &c.ClientID, &c.Kind, &c.Last4, &c.ExpiresAt, &c.Version,
		&c.CreatedAt, &c.UpdatedAt, &inserted)
	if err != nil {
		return nil, false, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("credential: store")
	}
	return c, !inserted, nil
}

// Get returns one credential of the caller's tenant, or errorz.NotFound.
func (r *Repository) Get(ctx context.Context, id uuid.UUID) (*Credential, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, err
	}
	c, err := scan(database.Leader(ctx, r.db).QueryRowContext(ctx,
		`SELECT `+columns+` FROM credential WHERE id = $1 AND tenant_id = $2`, id, tenant))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errorz.NotFound().WithMessage("credential: not found")
	}
	return c, err
}

// List returns every credential of the tenant, by project then kind.
func (r *Repository) List(ctx context.Context) ([]*Credential, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, err
	}
	rs, err := database.Leader(ctx, r.db).QueryContext(ctx,
		`SELECT `+columns+` FROM credential WHERE tenant_id = $1 ORDER BY project_id, client_id, kind, created_at`,
		tenant)
	if err != nil {
		return nil, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("credential: list")
	}
	defer func() { _ = rs.Close() }()
	out := []*Credential{}
	for rs.Next() {
		c, err := scan(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if err := rs.Err(); err != nil {
		return nil, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("credential: list rows")
	}
	return out, nil
}

// Ciphertext returns the encrypted value of the credential of kind the
// project uses: its own, else its client's. Or errorz.NotFound.
func (r *Repository) Ciphertext(ctx context.Context, projectID uuid.UUID, kind Kind) (string, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return "", err
	}
	var v string
	err = database.Leader(ctx, r.db).QueryRowContext(ctx,
		`SELECT value FROM credential
		 WHERE kind = $2 AND tenant_id = $3
		   AND (project_id = $1 OR client_id = (SELECT client_id FROM project WHERE id = $1 AND tenant_id = $3))
		 ORDER BY project_id NULLS LAST LIMIT 1`,
		projectID, kind, tenant).Scan(&v)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return "", errorz.NotFound().WithMessage("credential: not found")
	case err != nil:
		return "", errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("credential: read value")
	}
	return v, nil
}

func scan(row scanner) (*Credential, error) {
	var c Credential
	err := row.Scan(&c.ID, &c.TenantID, &c.ProjectID, &c.ClientID, &c.Kind, &c.Last4, &c.ExpiresAt, &c.Version,
		&c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err != nil {
		return nil, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("credential: scan")
	}
	return &c, nil
}
