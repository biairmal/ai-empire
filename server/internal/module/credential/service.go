package credential

import (
	"context"
	"time"

	"github.com/biairmal/go-sdk/lib/crypto"
	"github.com/biairmal/go-sdk/lib/errorz"
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/biairmal/go-sdk/lib/tracer"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/platform/apierr"
	"github.com/biairmal/ai-empire/server/internal/platform/audit"
	"github.com/biairmal/ai-empire/server/internal/platform/database"
	"github.com/biairmal/ai-empire/server/internal/platform/tracing"
)

const subject = "credential"

// Service encrypts, stores and reads credentials. A value is encrypted
// before it reaches the repository and decrypted only for server-side use.
type Service struct {
	db   *sqlkit.DB
	repo *Repository
	enc  *crypto.Encryptor
	tr   tracer.Tracer
}

// NewService returns a Service over db encrypting with enc.
func NewService(db *sqlkit.DB, enc *crypto.Encryptor, tr tracer.Tracer) *Service {
	return &Service{db: db, repo: NewRepository(db), enc: enc, tr: tr}
}

// StoreGitHubToken encrypts value and stores it as the project's GitHub
// token, replacing any earlier one. replaced says which happened. A project
// that is not the caller's is a 400 on project_id.
func (s *Service) StoreGitHubToken(
	ctx context.Context, projectID uuid.UUID, value string, expiresAt *time.Time,
) (c *Credential, replaced bool, err error) {
	ctx, span := s.tr.Start(ctx, "credential.store")
	defer func() { tracing.End(span, err) }()
	ciphertext, err := s.enc.Encrypt([]byte(value))
	if err != nil {
		return nil, false, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("credential: encrypt")
	}
	v := &NewValue{
		ProjectID: projectID, Kind: KindGitHubToken, Ciphertext: ciphertext, Last4: last4(value),
		ExpiresAt: expiresAt,
	}
	err = database.WithTx(ctx, s.db, func(ctx context.Context) error {
		ok, err := s.repo.ProjectExists(ctx, projectID)
		if err != nil {
			return err
		}
		if !ok {
			return errorz.BadRequest().WithMessage("project_id: no such project").
				WithMeta(apierr.MetaFields, map[string]string{"project_id": "no such project"})
		}
		if c, replaced, err = s.repo.StoreGitHubToken(ctx, v); err != nil {
			return err
		}
		action := "created"
		if replaced {
			action = "replaced"
		}
		return audit.Owner(ctx, s.db, subject, c.ID, action,
			auditData{ProjectID: projectID, Kind: c.Kind, Last4: c.Last4, ExpiresAt: c.ExpiresAt})
	})
	if err != nil {
		return nil, false, err
	}
	return c, replaced, nil
}

// List returns every credential of the tenant, without values.
func (s *Service) List(ctx context.Context) ([]*Credential, error) { return s.repo.List(ctx) }

// GitHubToken returns the project's decrypted GitHub token, or
// errorz.NotFound when it has none. For server-side use only: never return
// it from an owner route.
func (s *Service) GitHubToken(ctx context.Context, projectID uuid.UUID) (string, error) {
	ciphertext, err := s.repo.Ciphertext(ctx, projectID, KindGitHubToken)
	if err != nil {
		return "", err
	}
	plain, err := s.enc.Decrypt(ciphertext)
	if err != nil {
		return "", errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("credential: decrypt")
	}
	return string(plain), nil
}

// last4 is the last four characters of value, whole runes, for showing it.
func last4(value string) string {
	r := []rune(value)
	return string(r[max(0, len(r)-4):])
}
