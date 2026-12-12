package product

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func validHubSeriesSpecificationForIndependentSalesVariantTest() *HubSpecification {
	return &HubSpecification{SchemaVersion: 2, SeriesName: " Example Series "}
}

func validHubSalesVariantSpecificationForPositionTest(unit HubSalesUnit) *HubVariantSpecification {
	spec := &HubVariantSpecification{SchemaVersion: 3, SalesUnit: unit, Model: " Example Model ", RidingUses: []string{"road", "gravel"}}
	if requiresFrontHub(unit) {
		spec.FrontHub = &HubVariantPositionConfiguration{AxleInterfaceStandardCodes: []string{"front_ta_12x100"}, BrakeInterface: "center_lock", SpokeHoleCount: 24, SpokeHeadStyle: "j_bend", Material: " aluminum ", BearingType: " sealed cartridge "}
	}
	if requiresRearHub(unit) {
		spec.RearHub = &HubVariantPositionConfiguration{AxleInterfaceStandardCodes: []string{"rear_ta_12x142"}, BrakeInterface: "center_lock", SpokeHoleCount: 24, SpokeHeadStyle: "j_bend", DriveInterface: "freehub", FreehubBody: "Shimano HG road"}
	}
	return spec
}

func hubMeasurementPointer(value float64) *float64 { return &value }

func TestHubSeriesAndSalesVariantSpecificationsAllowMixedFrontRearAndHubset(t *testing.T) {
	series := validHubSeriesSpecificationForIndependentSalesVariantTest()
	series.Normalize()
	require.NoError(t, ValidateHubSpecification(series))
	require.Equal(t, "Example Series", series.SeriesName)
	for _, unit := range []HubSalesUnit{HubSalesUnitFrontHub, HubSalesUnitRearHub, HubSalesUnitHubset} {
		spec := validHubSalesVariantSpecificationForPositionTest(unit)
		spec.Normalize()
		require.NoError(t, ValidateHubVariantSpecification(series, spec))
		require.Equal(t, "Example Model", spec.Model)
		if spec.FrontHub != nil {
			require.Equal(t, "aluminum", spec.FrontHub.Material)
		}
	}
	encoded, err := json.Marshal(series)
	require.NoError(t, err)
	require.JSONEq(t, `{"schema_version":2,"series_name":"Example Series"}`, string(encoded))
}

func TestHubIndependentSalesVariantRejectsInvalidVersionsPositionsAndRequiredFacts(t *testing.T) {
	series := validHubSeriesSpecificationForIndependentSalesVariantTest()
	for name, mutate := range map[string]func(*HubVariantSpecification){
		"legacy version":    func(spec *HubVariantSpecification) { spec.SchemaVersion = 2 },
		"missing selection": func(spec *HubVariantSpecification) { spec.SalesUnit = "" },
		"unknown selection": func(spec *HubVariantSpecification) { spec.SalesUnit = "pair" },
		"missing model":     func(spec *HubVariantSpecification) { spec.Model = " " },
		"oversized model":   func(spec *HubVariantSpecification) { spec.Model = strings.Repeat("中", 54) },
		"missing uses":      func(spec *HubVariantSpecification) { spec.RidingUses = nil },
		"duplicate uses":    func(spec *HubVariantSpecification) { spec.RidingUses = []string{"road", "road"} },
		"invalid use code":  func(spec *HubVariantSpecification) { spec.RidingUses = []string{"invalid code"} },
		"missing front":     func(spec *HubVariantSpecification) { spec.FrontHub = nil },
		"unexpected rear": func(spec *HubVariantSpecification) {
			spec.RearHub = validHubSalesVariantSpecificationForPositionTest(HubSalesUnitRearHub).RearHub
		},
		"rear fields on front": func(spec *HubVariantSpecification) { spec.FrontHub.DriveInterface = "freehub" },
		"invalid hole count":   func(spec *HubVariantSpecification) { spec.FrontHub.SpokeHoleCount = 129 },
		"unknown brake":        func(spec *HubVariantSpecification) { spec.FrontHub.BrakeInterface = "six_bolt" },
		"unknown spoke style":  func(spec *HubVariantSpecification) { spec.FrontHub.SpokeHeadStyle = "straight" },
		"duplicate axle codes": func(spec *HubVariantSpecification) {
			spec.FrontHub.AxleInterfaceStandardCodes = []string{"front_ta_12x100", "front_ta_12x100"}
		},
		"zero weight":     func(spec *HubVariantSpecification) { spec.FrontHub.WeightG = hubMeasurementPointer(0) },
		"infinite weight": func(spec *HubVariantSpecification) { spec.FrontHub.WeightG = hubMeasurementPointer(math.Inf(1)) },
		"nan hole diameter": func(spec *HubVariantSpecification) {
			spec.FrontHub.SpokeHoleDiameterMM = hubMeasurementPointer(math.NaN())
		},
	} {
		t.Run(name, func(t *testing.T) {
			spec := validHubSalesVariantSpecificationForPositionTest(HubSalesUnitFrontHub)
			mutate(spec)
			spec.Normalize()
			require.Error(t, ValidateHubVariantSpecification(series, spec))
		})
	}
	for _, invalid := range []*HubSpecification{nil, {SchemaVersion: 1, SeriesName: "Series"}, {SchemaVersion: 2}, {SchemaVersion: 2, SeriesName: strings.Repeat("中", 54)}} {
		require.Error(t, ValidateHubSpecification(invalid))
	}
	rear := validHubSalesVariantSpecificationForPositionTest(HubSalesUnitRearHub)
	rear.RearHub.FreehubBody = ""
	require.Error(t, ValidateHubVariantSpecification(series, rear))
	rear.RearHub.DriveInterface = "fixed"
	require.NoError(t, ValidateHubVariantSpecification(series, rear))
	rear.RearHub.FreehubBody = "HG"
	require.Error(t, ValidateHubVariantSpecification(series, rear))
	set := validHubSalesVariantSpecificationForPositionTest(HubSalesUnitHubset)
	set.RearHub = nil
	require.Error(t, ValidateHubVariantSpecification(series, set))
}

