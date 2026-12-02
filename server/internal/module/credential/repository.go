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

const columns = `id, tenant_id, project_id, kind, last4, expires_at, version, created_at, updated_at`

type scanner interface{ Scan(dest ...any) error }

// ProjectExists reports whether the project is in the caller's tenant.
func (r *Repository) ProjectExists(ctx context.Context, id uuid.UUID) (bool, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return false, err
	}
	var ok bool
	err = database.Leader(ctx, r.db).QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM project WHERE id = $1 AND tenant_id = $2)`, id, tenant).Scan(&ok)
	if err != nil {
		return false, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("credential: project lookup")
	}
	return ok, nil
}

// StoreGitHubToken inserts the project's GitHub token, or replaces the one it
// has (bumping its version). replaced says which happened.
func (r *Repository) StoreGitHubToken(ctx context.Context, v *NewValue) (c *Credential, replaced bool, err error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, false, err
	}
	creator, err := scope.Owner(ctx)
	if err != nil {
		return nil, false, err
	}
	var inserted bool
	c = &Credential{}
	err = database.Leader(ctx, r.db).QueryRowContext(ctx,
		`INSERT INTO credential (tenant_id, created_by, project_id, kind, value, last4, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (project_id) WHERE kind = 'github_token' DO UPDATE SET
		   value = EXCLUDED.value, last4 = EXCLUDED.last4, expires_at = EXCLUDED.expires_at,
		   version = credential.version + 1, updated_at = now()
		 WHERE credential.tenant_id = EXCLUDED.tenant_id
		 RETURNING `+columns+`, (xmax = 0)`,
		tenant, creator, v.ProjectID, v.Kind, v.Ciphertext, v.Last4, v.ExpiresAt,
	).Scan(&c.ID, &c.TenantID, &c.ProjectID, &c.Kind, &c.Last4, &c.ExpiresAt, &c.Version, &c.CreatedAt,
		&c.UpdatedAt, &inserted)
	if err != nil {
		return nil, false, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("credential: store")
	}
	return c, !inserted, nil
}

// List returns every credential of the tenant, by project then kind.
func (r *Repository) List(ctx context.Context) ([]*Credential, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return nil, err
	}
	rs, err := database.Leader(ctx, r.db).QueryContext(ctx,
		`SELECT `+columns+` FROM credential WHERE tenant_id = $1 ORDER BY project_id, kind`, tenant)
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

// Ciphertext returns the encrypted value of the project's credential of
// kind, or errorz.NotFound.
func (r *Repository) Ciphertext(ctx context.Context, projectID uuid.UUID, kind Kind) (string, error) {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return "", err
	}
	var v string
	err = database.Leader(ctx, r.db).QueryRowContext(ctx,
		`SELECT value FROM credential WHERE project_id = $1 AND kind = $2 AND tenant_id = $3`,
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
	err := row.Scan(&c.ID, &c.TenantID, &c.ProjectID, &c.Kind, &c.Last4, &c.ExpiresAt, &c.Version, &c.CreatedAt,
		&c.UpdatedAt)
	if err != nil {
		return nil, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("credential: scan")
	}
	return &c, nil
}
