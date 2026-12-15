package repository

import (
	"strings"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	"commerce-platform/internal/domain/product"

	"gorm.io/gorm"
)

func salesVariantAxleInterfaceCatalogFilterSQL(alias string, filters map[string][]string, dialect string) (string, []interface{}) {
	conditions := []string{}
	arguments := []interface{}{}
	for _, position := range []string{"front", "rear"} {
		values := normalizeSpecFilterValues(filters[position+"_axle"])
		if len(values) == 0 {
			continue
		}
		hubConfiguration := "COALESCE((SELECT axle_master.hub_variant_specification FROM product_variants axle_master WHERE axle_master.id=" + alias + ".master_variant_id AND axle_master.deleted_at IS NULL), " + alias + ".hub_variant_specification)"
		wheelsetConfiguration := "COALESCE((SELECT axle_master.wheelset_variant_specification FROM product_variants axle_master WHERE axle_master.id=" + alias + ".master_variant_id AND axle_master.deleted_at IS NULL), " + alias + ".wheelset_variant_specification)"
		codesTable := "jsonb_array_elements_text(COALESCE(" + hubConfiguration + "->'" + position + "_hub'->'axle_interface_standard_codes', " + wheelsetConfiguration + "->'" + position + "_wheel'->'axle_interface_standard_codes')) code(value)"
		verifiedFields := `evidence.reviewed_fields @> '["position","axle_type","hub_over_locknut_dimension_mm","dropout_interface_diameter_mm"]'::jsonb`
		if dialect != "postgres" {
			codesTable = "json_each(COALESCE(json_extract(" + hubConfiguration + ", '$." + position + "_hub.axle_interface_standard_codes'), json_extract(" + wheelsetConfiguration + ", '$." + position + "_wheel.axle_interface_standard_codes'))) code"
			verifiedFields = `(SELECT count(DISTINCT value) FROM json_each(evidence.reviewed_fields) WHERE value IN ('position','axle_type','hub_over_locknut_dimension_mm','dropout_interface_diameter_mm'))=4`
		}
		conditions = append(conditions, `EXISTS (SELECT 1 FROM `+codesTable+`
JOIN bicycle_axle_interface_standards catalog_standard ON catalog_standard.standard_code=code.value
WHERE code.value IN ? AND catalog_standard.position=? AND catalog_standard.lifecycle_status IN ('active','retired')
AND catalog_standard.dropout_interface_diameter_mm IS NOT NULL
AND EXISTS (SELECT 1 FROM bicycle_axle_interface_standard_sources evidence WHERE evidence.standard_id=catalog_standard.id
AND evidence.review_status='verified' AND evidence.verified_at IS NOT NULL AND evidence.verified_by_user_id IS NOT NULL AND `+verifiedFields+`))`)
		arguments = append(arguments, values, position)
	}
	if len(conditions) == 0 {
		return "", nil
	}
	return "(" + strings.Join(conditions, " AND ") + ")", arguments
}

func salesVariantIsPurchasableSQL(alias string) string {
	return "(COALESCE((SELECT inventory_owner.stock FROM product_variants inventory_owner WHERE inventory_owner.id=" + alias + ".master_variant_id AND inventory_owner.deleted_at IS NULL), " + alias + ".stock)>0 OR EXISTS (SELECT 1 FROM products fulfillment_owner WHERE fulfillment_owner.id=" + alias + ".product_id AND fulfillment_owner.fulfillment_mode='made_to_order'))"
}

func preloadSalesVariantsMatchingAxleInterfaceCatalogFilters(query *gorm.DB, filters map[string][]string, dialect string, purchasableOnly ...bool) *gorm.DB {
	condition, arguments := salesVariantAxleInterfaceCatalogFilterSQL("product_variants", filters, dialect)
	if condition == "" {
		return query
	}
	return query.Preload("Variants", func(variants *gorm.DB) *gorm.DB {
		if len(purchasableOnly) > 0 && purchasableOnly[0] {
			variants = variants.Where(salesVariantIsPurchasableSQL("product_variants"))
		}
		return orderProductVariants(variants.Where("product_variants.is_active = TRUE").Where(condition, arguments...))
	})
}

func (repository *ProductRepository) addSalesVariantAxleInterfaceCatalogFilterValues(productIDs []uint, valuesBySlug map[string]map[string]struct{}) error {
	if len(productIDs) == 0 || (valuesBySlug["front_axle"] == nil && valuesBySlug["rear_axle"] == nil) {
		return nil
	}
	var variants []product.ProductVariant
	if err := repository.db.Where("product_id IN ? AND is_active = TRUE AND (hub_variant_specification IS NOT NULL OR wheelset_variant_specification IS NOT NULL)", productIDs).Find(&variants).Error; err != nil {
		return err
	}
	referencedCodes := map[string]map[string]bool{"front": {}, "rear": {}}
	allCodes := []string{}
	for _, variant := range variants {
		for position, codes := range product.SalesVariantAxleInterfaceStandardCodes(variant) {
			for _, code := range codes {
				referencedCodes[position][code] = true
				allCodes = append(allCodes, code)
			}
		}
	}
	if len(allCodes) == 0 {
		return nil
	}
	var standards []axleinterfacecatalog.BicycleAxleInterfaceStandard
	if err := repository.db.Preload("Sources").Where("standard_code IN ? AND lifecycle_status IN ?", allCodes, []string{"active", "retired"}).Find(&standards).Error; err != nil {
		return err
	}
	for _, standard := range standards {
		position := string(standard.Position)
		values := valuesBySlug[position+"_axle"]
		if values == nil || !referencedCodes[position][standard.StandardCode] || standard.DropoutInterfaceDiameterMM == nil {
			continue
		}
		for _, source := range standard.Sources {
			if source.ReviewStatus == axleinterfacecatalog.SourceReviewStatusVerified && source.Validate() == nil && source.CoversAllInterfaceFields() {
				values[standard.StandardCode] = struct{}{}
				break
			}
		}
	}
	return nil
}

func (repository *ProductRepository) addVerifiedAxleInterfaceCatalogFilterValues(valuesBySlug map[string]map[string]struct{}) error {
	positions := make([]string, 0, 2)
	for _, position := range []string{"front", "rear"} {
		if valuesBySlug[position+"_axle"] != nil {
			positions = append(positions, position)
		}
	}
	if len(positions) == 0 {
		return nil
	}

	var standards []axleinterfacecatalog.BicycleAxleInterfaceStandard
	if err := repository.db.
		Preload("Sources").
		Where("position IN ?", positions).
		Where("lifecycle_status IN ?", []string{"active", "retired"}).
		Where("dropout_interface_diameter_mm IS NOT NULL").
		Order("sort_order ASC").
		Order("position ASC").
		Order("standard_code ASC").
		Find(&standards).Error; err != nil {
		return err
	}

	for _, standard := range standards {
		if standard.Validate() != nil {
			continue
		}
		values := valuesBySlug[string(standard.Position)+"_axle"]
		for _, source := range standard.Sources {
			if source.ReviewStatus == axleinterfacecatalog.SourceReviewStatusVerified &&
				source.Validate() == nil && source.CoversAllInterfaceFields() {
				values[standard.StandardCode] = struct{}{}
				break
			}
		}
	}
	return nil
}
