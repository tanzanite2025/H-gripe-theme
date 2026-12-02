package repository

import (
	"encoding/json"
	"fmt"

	"commerce-platform/internal/domain/order"
	"commerce-platform/internal/domain/product"
)

func readHubOrderSalesVariantDeclarationIdentifiersFromSnapshot(item order.OrderItem) (product.ProductVariant, error) {
	var snapshot struct {
		HubVariantSpecification       *product.HubVariantSpecification `json:"hub_variant_specification"`
		ManufacturerProductIdentifier string                           `json:"manufacturer_product_identifier"`
		StandardProductIdentifier     string                           `json:"standard_product_identifier"`
	}
	if err := json.Unmarshal(item.ConfigurationSnapshotData, &snapshot); err != nil || snapshot.HubVariantSpecification == nil {
		return product.ProductVariant{}, fmt.Errorf("hub order item %d requires its recorded SKU declaration identifier snapshot", item.ID)
	}
	return product.ProductVariant{ManufacturerProductIdentifier: snapshot.ManufacturerProductIdentifier, StandardProductIdentifier: snapshot.StandardProductIdentifier}, nil
}
