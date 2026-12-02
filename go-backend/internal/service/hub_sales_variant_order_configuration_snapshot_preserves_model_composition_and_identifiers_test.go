package service

import (
	"encoding/json"
	"testing"

	"commerce-platform/internal/domain/product"
	"github.com/stretchr/testify/require"
)

func TestHubSalesVariantOrderSnapshotPreservesCompositionModelIdentifiersAndCatalogFacts(t *testing.T) {
	item := &product.Product{ID: 12, ProductType: product.ProductTypeHub, HubSpecification: &product.HubSpecification{SchemaVersion: 2, SeriesName: "Example Series"}}
	variant := &product.ProductVariant{ID: 42, ProductID: 12, Currency: "USD", ManufacturerProductIdentifier: "FACTORY-FRONT", StandardProductIdentifier: "4006381333931", HubVariantSpecification: &product.HubVariantSpecification{SchemaVersion: 3, SalesUnit: product.HubSalesUnitFrontHub, Model: "Front model", RidingUses: []string{"road"}, FrontHub: &product.HubVariantPositionConfiguration{AxleInterfaceStandardCodes: []string{"front_ta_12x100"}, BrakeInterface: "center_lock", SpokeHoleCount: 24, SpokeHeadStyle: "j_bend"}}, AxleInterfaceStandards: []product.SalesVariantAxleInterfaceStandardReference{{StandardCode: "front_ta_12x100", DisplayName: "Front 12x100", Position: "front", HubOverLocknutDimensionMM: 100}}}
	configuration, err := ResolveProductConfiguration(item, variant, nil)
	require.NoError(t, err)
	encoded, err := json.Marshal(configuration.Snapshot)
	require.NoError(t, err)
	variant.ManufacturerProductIdentifier = "UPDATED-CATALOG-MPN"
	variant.HubVariantSpecification.Model = "Updated catalog model"
	variant.AxleInterfaceStandards[0].DisplayName = "Updated catalog label"
	var recorded ProductConfigurationSnapshot
	require.NoError(t, json.Unmarshal(encoded, &recorded))
	require.Equal(t, product.HubSalesUnitFrontHub, recorded.HubVariantSpecification.SalesUnit)
	require.Nil(t, recorded.HubVariantSpecification.RearHub)
	require.Equal(t, "Front model", recorded.HubVariantSpecification.Model)
	require.Equal(t, "FACTORY-FRONT", recorded.ManufacturerProductIdentifier)
	require.Equal(t, "4006381333931", recorded.StandardProductIdentifier)
	require.Equal(t, "Front 12x100", recorded.AxleInterfaceStandards[0].DisplayName)
	require.Empty(t, configuration.InventoryAllocations)
}