func TestHubSalesVariantOptionalFlangeGeometryBelongsToEachPositionAndRequiresCompleteMeasurements(t *testing.T) {
	series := validHubSeriesSpecificationForIndependentSalesVariantTest()
	spec := validHubSalesVariantSpecificationForPositionTest(HubSalesUnitFrontHub)
	spec.FrontHub.SpokeFlangeGeometry = &HubSpokeFlangeGeometry{LeftFlangeDistanceFromCenterMM: hubMeasurementPointer(32)}
	require.Error(t, ValidateHubVariantSpecification(series, spec))
	spec.FrontHub.SpokeFlangeGeometry = &HubSpokeFlangeGeometry{LeftFlangeDistanceFromCenterMM: hubMeasurementPointer(32), RightFlangeDistanceFromCenterMM: hubMeasurementPointer(34), LeftFlangePCDMM: hubMeasurementPointer(40), RightFlangePCDMM: hubMeasurementPointer(44)}
	require.NoError(t, ValidateHubVariantSpecification(series, spec))
	spec.FrontHub.SpokeFlangeGeometry.LeftFlangePCDMM = hubMeasurementPointer(151)
	require.Error(t, ValidateHubVariantSpecification(series, spec))
}

func TestHubDedicatedSpecificationsRejectRemovedProductFieldsUnknownNestedFieldsAndNullPositions(t *testing.T) {
	for _, field := range []string{`"sales_unit":"front_hub"`, `"model":"H1"`, `"riding_uses":["road"]`, `"front_hub":{}`, `"rear_hub":{}`} {
		var series HubSpecification
		require.Error(t, json.Unmarshal([]byte(`{"schema_version":2,"series_name":"Series",`+field+`}`), &series))
	}
	for _, raw := range []string{
		`{"schema_version":3,"front_hub":{"unexpected":true}}`,
		`{"schema_version":3,"front_hub":{"spoke_flange_geometry":{"left_flange_pcd_mm":40,"unexpected":1}}}`,
		`{"schema_version":3,"rear_hub":null}`,
	} {
		var spec HubVariantSpecification
		require.Error(t, json.Unmarshal([]byte(raw), &spec))
	}
}

func TestHubSalesVariantMechanicalIdentityDistinguishesPositionAndIgnoresCorrectableLabelsUsesAndWeight(t *testing.T) {
	spec := validHubSalesVariantSpecificationForPositionTest(HubSalesUnitFrontHub)
	identity := HubVariantSalesConfigurationIdentity(spec)
	spec.Model = "Corrected model spelling"
	spec.RidingUses = []string{"touring-bikepacking"}
	spec.FrontHub.WeightG = hubMeasurementPointer(140)
	require.Equal(t, identity, HubVariantSalesConfigurationIdentity(spec))
	spec.FrontHub.SpokeHoleCount = 28
	require.NotEqual(t, identity, HubVariantSalesConfigurationIdentity(spec))
	require.NotEqual(t, identity, HubVariantSalesConfigurationIdentity(validHubSalesVariantSpecificationForPositionTest(HubSalesUnitRearHub)))
}
