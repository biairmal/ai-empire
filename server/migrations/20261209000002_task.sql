-- +goose Up
-- A task names a repository that belongs to its project: the database enforces
-- it, so no code path can file a task against another project's repository.
ALTER TABLE repository ADD CONSTRAINT repository_tenant_project_id UNIQUE (tenant_id, project_id, id);

-- One unit of work. status follows the state machine in internal/module/task;
-- the service is the only writer of it. held_by 'owner' means no agent may
-- claim it for a developer run.
CREATE TABLE task (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      uuid NOT NULL,
    project_id     uuid NOT NULL,
    repository_id  uuid NOT NULL,
    title          text NOT NULL,
    brief          text NOT NULL,
    status         text NOT NULL CHECK (status IN (
        'backlog', 'queued', 'running', 'checking', 'reviewing', 'pr_open', 'awaiting_merge',
        'blocked', 'failed', 'done', 'cancelled')),
    priority       text NOT NULL CHECK (priority IN ('low', 'normal', 'high')),
    attempts       int NOT NULL DEFAULT 0,
    held_by        text NOT NULL DEFAULT 'agent' CHECK (held_by IN ('agent', 'owner')),
    run_mode       text NOT NULL DEFAULT 'full' CHECK (run_mode IN ('full', 'check_only')),
    branch         text,
    blocked_reason text,
    owner_note     text,
    version        int NOT NULL DEFAULT 1,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    created_by     uuid NOT NULL,
    FOREIGN KEY (tenant_id, project_id, repository_id) REFERENCES repository (tenant_id, project_id, id)
);
CREATE INDEX task_tenant_status ON task (tenant_id, status);
CREATE INDEX task_tenant_project ON task (tenant_id, project_id);

-- +goose Down
DROP TABLE task;
ALTER TABLE repository DROP CONSTRAINT repository_tenant_project_id;
