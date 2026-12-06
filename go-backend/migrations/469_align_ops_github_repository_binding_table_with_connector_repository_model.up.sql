ALTER TABLE ops_github_repository_bindings
    DROP CONSTRAINT IF EXISTS fk_ops_github_repository_binding_project;

DROP INDEX IF EXISTS idx_ops_github_repository_binding_project;

ALTER TABLE ops_github_repository_bindings
    DROP COLUMN IF EXISTS project_id;

CREATE UNIQUE INDEX IF NOT EXISTS idx_ops_github_repository_binding_connector_repository
    ON ops_github_repository_bindings (connector_id, repository_full_name);
