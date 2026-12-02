-- +goose Up
-- Rows that name a project must be in its tenant.
ALTER TABLE project ADD CONSTRAINT project_tenant_id UNIQUE (tenant_id, id);

-- A repository of a project. The service adds it only after an access check
-- with the project's GitHub token passes. check_command NULL means the
-- stack's own check command.
CREATE TABLE repository (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      uuid NOT NULL,
    project_id     uuid NOT NULL,
    clone_url      text NOT NULL,
    default_branch text NOT NULL,
    stack          text NOT NULL CHECK (stack IN ('go-service', 'nextjs-web')),
    check_command  text,
    version        int NOT NULL DEFAULT 1,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    created_by     uuid NOT NULL,
    FOREIGN KEY (tenant_id, project_id) REFERENCES project (tenant_id, id),
    UNIQUE (project_id, clone_url)
);

-- A secret the owner stores. value is AES-256-GCM ciphertext under a key from
-- the server environment; only last4 and expires_at are ever shown. A project
-- has at most one GitHub token.
CREATE TABLE credential (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  uuid NOT NULL,
    project_id uuid NOT NULL,
    kind       text NOT NULL CHECK (kind IN ('github_token')),
    value      text NOT NULL,
    last4      text NOT NULL,
    expires_at timestamptz,
    version    int NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by uuid NOT NULL,
    FOREIGN KEY (tenant_id, project_id) REFERENCES project (tenant_id, id)
);
CREATE UNIQUE INDEX credential_project_github_token ON credential (project_id) WHERE kind = 'github_token';
CREATE INDEX credential_tenant ON credential (tenant_id);

-- +goose Down
DROP TABLE credential;
DROP TABLE repository;
ALTER TABLE project DROP CONSTRAINT project_tenant_id;
