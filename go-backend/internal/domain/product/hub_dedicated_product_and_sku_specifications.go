package product

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

const ProductTypeHub = "hub"

type HubSalesUnit string

const (
	HubSalesUnitFrontHub HubSalesUnit = "front_hub"
	HubSalesUnitRearHub  HubSalesUnit = "rear_hub"
	HubSalesUnitHubset   HubSalesUnit = "hubset"
)

type HubProductPosition string

const (
	HubProductPositionFront HubProductPosition = "front_hub"
	HubProductPositionRear  HubProductPosition = "rear_hub"
)

type HubSpecification struct {
	SchemaVersion int    `json:"schema_version"`
	SeriesName    string `json:"series_name"`
}

type HubSpokeFlangeGeometry struct {
	LeftFlangeDistanceFromCenterMM  *float64 `json:"left_flange_distance_from_center_mm"`
	RightFlangeDistanceFromCenterMM *float64 `json:"right_flange_distance_from_center_mm"`
	LeftFlangePCDMM                 *float64 `json:"left_flange_pcd_mm"`
	RightFlangePCDMM                *float64 `json:"right_flange_pcd_mm"`
}

type HubVariantSpecification struct {
	SchemaVersion int                              `json:"schema_version"`
	SalesUnit     HubSalesUnit                     `json:"sales_unit"`
	Model         string                           `json:"model"`
	RidingUses    []string                         `json:"riding_uses"`
	FrontHub      *HubVariantPositionConfiguration `json:"front_hub,omitempty"`
	RearHub       *HubVariantPositionConfiguration `json:"rear_hub,omitempty"`
}

type HubVariantPositionConfiguration struct {
	Material                   string                  `json:"material,omitempty"`
	BearingType                string                  `json:"bearing_type,omitempty"`
	SpokeFlangeGeometry        *HubSpokeFlangeGeometry `json:"spoke_flange_geometry,omitempty"`
	AxleInterfaceStandardCodes []string                `json:"axle_interface_standard_codes"`
	BrakeInterface             string                  `json:"brake_interface"`
	SpokeHoleCount             int                     `json:"spoke_hole_count"`
	SpokeHoleDistribution      string                  `json:"spoke_hole_distribution,omitempty"`
	SpokeHeadStyle             string                  `json:"spoke_head_style"`
	SpokeHoleDiameterMM        *float64                `json:"spoke_hole_diameter_mm,omitempty"`
	WeightG                    *float64                `json:"weight_g,omitempty"`
	DriveInterface             string                  `json:"drive_interface,omitempty"`
	FreehubBody                string                  `json:"freehub_body,omitempty"`
}

func (spec *HubSpecification) UnmarshalJSON(data []byte) error {
	type hubSpecificationJSON HubSpecification
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*hubSpecificationJSON)(spec))
}

func (spec *HubVariantSpecification) UnmarshalJSON(data []byte) error {
	var positions map[string]json.RawMessage
	if err := json.Unmarshal(data, &positions); err != nil {
		return err
	}
	for _, position := range []string{"front_hub", "rear_hub"} {
		if value, exists := positions[position]; exists && bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return fmt.Errorf("hub_variant_specification.%s must be omitted or contain an object, not null", position)
		}
	}
	type hubVariantSpecificationJSON HubVariantSpecification
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*hubVariantSpecificationJSON)(spec))
}

func (spec *HubSpecification) Normalize() {
	if spec == nil {
		return
	}
	spec.SeriesName = strings.TrimSpace(spec.SeriesName)
}

func (spec *HubVariantSpecification) Normalize() {
	if spec == nil {
		return
	}
	spec.SalesUnit = HubSalesUnit(strings.TrimSpace(string(spec.SalesUnit)))
	spec.Model = strings.TrimSpace(spec.Model)
	normalizeProductRidingUses(spec.RidingUses)
	if spec.FrontHub != nil {
		spec.FrontHub.normalize()
	}
	if spec.RearHub != nil {
		spec.RearHub.normalize()
	}
}

