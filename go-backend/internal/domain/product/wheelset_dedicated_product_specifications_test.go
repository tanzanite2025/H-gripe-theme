package product

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWheelsetSpecificationAllowsDifferentFrontAndRearSizesAndMissingOptionalFields(t *testing.T) {
	specification := &WheelsetSpecification{
		SchemaVersion: 4,
		RidingUses:    []string{"gravel", "touring-bikepacking"},
		FrontWheel: WheelsetProductWheelSpecification{
			WheelSize:              "700C",
			SpokeHoleCount:         24,
			LeftSideLacingPattern:  "2x",
			RightSideLacingPattern: "3x",
		},
		RearWheel: WheelsetProductWheelSpecification{
			WheelSize:              "650B",
			SpokeHoleCount:         28,
			LeftSideLacingPattern:  "3x",
			RightSideLacingPattern: "3x",
		},
	}

	if err := ValidateWheelsetSpecification(specification); err != nil {
		t.Fatalf("expected valid wheelset specification: %v", err)
	}
	if specification.FrontWheel.WheelSize == specification.RearWheel.WheelSize {
		t.Fatal("test specification must keep front and rear wheel sizes distinct")
	}
}

func TestValidateWheelsetSpecificationRequiresFrontAndRearProductFacts(t *testing.T) {
	valid := WheelsetSpecification{
		SchemaVersion: 4,
		RidingUses:    []string{"road"},
		FrontWheel: WheelsetProductWheelSpecification{
			WheelSize: "700C", SpokeHoleCount: 24, LeftSideLacingPattern: "2x", RightSideLacingPattern: "2x",
		},
		RearWheel: WheelsetProductWheelSpecification{
			WheelSize: "700C", SpokeHoleCount: 28, LeftSideLacingPattern: "3x", RightSideLacingPattern: "3x",
		},
	}
	tests := []struct {
		name   string
		mutate func(*WheelsetSpecification)
	}{
		{"front wheel size", func(spec *WheelsetSpecification) { spec.FrontWheel.WheelSize = " " }},
		{"rear wheel size", func(spec *WheelsetSpecification) { spec.RearWheel.WheelSize = "" }},
		{"front spoke hole count", func(spec *WheelsetSpecification) { spec.FrontWheel.SpokeHoleCount = 0 }},
		{"rear spoke hole count", func(spec *WheelsetSpecification) { spec.RearWheel.SpokeHoleCount = 0 }},
		{"front left lacing pattern", func(spec *WheelsetSpecification) { spec.FrontWheel.LeftSideLacingPattern = " " }},
		{"rear right lacing pattern", func(spec *WheelsetSpecification) { spec.RearWheel.RightSideLacingPattern = " " }},
		{"missing riding uses", func(spec *WheelsetSpecification) { spec.RidingUses = nil }},
		{"invalid riding use code", func(spec *WheelsetSpecification) { spec.RidingUses = []string{"invalid code"} }},
		{"duplicate riding use", func(spec *WheelsetSpecification) { spec.RidingUses = []string{"road", "road"} }},
		{"previous schema version", func(spec *WheelsetSpecification) { spec.SchemaVersion = 3 }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			specification := valid
			specification.RidingUses = append([]string(nil), valid.RidingUses...)
			test.mutate(&specification)
			if err := ValidateWheelsetSpecification(&specification); err == nil {
				t.Fatal("expected invalid wheelset specification")
			}
		})
	}
}

func TestValidateWheelsetSpecificationRejectsInvalidOptionalValues(t *testing.T) {
	negativeWidth := -1.0
	tooNarrowExternalWidth := 20.0
	internalWidth := 25.0
	valid := func() WheelsetSpecification {
		return WheelsetSpecification{
			SchemaVersion: 4,
			RidingUses:    []string{"road"},
			FrontWheel: WheelsetProductWheelSpecification{
				WheelSize: "700C", SpokeHoleCount: 24, LeftSideLacingPattern: "2x", RightSideLacingPattern: "2x",
			},
			RearWheel: WheelsetProductWheelSpecification{
				WheelSize: "700C", SpokeHoleCount: 28, LeftSideLacingPattern: "3x", RightSideLacingPattern: "3x",
			},
		}
	}
	tests := []struct {
		name   string
		mutate func(*WheelsetSpecification)
	}{
		{"non-positive optional measurement", func(spec *WheelsetSpecification) { spec.FrontWheel.RimDepthMM = &negativeWidth }},
		{"freehub body belongs only to rear wheel", func(spec *WheelsetSpecification) { spec.FrontWheel.FreehubBody = "XDR" }},
		{"external width must exceed internal width", func(spec *WheelsetSpecification) {
			spec.FrontWheel.RimInternalWidthMM = &internalWidth
			spec.FrontWheel.RimExternalWidthMM = &tooNarrowExternalWidth
		}},
		{"hole count outside supported range", func(spec *WheelsetSpecification) { spec.FrontWheel.SpokeHoleCount = 129 }},
		{"lacing pattern longer than allowed", func(spec *WheelsetSpecification) { spec.RearWheel.RightSideLacingPattern = strings.Repeat("x", 65) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			specification := valid()
			test.mutate(&specification)
			if err := ValidateWheelsetSpecification(&specification); err == nil {
				t.Fatal("expected invalid wheelset specification")
			}
		})
	}
}

func TestWheelsetSpecificationRejectsUnknownFieldsAtEveryLevel(t *testing.T) {
	for _, raw := range []string{
		`{"schema_version":4,"unknown":true}`,
		`{"schema_version":4,"front_wheel":{"unknown":true}}`,
		`{"schema_version":4,"front_wheel":{"lacing_patterns":["2x"]}}`,
		`{"schema_version":1,"front_wheel":{"spoke_hole_counts":[24],"material":"aluminum"}}`,
	} {
		var specification WheelsetSpecification
		if err := json.Unmarshal([]byte(raw), &specification); err == nil {
			t.Fatalf("expected unknown field to be rejected: %s", raw)
		}
	}
}
