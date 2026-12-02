package migrations_test

import (
	"strings"
	"testing"
)

func TestUnifyFrameAndForkFitmentMigrationUsesReviewedAxleInterfaceStandards(t *testing.T) {
	upSQL := strings.ToLower(readMigrationFile(t, "455_unify_frame_and_fork_fitment_with_axle_interface_standards.up.sql"))
	downSQL := strings.ToLower(readMigrationFile(t, "455_unify_frame_and_fork_fitment_with_axle_interface_standards.down.sql"))
	for _, required := range []string{
		"cannot replace legacy fitment hub specifications until their records and relationships are reviewed",
		"rename column axle_spacing_mm to hub_over_locknut_dimension_mm",
		"create table fitment_frame_axle_interface_standards",
		"create table fitment_fork_axle_interface_standards",
		"references bicycle_axle_interface_standards(id) on delete restrict",
		"enforce_frame_axle_interface_standard_position",
		"enforce_fork_axle_interface_standard_position",
		"where id = new.standard_id\n    for update",
		"hub_over_locknut_dimension_mm", "dropout_interface_diameter_mm",
	} {
		if !strings.Contains(upSQL, required) {
			t.Errorf("migration is missing %q", required)
		}
	}
	if !strings.Contains(downSQL, "cannot restore legacy fitment hub specifications while axle standard relationships exist") {
		t.Fatal("down migration must preserve the new frame and fork relationships")
	}
	for _, required := range []string{
		"wr_mm double precision",
		"wl_mm double precision",
		"pcdr_mm double precision",
		"pcdl_mm double precision",
		"fitment_hub_specifications_spoke_geometry_complete_check",
	} {
		if !strings.Contains(downSQL, required) {
			t.Errorf("down migration does not restore the legacy fitment hub schema field or constraint %q", required)
		}
	}
}
