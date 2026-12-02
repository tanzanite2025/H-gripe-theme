package migrations_test

import (
	"strings"
	"testing"
)

func TestBicycleAxleInterfaceStandardCatalogMigrationDefinesReviewedSharedIdentity(t *testing.T) {
	upSQL := strings.ToLower(readMigrationFile(t, "453_create_bicycle_axle_interface_standard_catalog.up.sql"))
	downSQL := strings.ToLower(readMigrationFile(t, "453_create_bicycle_axle_interface_standard_catalog.down.sql"))
	for _, required := range []string{
		"create table bicycle_axle_interface_standards",
		"standard_code varchar(80) not null",
		"position varchar(16) not null",
		"axle_type varchar(32) not null",
		"axle_spacing_mm integer not null",
		"dropout_interface_diameter_mm numeric(8, 3)",
		"lifecycle_status in ('draft', 'active', 'retired', 'withdrawn')",
		"create table bicycle_axle_interface_standard_sources",
		"reviewed_fields jsonb",
		"verified_by_user_id bigint references users(id)",
		"require_verified_axle_interface_standard_before_activation",
		"prevent_removing_last_verified_axle_interface_standard_source",
		"prevent_redefining_referenced_axle_interface_standard",
	} {
		if !strings.Contains(upSQL, required) {
			t.Errorf("up migration is missing %q", required)
		}
	}
	if strings.Contains(upSQL, "insert into bicycle_axle_interface_standards") {
		t.Fatal("the standard directory must not seed unreviewed candidate standards")
	}
	if !strings.Contains(downSQL, "cannot remove the axle interface standard catalog while standards or source evidence exist") {
		t.Fatal("down migration must protect standards and source evidence")
	}
}
