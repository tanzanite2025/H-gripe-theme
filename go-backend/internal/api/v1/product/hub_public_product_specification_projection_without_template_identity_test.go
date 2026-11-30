package product

import (
	"encoding/json"
	"testing"

	productdomain "commerce-platform/internal/domain/product"

	"github.com/stretchr/testify/require"
)

func TestHubPublicResponseIncludesIndependentProductAndSKUFacts(t *testing.T) {
	model := &productdomain.HubSpecification{
		SchemaVersion: 1,
		SalesUnit:     productdomain.HubSalesUnitFrontHub,
		Model:         "Dynamo H1",
		RidingUses:    []string{"road", "gravel"},
		FrontHub: &productdomain.HubProductPositionFacts{
			Material:    "Aluminum",
			BearingType: "Sealed cartridge",
			SpokeFlangeGeometry: &productdomain.HubSpokeFlangeGeometry{
				LeftFlangeDistanceFromCenterMM:  hubPublicMeasurementPointer(32),
				RightFlangeDistanceFromCenterMM: hubPublicMeasurementPointer(34),
				LeftFlangePCDMM:                 hubPublicMeasurementPointer(40),
				RightFlangePCDMM:                hubPublicMeasurementPointer(44),
			},
		},
	}
	variantSpecification := &productdomain.HubVariantSpecification{FrontHub: &productdomain.HubVariantPositionConfiguration{
		AxleType: "thru_axle", AxleStandard: "12x100 mm", AxleSpacingMM: 100,
		BrakeInterface: "center_lock", SpokeHoleCount: 24, SpokeHeadStyle: "j_bend",
	}}
	item := productdomain.Product{
		ProductType:                  productdomain.ProductTypeHub,
		HubSpecification:             model,
		ProductSpecificationTemplate: &productdomain.ProductSpecificationTemplate{Slug: "retired-hub-template"},
		SpecValues: []productdomain.ProductSpecValue{{Value: "legacy value", SpecDefinition: &productdomain.SpecDefinition{
			Name: "Legacy value", Slug: "legacy-value", IsVisible: true,
		}}},
		Variants: []productdomain.ProductVariant{{
			ID: 7, SKU: "DYNAMO-H1-24H", Currency: "USD", PriceMinor: 18500,
			IsActive: true, IsDefault: true, HubVariantSpecification: variantSpecification,
		}},
	}

	response := PublicProductFromDomainWithLocale(item, "USD", "zh_cn")
	require.Equal(t, model, response.HubSpecification)
	require.Len(t, response.Variants, 1)
	require.Equal(t, variantSpecification, response.Variants[0].HubVariantSpecification)
	values := make(map[string]string, len(response.SpecValues))
	for _, row := range response.SpecValues {
		require.NotNil(t, row.Definition)
		require.NotEmpty(t, row.Definition.Slug)
		values[row.Definition.Slug] = row.Value
	}
	require.Equal(t, "Dynamo H1", values["model"])
	require.Equal(t, "单只前花鼓", values["sales_unit"])
	require.Equal(t, "公路骑行 / Gravel 碎石骑行", values["riding_uses"])
	require.Equal(t, "Aluminum", values["front_hub_material"])
	require.Equal(t, "Sealed cartridge", values["front_hub_bearing_type"])
	require.Contains(t, values["front_hub_spoke_flange_geometry"], "L PCD: 40 / R PCD: 44 mm")
	require.NotContains(t, values, "legacy-value")

	payload, err := json.Marshal(response)
	require.NoError(t, err)
	require.Contains(t, string(payload), `"hub_specification"`)
	require.Contains(t, string(payload), `"hub_variant_specification"`)
	require.NotContains(t, string(payload), "legacy value")
	require.NotContains(t, string(payload), `"stock"`)
	require.NotContains(t, string(payload), `"spec_definition_id"`)
}

func hubPublicMeasurementPointer(value float64) *float64 {
	return &value
}
