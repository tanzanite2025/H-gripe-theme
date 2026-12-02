package product

import (
	"encoding/json"
	"testing"

	productdomain "commerce-platform/internal/domain/product"

	"github.com/stretchr/testify/require"
)

func TestHubPublicResponseIncludesIndependentProductAndSKUFacts(t *testing.T) {
	model := &productdomain.HubSpecification{SchemaVersion: 2, SeriesName: "Dynamo Series"}
	variantSpecification := &productdomain.HubVariantSpecification{SchemaVersion: 3, SalesUnit: productdomain.HubSalesUnitFrontHub, Model: "Dynamo H1", RidingUses: []string{"road", "gravel"}, FrontHub: &productdomain.HubVariantPositionConfiguration{
		AxleInterfaceStandardCodes: []string{"front_ta_12x100"},
		BrakeInterface:             "center_lock", SpokeHoleCount: 24, SpokeHeadStyle: "j_bend",
	}}
	item := productdomain.Product{
		ProductType:                  productdomain.ProductTypeHub,
		HubSpecification:             model,
		ProductSpecificationTemplate: &productdomain.ProductSpecificationTemplate{Slug: "retired-hub-template"},
		SpecValues: []productdomain.ProductSpecValue{{Value: "legacy value", SpecDefinition: &productdomain.SpecDefinition{
			Name: "Legacy value", Slug: "legacy-value", IsVisible: true,
		}}},
		Variants: []productdomain.ProductVariant{{
			ManufacturerProductIdentifier: "FRONT-MPN", StandardProductIdentifier: "4006381333931",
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
	require.Equal(t, "Dynamo Series", values["series_name"])
	require.Len(t, values, 1)
	require.Equal(t, "FRONT-MPN", response.Variants[0].ManufacturerProductIdentifier)
	require.Equal(t, "4006381333931", response.Variants[0].StandardProductIdentifier)
	require.NotContains(t, values, "sales_unit")
	require.NotContains(t, values, "riding_uses")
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
