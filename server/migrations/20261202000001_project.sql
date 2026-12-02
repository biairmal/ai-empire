-- +goose Up
-- Who changed what, written in the same transaction as the change. Rows are
-- never updated or deleted: the trigger below refuses both.
CREATE TABLE audit_event (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id    uuid NOT NULL,
    actor_kind   text NOT NULL CHECK (actor_kind IN ('owner', 'machine', 'server')),
    actor_id     text NOT NULL,
    subject_type text NOT NULL,
    subject_id   uuid NOT NULL,
    action       text NOT NULL,
    data         jsonb NOT NULL DEFAULT '{}',
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_event_subject ON audit_event (tenant_id, subject_id, id);

-- +goose StatementBegin
CREATE FUNCTION audit_event_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'audit_event is append-only';
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER audit_event_append_only BEFORE UPDATE OR DELETE ON audit_event
    FOR EACH ROW EXECUTE FUNCTION audit_event_append_only();

CREATE TABLE client (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  uuid NOT NULL,
    name       text NOT NULL,
    version    int NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by uuid NOT NULL,
    UNIQUE (tenant_id, id)
);
CREATE INDEX client_tenant_name ON client (tenant_id, name);

-- A project with no client is personal. Its client is fixed at creation and
-- must be in the same tenant. The service applies a new project's defaults.
CREATE TABLE project (
    id                      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id               uuid NOT NULL,
    client_id               uuid,
    name                    text NOT NULL,
    start_mode              text NOT NULL CHECK (start_mode IN ('automatic', 'manual')),
    merge_approval_required boolean NOT NULL,
    max_attempts            int NOT NULL CHECK (max_attempts BETWEEN 1 AND 100),
    version                 int NOT NULL DEFAULT 1,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),
    created_by              uuid NOT NULL,
    FOREIGN KEY (tenant_id, client_id) REFERENCES client (tenant_id, id)
);
CREATE INDEX project_tenant_name ON project (tenant_id, name);
CREATE INDEX project_tenant_client ON project (tenant_id, client_id) WHERE client_id IS NOT NULL;

-- +goose Down
DROP TABLE project;
DROP TABLE client;
DROP TABLE audit_event;
DROP FUNCTION audit_event_append_only();
