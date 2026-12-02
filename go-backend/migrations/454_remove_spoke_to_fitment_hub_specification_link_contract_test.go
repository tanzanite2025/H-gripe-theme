package migrations_test

import (
	"strings"
	"testing"
)

func TestRemovingSpokeFitmentLinkRequiresNoMappedModels(t *testing.T) {
	upSQL := strings.ToLower(readMigrationFile(t, "454_remove_spoke_to_fitment_hub_specification_link.up.sql"))
	downSQL := strings.ToLower(readMigrationFile(t, "454_remove_spoke_to_fitment_hub_specification_link.down.sql"))
	if !strings.Contains(upSQL, "where fitment_hub_specification_id is not null") ||
		!strings.Contains(upSQL, "spoke hub models still reference legacy fitment specifications") {
		t.Fatal("up migration must stop when any legacy model mapping needs review")
	}
	for _, required := range []string{
		"drop constraint if exists fk_spoke_hub_models_fitment_hub_specification",
		"drop index if exists idx_spoke_hub_models_fitment_specification_id",
		"drop column fitment_hub_specification_id",
	} {
		if !strings.Contains(upSQL, required) {
			t.Errorf("up migration is missing %q", required)
		}
	}
	if !strings.Contains(downSQL, "add column fitment_hub_specification_id bigint") {
		t.Fatal("down migration must restore the legacy nullable column shape")
	}
}
