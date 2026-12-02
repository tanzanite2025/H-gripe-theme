package axleinterfacecatalog

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBicycleAxleInterfaceStandardAcceptsUnverifiedDraftWithoutInventedDiameter(t *testing.T) {
	standard := validBicycleAxleInterfaceStandard()
	standard.DropoutInterfaceDiameterMM = nil
	standard.LifecycleStatus = LifecycleStatusDraft

	require.NoError(t, standard.Validate())
}

func TestBicycleAxleInterfaceStandardRejectsInvalidPositionSpacingAndDiameter(t *testing.T) {
	for _, scenario := range []struct {
		name   string
		change func(*BicycleAxleInterfaceStandard)
	}{
		{"invalid position", func(standard *BicycleAxleInterfaceStandard) { standard.Position = "center" }},
		{"invalid hub over locknut dimension", func(standard *BicycleAxleInterfaceStandard) { standard.HubOverLocknutDimensionMM = 0 }},
		{"invalid interface diameter", func(standard *BicycleAxleInterfaceStandard) {
			standard.DropoutInterfaceDiameterMM = axleInterfaceTestFloatPointer(0)
		}},
		{"non-canonical code", func(standard *BicycleAxleInterfaceStandard) { standard.StandardCode = "FRONT TA 15X100" }},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			standard := validBicycleAxleInterfaceStandard()
			scenario.change(&standard)
			require.Error(t, standard.Validate())
		})
	}
}

func TestVerifiedAxleInterfaceSourceRequiresAllFieldsAndIndependentReviewer(t *testing.T) {
	userID := uint(42)
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	source := BicycleAxleInterfaceSource{
		SourceType:       SourceTypeManufacturerDocument,
		PublisherName:    "Manufacturer",
		DocumentTitle:    "Front hub dimensions",
		SourceURL:        "https://example.com/front-hub.pdf",
		ReviewedFields:   append([]string(nil), requiredVerifiedFields...),
		ReviewStatus:     SourceReviewStatusVerified,
		VerifiedAt:       &now,
		VerifiedByUserID: &userID,
	}

	require.NoError(t, source.Validate())
	source.ReviewedFields = []string{"position", "axle_type", "hub_over_locknut_dimension_mm"}
	require.ErrorContains(t, source.Validate(), "all interface fields")
	source.ReviewedFields = append([]string(nil), requiredVerifiedFields...)
	source.SourceURL = "file:///tmp/spec.pdf"
	require.ErrorContains(t, source.Validate(), "absolute HTTP or HTTPS URL")
}

func TestAxleInterfaceStandardEnumsMatchDatabaseAndAdminContracts(t *testing.T) {
	_, testFile, _, ok := runtime.Caller(0)
	require.True(t, ok)
	backendDirectory := filepath.Clean(filepath.Join(filepath.Dir(testFile), "..", "..", ".."))
	migration, err := os.ReadFile(filepath.Join(backendDirectory, "migrations", "453_create_bicycle_axle_interface_standard_catalog.up.sql"))
	require.NoError(t, err)
	adminTypes, err := os.ReadFile(filepath.Join(backendDirectory, "web", "admin", "src", "api", "bicycleAxleInterfaceStandards.ts"))
	require.NoError(t, err)
	migrationText := string(migration)
	adminText := string(adminTypes)

	for _, value := range []string{"quick_release", "thru_axle", "bolt_on", "other", "front", "rear", "draft", "active", "retired", "withdrawn"} {
		require.True(t, strings.Contains(migrationText, value), "database migration does not include %q", value)
		require.True(t, strings.Contains(adminText, "'"+value+"'"), "Admin API contract does not include %q", value)
	}
	for _, value := range []string{"manufacturer_document", "formal_standard", "manufacturer_product_page", "submitted", "verified", "rejected"} {
		require.True(t, strings.Contains(migrationText, value), "database migration does not include %q", value)
		require.True(t, strings.Contains(adminText, "'"+value+"'"), "Admin API contract does not include %q", value)
	}
}

func validBicycleAxleInterfaceStandard() BicycleAxleInterfaceStandard {
	return BicycleAxleInterfaceStandard{
		StandardCode:               "front_ta_15x100",
		DisplayName:                "Front 15 x 100 mm thru axle",
		Position:                   PositionFront,
		AxleType:                   AxleTypeThruAxle,
		HubOverLocknutDimensionMM:  100,
		DropoutInterfaceDiameterMM: axleInterfaceTestFloatPointer(15),
		LifecycleStatus:            LifecycleStatusDraft,
	}
}

func axleInterfaceTestFloatPointer(value float64) *float64 {
	return &value
}
