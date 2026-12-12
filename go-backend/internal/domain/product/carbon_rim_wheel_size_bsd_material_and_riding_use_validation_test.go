package product

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCarbonRimWheelSizeMustAgreeWithBSDAndDoesNotInferRidingUse(t *testing.T) {
	spec := &CarbonRimSpecification{WheelSize: "700c", BeadSeatDiameterMM: 622, Material: "carbon_fiber", RidingUses: []string{"road", "gravel"}}
	require.NoError(t, ValidateCarbonRimWheelSizeMaterialAndRidingUses(spec, true))
	spec.WheelSize = "29-inch"
	require.NoError(t, ValidateCarbonRimWheelSizeMaterialAndRidingUses(spec, true))
	require.Equal(t, []string{"road", "gravel"}, spec.RidingUses)
	spec.WheelSize = "650b"
	require.ErrorContains(t, ValidateCarbonRimWheelSizeMaterialAndRidingUses(spec, true), "bead_seat_diameter_mm")
	spec.BeadSeatDiameterMM = 584
	require.NoError(t, ValidateCarbonRimWheelSizeMaterialAndRidingUses(spec, true))
	spec.Material = "aluminum"
	require.ErrorContains(t, ValidateCarbonRimWheelSizeMaterialAndRidingUses(spec, true), "material")
	spec.Material = "carbon_fiber"
	for _, uses := range [][]string{nil, {"road", "road"}, {"invalid code"}} {
		spec.RidingUses = uses
		require.Error(t, ValidateCarbonRimWheelSizeMaterialAndRidingUses(spec, true))
	}
	require.NoError(t, ValidateProductRidingUseCodes([]string{"snow"}, true))
}

func TestCarbonRimOlderDocumentsDoNotAcquireInventedWheelSizeOrRidingUses(t *testing.T) {
	old := &CarbonRimSpecification{BeadSeatDiameterMM: 622}
	require.NoError(t, ValidateCarbonRimWheelSizeMaterialAndRidingUses(old, false))
	require.Error(t, ValidateCarbonRimWheelSizeMaterialAndRidingUses(old, true))
	require.Empty(t, CarbonRimWheelSizeDisplayLabel(old.WheelSize))
	require.Empty(t, ProductRidingUseDisplayLabels(old.RidingUses, "en"))
}

func TestCarbonRimVariantSpecificationDiscardsRetiredVersionAndNetWeightFields(t *testing.T) {
	var specification CarbonRimVariantSpecification
	err := json.Unmarshal([]byte(`{"build_version":"standard","net_weight_grams":430,"spoke_hole_count":24,"weight_tolerance_grams":15,"decal_name":"Nobel black"}`), &specification)
	require.NoError(t, err)
	require.Equal(t, 24, specification.SpokeHoleCount)
	require.Equal(t, 15.0, specification.WeightToleranceGrams)
	require.Equal(t, "Nobel black", specification.DecalName)

	encoded, err := json.Marshal(specification)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "build_version")
	require.NotContains(t, string(encoded), "net_weight_grams")
	require.Contains(t, string(encoded), `"decal_name":"Nobel black"`)
}
