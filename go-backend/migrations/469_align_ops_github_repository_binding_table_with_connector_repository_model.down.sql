DROP INDEX IF EXISTS idx_ops_github_repository_binding_connector_repository;

ALTER TABLE ops_github_repository_bindings
    ADD COLUMN IF NOT EXISTS project_id BIGINT;

ALTER TABLE ops_github_repository_bindings
    ADD CONSTRAINT fk_ops_github_repository_binding_project
        FOREIGN KEY (project_id) REFERENCES ops_project_bindings (id) ON DELETE CASCADE;

CREATE UNIQUE INDEX IF NOT EXISTS idx_ops_github_repository_binding_project
    ON ops_github_repository_bindings (project_id);

CREATE INDEX IF NOT EXISTS idx_ops_github_repository_binding_connector
    ON ops_github_repository_bindings (connector_id);
