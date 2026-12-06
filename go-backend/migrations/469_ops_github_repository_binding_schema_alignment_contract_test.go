package migrations_test

import (
	"strings"
	"testing"
)

func TestGitHubRepositoryBindingMigrationsMatchConnectorRepositoryModel(t *testing.T) {
	initialMigration := readMigrationFile(t, "468_create_ops_github_repository_bindings.up.sql")
	for _, fragment := range []string{
		"connector_id BIGINT NOT NULL",
		"repository_full_name VARCHAR(255) NOT NULL",
		"branch VARCHAR(255) NOT NULL DEFAULT ''",
		"idx_ops_github_repository_binding_connector_repository",
		"(connector_id, repository_full_name)",
	} {
		if !strings.Contains(initialMigration, fragment) {
			t.Fatalf("initial migration is missing binding model fragment %q", fragment)
		}
	}
	if strings.Contains(initialMigration, "project_id") {
		t.Fatal("initial migration must not require a project reference for a connector and repository binding")
	}

	compatibilityMigration := readMigrationFile(t, "469_align_ops_github_repository_binding_table_with_connector_repository_model.up.sql")
	for _, fragment := range []string{
		"DROP CONSTRAINT IF EXISTS fk_ops_github_repository_binding_project",
		"DROP COLUMN IF EXISTS project_id",
		"idx_ops_github_repository_binding_connector_repository",
		"(connector_id, repository_full_name)",
	} {
		if !strings.Contains(compatibilityMigration, fragment) {
			t.Fatalf("compatibility migration is missing schema repair fragment %q", fragment)
		}
	}

	rollbackMigration := readMigrationFile(t, "469_align_ops_github_repository_binding_table_with_connector_repository_model.down.sql")
	for _, fragment := range []string{
		"DROP INDEX IF EXISTS idx_ops_github_repository_binding_connector_repository",
		"ADD COLUMN IF NOT EXISTS project_id BIGINT",
		"fk_ops_github_repository_binding_project",
	} {
		if !strings.Contains(rollbackMigration, fragment) {
			t.Fatalf("rollback migration is missing schema restoration fragment %q", fragment)
		}
	}
}
