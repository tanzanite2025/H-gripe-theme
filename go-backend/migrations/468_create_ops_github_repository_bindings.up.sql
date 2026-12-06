CREATE TABLE IF NOT EXISTS ops_github_repository_bindings (
    id BIGSERIAL PRIMARY KEY,
    connector_id BIGINT NOT NULL,
    repository_full_name VARCHAR(255) NOT NULL,
    branch VARCHAR(255) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_ops_github_repository_binding_connector
        FOREIGN KEY (connector_id) REFERENCES ops_connectors (id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_ops_github_repository_binding_connector_repository
    ON ops_github_repository_bindings (connector_id, repository_full_name);
