// Package audit writes the append-only audit log. Call Owner inside the
// transaction of the change it records, so both commit or neither does.
package audit

import (
	"context"
	"encoding/json"

	"github.com/biairmal/go-sdk/lib/auth"
	"github.com/biairmal/go-sdk/lib/errorz"
	"github.com/biairmal/go-sdk/lib/sqlkit"
	"github.com/google/uuid"

	"github.com/biairmal/ai-empire/server/internal/platform/database"
	"github.com/biairmal/ai-empire/server/internal/platform/scope"
)

// Owner records that the signed-in owner did action to the subject
// (subjectType, subjectID). data is stored as JSON; nil stores {}.
func Owner(ctx context.Context, db *sqlkit.DB, subjectType string, subjectID uuid.UUID, action string, data any) error {
	tenant, err := scope.Tenant(ctx)
	if err != nil {
		return err
	}
	actor := auth.SubjectFromContext(ctx)
	if actor == "" {
		return errorz.Wrap(scope.ErrNoOwner).WithCode(errorz.CodeUnauthorized).WithMessage(scope.ErrNoOwner.Error())
	}
	raw := []byte("{}")
	if data != nil {
		if raw, err = json.Marshal(data); err != nil {
			return errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("audit: encode data")
		}
	}
	_, err = database.Leader(ctx, db).ExecContext(ctx,
		`INSERT INTO audit_event (tenant_id, actor_kind, actor_id, subject_type, subject_id, action, data)
		 VALUES ($1, 'owner', $2, $3, $4, $5, $6)`,
		tenant, actor, subjectType, subjectID, action, raw)
	if err != nil {
		return errorz.Wrap(err).WithCode(errorz.CodeInternal).WithMessage("audit: insert")
	}
	return nil
}