func (configuration *HubVariantPositionConfiguration) normalize() {
	configuration.Material = strings.TrimSpace(configuration.Material)
	configuration.BearingType = strings.TrimSpace(configuration.BearingType)
	sort.Strings(configuration.AxleInterfaceStandardCodes)
	configuration.BrakeInterface = strings.ToLower(strings.TrimSpace(configuration.BrakeInterface))
	configuration.SpokeHoleDistribution = strings.ToLower(strings.TrimSpace(configuration.SpokeHoleDistribution))
	configuration.SpokeHeadStyle = strings.ToLower(strings.TrimSpace(configuration.SpokeHeadStyle))
	configuration.DriveInterface = strings.ToLower(strings.TrimSpace(configuration.DriveInterface))
	configuration.FreehubBody = strings.TrimSpace(configuration.FreehubBody)
}

func ValidateHubSpecification(spec *HubSpecification) error {
	if spec == nil || spec.SchemaVersion != 2 {
		return fmt.Errorf("hub_specification requires schema_version 2")
	}
	if strings.TrimSpace(spec.SeriesName) == "" || len(spec.SeriesName) > 160 {
		return fmt.Errorf("hub_specification.series_name is required and must not exceed 160 bytes")
	}
	return nil
}

func ValidateHubVariantSpecification(productSpecification *HubSpecification, variantSpecification *HubVariantSpecification) error {
	if err := ValidateHubSpecification(productSpecification); err != nil {
		return err
	}
	if variantSpecification == nil || variantSpecification.SchemaVersion != 3 {
		return fmt.Errorf("hub SKU requires hub_variant_specification schema_version 3")
	}
	if variantSpecification.SalesUnit != HubSalesUnitFrontHub && variantSpecification.SalesUnit != HubSalesUnitRearHub && variantSpecification.SalesUnit != HubSalesUnitHubset {
		return fmt.Errorf("hub_variant_specification.sales_unit must be front_hub, rear_hub or hubset")
	}
	if strings.TrimSpace(variantSpecification.Model) == "" || len(variantSpecification.Model) > 160 {
		return fmt.Errorf("hub_variant_specification.model is required and must not exceed 160 bytes")
	}
	if err := ValidateProductRidingUseCodes(variantSpecification.RidingUses, true); err != nil {
		return err
	}
	if requiresFrontHub(variantSpecification.SalesUnit) != (variantSpecification.FrontHub != nil) {
		return fmt.Errorf("hub_variant_specification.front_hub does not match sales_unit")
	}
	if requiresRearHub(variantSpecification.SalesUnit) != (variantSpecification.RearHub != nil) {
		return fmt.Errorf("hub_variant_specification.rear_hub does not match sales_unit")
	}
	if variantSpecification.FrontHub != nil {
		if err := validateHubVariantPositionConfiguration("front_hub", variantSpecification.FrontHub, false); err != nil {
			return err
		}
	}
	if variantSpecification.RearHub != nil {
		if err := validateHubVariantPositionConfiguration("rear_hub", variantSpecification.RearHub, true); err != nil {
			return err
		}
	}
	return nil
}

func HubVariantSalesConfigurationIdentity(specification *HubVariantSpecification) string {
	if specification == nil {
		return ""
	}
	identity := *specification
	identity.Model = ""
	identity.RidingUses = nil
	if identity.FrontHub != nil {
		front := *identity.FrontHub
		front.WeightG = nil
		identity.FrontHub = &front
	}
	if identity.RearHub != nil {
		rear := *identity.RearHub
		rear.WeightG = nil
		identity.RearHub = &rear
	}
	encoded, _ := json.Marshal(identity)
	return string(encoded)
}

func HubVariantMechanicalConfigurationWithoutAxleCodeSelectionIdentity(specification *HubVariantSpecification) string {
	if specification == nil {
		return ""
	}
	identity := *specification
	if identity.FrontHub != nil {
		front := *identity.FrontHub
		front.AxleInterfaceStandardCodes = nil
		identity.FrontHub = &front
	}
	if identity.RearHub != nil {
		rear := *identity.RearHub
		rear.AxleInterfaceStandardCodes = nil
		identity.RearHub = &rear
	}
	return HubVariantSalesConfigurationIdentity(&identity)
}

func requiresFrontHub(salesUnit HubSalesUnit) bool {
	return salesUnit == HubSalesUnitFrontHub || salesUnit == HubSalesUnitHubset
}

func requiresRearHub(salesUnit HubSalesUnit) bool {
	return salesUnit == HubSalesUnitRearHub || salesUnit == HubSalesUnitHubset
}

