package product

import (
	"encoding/json"
	"testing"
)

func validFrontHubSpecification() *HubSpecification {
	return &HubSpecification{
		SchemaVersion: 1,
		SalesUnit:     HubSalesUnitFrontHub,
		Model:         "  Dynamo H1  ",
		RidingUses:    []string{"road", "gravel"},
		FrontHub:      &HubProductPositionFacts{Material: "  aluminum  ", BearingType: "  sealed cartridge  "},
	}
}

func validFrontHubVariantSpecification() *HubVariantSpecification {
	return &HubVariantSpecification{
		FrontHub: &HubVariantPositionConfiguration{
			AxleType:            " THRU_AXLE ",
			AxleStandard:        " 12x100 mm ",
			AxleSpacingMM:       100,
			BrakeInterface:      " CENTER_LOCK ",
			SpokeHoleCount:      24,
			SpokeHeadStyle:      " J_BEND ",
			SpokeHoleDiameterMM: hubMeasurementPointer(2.6),
			WeightG:             hubMeasurementPointer(140),
		},
	}
}

func hubMeasurementPointer(value float64) *float64 {
	return &value
}

func TestValidateHubSpecificationRequiresRidingUseAndSalesUnitPositions(t *testing.T) {
	specification := validFrontHubSpecification()
	specification.Normalize()
	if err := ValidateHubSpecification(specification); err != nil {
		t.Fatalf("valid front hub specification was rejected: %v", err)
	}
	if specification.Model != "Dynamo H1" || specification.FrontHub.Material != "aluminum" {
		t.Fatalf("Normalize did not trim hub text: %#v", specification)
	}

	tests := []struct {
		name   string
		mutate func(*HubSpecification)
	}{
		{"missing front facts", func(spec *HubSpecification) { spec.FrontHub = nil }},
		{"unexpected rear facts", func(spec *HubSpecification) { spec.RearHub = &HubProductPositionFacts{} }},
		{"missing riding uses", func(spec *HubSpecification) { spec.RidingUses = nil }},
		{"unknown riding use", func(spec *HubSpecification) { spec.RidingUses = []string{"road", "commuting-ish"} }},
		{"duplicate riding use", func(spec *HubSpecification) { spec.RidingUses = []string{"road", "road"} }},
		{"unknown sales unit", func(spec *HubSpecification) { spec.SalesUnit = "pair" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			invalid := validFrontHubSpecification()
			test.mutate(invalid)
			if err := ValidateHubSpecification(invalid); err == nil {
				t.Fatal("invalid hub specification was accepted")
			}
		})
	}
}

func TestValidateHubSpecificationRequiresCompleteOptionalFlangeGeometry(t *testing.T) {
	specification := validFrontHubSpecification()
	specification.FrontHub.SpokeFlangeGeometry = &HubSpokeFlangeGeometry{
		LeftFlangeDistanceFromCenterMM: hubMeasurementPointer(32),
	}
	if err := ValidateHubSpecification(specification); err == nil {
		t.Fatal("partial spoke flange geometry was accepted")
	}

	specification.FrontHub.SpokeFlangeGeometry = &HubSpokeFlangeGeometry{
		LeftFlangeDistanceFromCenterMM:  hubMeasurementPointer(32),
		RightFlangeDistanceFromCenterMM: hubMeasurementPointer(34),
		LeftFlangePCDMM:                 hubMeasurementPointer(40),
		RightFlangePCDMM:                hubMeasurementPointer(44),
	}
	if err := ValidateHubSpecification(specification); err != nil {
		t.Fatalf("complete flange geometry was rejected: %v", err)
	}
}

func TestValidateHubVariantSpecificationEnforcesPositionAndRearDriveRules(t *testing.T) {
	productSpecification := validFrontHubSpecification()
	variantSpecification := validFrontHubVariantSpecification()
	variantSpecification.Normalize()
	if err := ValidateHubVariantSpecification(productSpecification, variantSpecification); err != nil {
		t.Fatalf("valid front hub SKU specification was rejected: %v", err)
	}
	configuration := variantSpecification.FrontHub
	if configuration.AxleType != "thru_axle" || configuration.BrakeInterface != "center_lock" || configuration.SpokeHeadStyle != "j_bend" {
		t.Fatalf("Normalize did not normalize supported enum keys: %#v", configuration)
	}

	productSpecification.SalesUnit = HubSalesUnitRearHub
	productSpecification.FrontHub = nil
	productSpecification.RearHub = &HubProductPositionFacts{}
	rearConfiguration := &HubVariantPositionConfiguration{
		AxleType:       "thru_axle",
		AxleStandard:   "12x142 mm",
		AxleSpacingMM:  142,
		BrakeInterface: "6_bolt",
		SpokeHoleCount: 24,
		SpokeHeadStyle: "straight_pull",
		DriveInterface: "freehub",
		FreehubBody:    "Shimano HG road",
	}
	if err := ValidateHubVariantSpecification(productSpecification, &HubVariantSpecification{RearHub: rearConfiguration}); err != nil {
		t.Fatalf("valid rear hub SKU specification was rejected: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*HubVariantPositionConfiguration)
	}{
		{"freehub requires body", func(configuration *HubVariantPositionConfiguration) { configuration.FreehubBody = "" }},
		{"non-freehub cannot have body", func(configuration *HubVariantPositionConfiguration) { configuration.DriveInterface = "freewheel" }},
		{"unknown axle type", func(configuration *HubVariantPositionConfiguration) { configuration.AxleType = "boost" }},
		{"unknown brake interface", func(configuration *HubVariantPositionConfiguration) { configuration.BrakeInterface = "six_bolt" }},
		{"unknown spoke style", func(configuration *HubVariantPositionConfiguration) { configuration.SpokeHeadStyle = "straight" }},
		{"unsupported spacing", func(configuration *HubVariantPositionConfiguration) { configuration.AxleSpacingMM = 251 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			invalid := *rearConfiguration
			test.mutate(&invalid)
			if err := ValidateHubVariantSpecification(productSpecification, &HubVariantSpecification{RearHub: &invalid}); err == nil {
				t.Fatal("invalid rear hub SKU specification was accepted")
			}
		})
	}
}

func TestHubDedicatedSpecificationsRejectUnknownFields(t *testing.T) {
	var productSpecification HubSpecification
	if err := json.Unmarshal([]byte(`{"schema_version":1,"sales_unit":"front_hub","model":"H1","riding_uses":["road"],"front_hub":{"unknown_engineering_field":"value"}}`), &productSpecification); err == nil {
		t.Fatal("unknown product-level hub field was accepted")
	}

	var variantSpecification HubVariantSpecification
	if err := json.Unmarshal([]byte(`{"front_hub":{"axle_type":"thru_axle","unexpected":true}}`), &variantSpecification); err == nil {
		t.Fatal("unknown SKU-level hub field was accepted")
	}
}
