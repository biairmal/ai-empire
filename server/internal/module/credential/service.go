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

// Store encrypts in.Value and stores it. A GitHub token replaces the one its
// project or client had; replaced says which happened. The scope must suit
// the kind (a 400 on the field otherwise): a subscription belongs to a project
// with no client or to the tenant, never to a client (ADR 0003); an API key or
// GitHub token to a project or a client.
func (s *Service) Store(ctx context.Context, in *StoreInput) (c *Credential, replaced bool, err error) {
	ctx, span := s.tr.Start(ctx, "credential.store")
	defer func() { tracing.End(span, err) }()
	if err := in.checkShape(); err != nil {
		return nil, false, err
	}
	ciphertext, err := s.enc.Encrypt([]byte(in.Value))
	if err != nil {
		return nil, false, errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("credential: encrypt")
	}
	v := &NewValue{
		ProjectID: in.ProjectID, ClientID: in.ClientID, Kind: in.Kind, Ciphertext: ciphertext,
		Last4: last4(in.Value), ExpiresAt: in.ExpiresAt,
	}
	err = database.WithTx(ctx, s.db, func(ctx context.Context) error {
		if err := s.checkScope(ctx, in); err != nil {
			return err
		}
		if c, replaced, err = s.repo.Store(ctx, v); err != nil {
			return err
		}
		action := "created"
		if replaced {
			action = "replaced"
		}
		return audit.Owner(ctx, s.db, subject, c.ID, action,
			auditData{ProjectID: c.ProjectID, ClientID: c.ClientID, Kind: c.Kind, Last4: c.Last4, ExpiresAt: c.ExpiresAt})
	})
	if err != nil {
		return nil, false, err
	}
	return c, replaced, nil
}

// StoreInput is a credential to store, with its plain value.
type StoreInput struct {
	ProjectID *uuid.UUID
	ClientID  *uuid.UUID
	Kind      Kind
	Value     string
	ExpiresAt *time.Time
}

// checkShape refuses a scope the kind never has, before anything is read.
func (in *StoreInput) checkShape() error {
	switch {
	case in.ProjectID != nil && in.ClientID != nil:
		return badField("client_id", "set project_id or client_id, not both")
	case in.Kind == KindModelSubscription && in.ClientID != nil:
		return badField("client_id", "a subscription credential cannot belong to a client: use an API key")
	case in.Kind != KindModelSubscription && in.ProjectID == nil && in.ClientID == nil:
		return badField("project_id", "set project_id or client_id: only a subscription can belong to the tenant")
	}
	return nil
}

// checkScope refuses a project or client that is not the caller's, and a
// subscription on a project that has a client.
func (s *Service) checkScope(ctx context.Context, in *StoreInput) error {
	if in.ProjectID != nil {
		client, ok, err := s.repo.ProjectClient(ctx, *in.ProjectID)
		if err != nil {
			return err
		}
		if !ok {
			return badField("project_id", "no such project")
		}
		if in.Kind == KindModelSubscription && client != nil {
			return badField("project_id",
				"a subscription credential cannot be used by a project with a client: use an API key")
		}
	}
	if in.ClientID != nil {
		ok, err := s.repo.ClientExists(ctx, *in.ClientID)
		if err != nil {
			return err
		}
		if !ok {
			return badField("client_id", "no such client")
		}
	}
	return nil
}

// badField is a 400 naming one field in meta.fields.
func badField(field, msg string) error {
	return errorz.BadRequest().WithMessage(field+": "+msg).WithMeta(apierr.MetaFields, map[string]string{field: msg})
}

// CredentialScope says what kind a credential is and whose: at most one of
// projectID and clientID is set, neither meaning the tenant's. It returns
// errorz.NotFound when the caller's tenant has no such credential. The
// project module reads it through its ModelCredentials port.
func (s *Service) CredentialScope(
	ctx context.Context, id uuid.UUID,
) (kind string, projectID, clientID *uuid.UUID, expiresAt *time.Time, err error) {
	c, err := s.repo.Get(ctx, id)
	if err != nil {
		return "", nil, nil, nil, err
	}
	return string(c.Kind), c.ProjectID, c.ClientID, c.ExpiresAt, nil
}

// List returns every credential of the tenant, without values.
func (s *Service) List(ctx context.Context) ([]*Credential, error) { return s.repo.List(ctx) }

// GitHubToken returns the decrypted GitHub token the project uses: its own,
// else its client's. errorz.NotFound when it has none. For server-side use only: never return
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