func validateHubVariantPositionFacts(position string, facts *HubVariantPositionConfiguration) error {
	if len(facts.Material) > 120 {
		return fmt.Errorf("hub_variant_specification.%s.material exceeds 120 bytes", position)
	}
	if len(facts.BearingType) > 120 {
		return fmt.Errorf("hub_variant_specification.%s.bearing_type exceeds 120 bytes", position)
	}
	if facts.SpokeFlangeGeometry != nil {
		geometry := facts.SpokeFlangeGeometry
		values := []*float64{
			geometry.LeftFlangeDistanceFromCenterMM,
			geometry.RightFlangeDistanceFromCenterMM,
			geometry.LeftFlangePCDMM,
			geometry.RightFlangePCDMM,
		}
		filled := 0
		for _, value := range values {
			if value != nil {
				filled++
			}
		}
		if filled != len(values) {
			return fmt.Errorf("hub_variant_specification.%s.spoke_flange_geometry requires all four flange measurements", position)
		}
		for index, value := range values {
			maximum := 100.0
			if index >= 2 {
				maximum = 150
			}
			if !isFiniteHubMeasurement(*value) || *value <= 0 || *value > maximum {
				return fmt.Errorf("hub_variant_specification.%s.spoke_flange_geometry measurement is outside its supported range", position)
			}
		}
	}
	return nil
}

func validateHubVariantPositionConfiguration(position string, configuration *HubVariantPositionConfiguration, rear bool) error {
	if err := validateHubVariantPositionFacts(position, configuration); err != nil {
		return err
	}
	if err := ValidateProductAxleInterfaceStandardCodes(configuration.AxleInterfaceStandardCodes); err != nil {
		return fmt.Errorf("hub_variant_specification.%s: %w", position, err)
	}
	switch configuration.BrakeInterface {
	case "6_bolt", "center_lock", "rim_brake", "no_disc_mount", "other":
	default:
		return fmt.Errorf("hub_variant_specification.%s.brake_interface is unsupported", position)
	}
	if configuration.SpokeHoleCount < 1 || configuration.SpokeHoleCount > 128 {
		return fmt.Errorf("hub_variant_specification.%s.spoke_hole_count must be between 1 and 128", position)
	}
	if configuration.SpokeHoleDistribution != "" {
		switch configuration.SpokeHoleDistribution {
		case "uniform", "paired", "2-to-1", "g3", "other":
		default:
			return fmt.Errorf("hub_variant_specification.%s.spoke_hole_distribution is unsupported", position)
		}
	}
	switch configuration.SpokeHeadStyle {
	case "j_bend", "straight_pull", "other":
	default:
		return fmt.Errorf("hub_variant_specification.%s.spoke_head_style is unsupported", position)
	}
	if configuration.SpokeHoleDiameterMM != nil && (!isFiniteHubMeasurement(*configuration.SpokeHoleDiameterMM) || *configuration.SpokeHoleDiameterMM > 10) {
		return fmt.Errorf("hub_variant_specification.%s.spoke_hole_diameter_mm must be positive and no greater than 10 mm", position)
	}
	if configuration.WeightG != nil && !isFiniteHubMeasurement(*configuration.WeightG) {
		return fmt.Errorf("hub_variant_specification.%s.weight_g must be a finite positive number", position)
	}
	if !rear {
		if configuration.DriveInterface != "" || configuration.FreehubBody != "" {
			return fmt.Errorf("hub_variant_specification.front_hub cannot contain rear drive fields")
		}
		return nil
	}
	switch configuration.DriveInterface {
	case "freehub":
		if configuration.FreehubBody == "" || len(configuration.FreehubBody) > 120 {
			return fmt.Errorf("hub_variant_specification.rear_hub.freehub_body is required for freehub drive interface")
		}
	case "freewheel", "fixed", "single_speed", "internal_gear", "other":
		if configuration.FreehubBody != "" {
			return fmt.Errorf("hub_variant_specification.rear_hub.freehub_body is only valid with freehub drive interface")
		}
	default:
		return fmt.Errorf("hub_variant_specification.rear_hub.drive_interface is unsupported")
	}
	return nil
}

func isFiniteHubMeasurement(value float64) bool {
	return value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}
