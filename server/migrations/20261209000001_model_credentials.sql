-- +goose Up
-- Model credentials (ADR 0003) and credential scopes. A credential belongs to
-- one project, or one client, or (project and client both null) the tenant.
ALTER TABLE credential ALTER COLUMN project_id DROP NOT NULL;
ALTER TABLE credential ADD COLUMN client_id uuid;
ALTER TABLE credential ADD CONSTRAINT credential_client_fk
    FOREIGN KEY (tenant_id, client_id) REFERENCES client (tenant_id, id);
ALTER TABLE credential ADD CONSTRAINT credential_tenant_id UNIQUE (tenant_id, id);

ALTER TABLE credential DROP CONSTRAINT credential_kind_check;
ALTER TABLE credential ADD CONSTRAINT credential_kind_check
    CHECK (kind IN ('github_token', 'model_subscription', 'model_api_key'));
ALTER TABLE credential ADD CONSTRAINT credential_one_scope
    CHECK (project_id IS NULL OR client_id IS NULL);
-- A subscription is never a client's; every other kind has a project or a client.
ALTER TABLE credential ADD CONSTRAINT credential_kind_scope CHECK (
    CASE WHEN kind = 'model_subscription' THEN client_id IS NULL
         ELSE project_id IS NOT NULL OR client_id IS NOT NULL END);
CREATE UNIQUE INDEX credential_client_github_token ON credential (client_id) WHERE kind = 'github_token';

-- The credential a project's workers use for the model.
ALTER TABLE project ADD COLUMN model_credential_id uuid;
ALTER TABLE project ADD CONSTRAINT project_model_credential_fk
    FOREIGN KEY (tenant_id, model_credential_id) REFERENCES credential (tenant_id, id);

-- +goose Down
-- Rolling back deletes every credential the old schema cannot hold: model
-- credentials and client or tenant scoped ones, client GitHub tokens included.
ALTER TABLE project DROP CONSTRAINT project_model_credential_fk;
ALTER TABLE project DROP COLUMN model_credential_id;
DROP INDEX credential_client_github_token;
DELETE FROM credential WHERE kind <> 'github_token' OR project_id IS NULL;
ALTER TABLE credential DROP CONSTRAINT credential_kind_scope;
ALTER TABLE credential DROP CONSTRAINT credential_one_scope;
ALTER TABLE credential DROP CONSTRAINT credential_kind_check;
ALTER TABLE credential ADD CONSTRAINT credential_kind_check CHECK (kind IN ('github_token'));
ALTER TABLE credential DROP CONSTRAINT credential_tenant_id;
ALTER TABLE credential DROP CONSTRAINT credential_client_fk;
ALTER TABLE credential DROP COLUMN client_id;
ALTER TABLE credential ALTER COLUMN project_id SET NOT NULL;
