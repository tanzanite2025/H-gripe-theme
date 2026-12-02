package localbackup

import (
	"commerce-platform/internal/domain/product"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

func captureProductCatalogSalesVariantAxleStandardDependencies(ctx context.Context, tx *sql.Tx, snapshot *productCatalogModuleSnapshot, dependencies map[string]productCatalogExternalDependency) error {
	products := map[uint]product.Product{}
	for _, row := range snapshot.Tables["products"].Rows {
		var item product.Product
		if err := json.Unmarshal(row, &item); err != nil {
			return fmt.Errorf("invalid product specification in backup: %w", err)
		}
		products[item.ID] = item
	}
	for _, row := range snapshot.Tables["product_variants"].Rows {
		var variant product.ProductVariant
		if err := json.Unmarshal(row, &variant); err != nil {
			return fmt.Errorf("invalid SKU axle catalog reference data: %w", err)
		}
		owner := products[variant.ProductID]
		if owner.ProductType == product.ProductTypeHub || variant.HubVariantSpecification != nil {
			if owner.ProductType != product.ProductTypeHub {
				return fmt.Errorf("backup hub SKU does not belong to a hub product")
			}
			if err := product.ValidateHubVariantSpecification(owner.HubSpecification, variant.HubVariantSpecification); err != nil {
				return err
			}
			if err := product.NormalizeAndValidateHubSalesVariantIdentifiers(&variant); err != nil {
				return err
			}
		}
		if owner.ProductType == product.ProductTypeWheelset || variant.WheelsetVariantSpecification != nil {
			if owner.ProductType != product.ProductTypeWheelset {
				return fmt.Errorf("backup wheelset SKU does not belong to a wheelset product")
			}
			if err := product.ValidateWheelsetVariantSpecification(variant.WheelsetVariantSpecification); err != nil {
				return err
			}
		}
		for position, codes := range product.SalesVariantAxleInterfaceStandardCodes(variant) {
			if err := product.ValidateProductAxleInterfaceStandardCodes(codes); err != nil {
				return err
			}
			for _, code := range codes {
				identity := "bicycle_axle_interface_standards/standard_code/" + code
				var actualPosition, status, facts string
				var verified bool
				err := tx.QueryRowContext(ctx, `SELECT standard.position, standard.lifecycle_status,
jsonb_build_object('standard',to_jsonb(standard),'sources',COALESCE((SELECT jsonb_agg(to_jsonb(source) ORDER BY source.id) FROM bicycle_axle_interface_standard_sources source WHERE source.standard_id=standard.id),'[]'::jsonb))::text,
standard.dropout_interface_diameter_mm IS NOT NULL AND EXISTS (SELECT 1 FROM bicycle_axle_interface_standard_sources source WHERE source.standard_id=standard.id AND source.review_status='verified' AND source.verified_at IS NOT NULL AND source.verified_by_user_id IS NOT NULL AND source.reviewed_fields @> '["position","axle_type","hub_over_locknut_dimension_mm","dropout_interface_diameter_mm"]'::jsonb)
FROM bicycle_axle_interface_standards standard WHERE standard.standard_code=$1`, code).Scan(&actualPosition, &status, &facts, &verified)
				if err != nil {
					return fmt.Errorf("SKU axle catalog dependency %q is missing: %w", code, err)
				}
				if actualPosition != position || (status != "active" && status != "retired") || !verified {
					return fmt.Errorf("SKU axle catalog dependency %q has an invalid position, lifecycle or evidence", code)
				}
				dependencies[identity] = productCatalogExternalDependency{Table: "bicycle_axle_interface_standards", Column: "standard_code", Value: code, RowSHA256: businessModuleRecoveryBytesSHA256([]byte(facts))}
			}
		}
	}
	return nil
}
