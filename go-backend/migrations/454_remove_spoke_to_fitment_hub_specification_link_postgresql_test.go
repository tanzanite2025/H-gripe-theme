package migrations_test

import (
	"context"
	"database/sql"
	"testing"
)

func TestRemoveSpokeFitmentLinkBlocksUnreviewedMappingsAndPreservesRealModels(t *testing.T) {
	tx := createIsolatedCarbonRimSpecificationMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), `
CREATE TEMP TABLE fitment_hub_specifications (id BIGINT PRIMARY KEY) ON COMMIT DROP;
CREATE TEMP TABLE spoke_hub_models (
    id BIGSERIAL PRIMARY KEY,
    code TEXT NOT NULL,
    fitment_hub_specification_id BIGINT
) ON COMMIT DROP;
CREATE INDEX idx_spoke_hub_models_fitment_specification_id ON spoke_hub_models(fitment_hub_specification_id);
INSERT INTO spoke_hub_models(code, fitment_hub_specification_id) VALUES ('real-hub-model', 10);
INSERT INTO fitment_hub_specifications(id) VALUES (10);
SET LOCAL search_path TO pg_temp;
`); err != nil {
		t.Fatalf("prepare linked real spoke hub model fixture: %v", err)
	}
	upSQL := readMigrationFile(t, "454_remove_spoke_to_fitment_hub_specification_link.up.sql")
	expectSpokeFitmentLinkMigrationRejection(t, tx, upSQL)
	if _, err := tx.ExecContext(t.Context(), "UPDATE spoke_hub_models SET fitment_hub_specification_id = NULL"); err != nil {
		t.Fatalf("clear reviewed nullable legacy link: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), upSQL); err != nil {
		t.Fatalf("remove unused fitment link from real hub model catalog: %v", err)
	}
	var modelCount int64
	if err := tx.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM spoke_hub_models WHERE code = 'real-hub-model'").Scan(&modelCount); err != nil {
		t.Fatal(err)
	}
	if modelCount != 1 {
		t.Fatalf("real spoke hub model was not preserved: count=%d", modelCount)
	}
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "454_remove_spoke_to_fitment_hub_specification_link.down.sql")); err != nil {
		t.Fatalf("restore empty legacy relation column: %v", err)
	}
}

func expectSpokeFitmentLinkMigrationRejection(t *testing.T, tx *sql.Tx, statement string) {
	t.Helper()
	ctx := context.Background()
	if _, err := tx.ExecContext(ctx, "SAVEPOINT expected_spoke_fitment_link_rejection"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, statement); err == nil {
		t.Fatal("expected migration to reject unreviewed spoke model mappings")
	}
	if _, err := tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT expected_spoke_fitment_link_rejection"); err != nil {
		t.Fatal(err)
	}
}
