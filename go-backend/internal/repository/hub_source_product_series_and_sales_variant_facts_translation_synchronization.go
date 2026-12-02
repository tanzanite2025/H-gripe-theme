package repository

import (
	"encoding/json"
	"fmt"

	"commerce-platform/internal/domain/product"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func synchronizeTranslatedHubSeriesAndSalesVariantFactsInTransaction(transaction *gorm.DB, source *product.Product, replaceSalesVariants bool) error {
	if source.ProductType != product.ProductTypeHub || source.ParentID != nil {
		return nil
	}
	if source.HubSpecificationDirty {
		encoded, err := json.Marshal(source.HubSpecification)
		if err != nil {
			return err
		}
		if err := transaction.Model(&product.Product{}).Where("parent_id = ? AND product_type = ?", source.ID, product.ProductTypeHub).Update("hub_specification", string(encoded)).Error; err != nil {
			return err
		}
	}
	if !replaceSalesVariants {
		return nil
	}
	var sourceVariants []product.ProductVariant
	if err := transaction.Where("product_id = ?", source.ID).Find(&sourceVariants).Error; err != nil {
		return err
	}
	for _, variant := range sourceVariants {
		encoded, err := json.Marshal(variant.HubVariantSpecification)
		if err != nil {
			return err
		}
		if err := transaction.Model(&product.ProductVariant{}).Where("master_variant_id = ?", variant.ID).Updates(map[string]interface{}{
			"hub_variant_specification": string(encoded), "manufacturer_product_identifier": variant.ManufacturerProductIdentifier, "standard_product_identifier": variant.StandardProductIdentifier,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

func reloadHubTranslationSourceSeriesAndSalesVariantFactsUnderRootLock(transaction *gorm.DB, source, target *product.Product) (*product.Product, error) {
	if target.ParentID == nil || *target.ParentID == 0 || source.ProductType != product.ProductTypeHub {
		return nil, fmt.Errorf("hub translation requires a canonical hub source product")
	}
	rootID := *target.ParentID
	var root product.Product
	if err := transaction.Clauses(clause.Locking{Strength: "UPDATE"}).
		Select("id", "hub_specification").
		Where("id = ? AND product_type = ? AND (parent_id IS NULL OR parent_id = 0)", rootID, product.ProductTypeHub).
		First(&root).Error; err != nil {
		return nil, err
	}
	if source.ID != rootID {
		var currentSource product.Product
		if err := transaction.Select("id").Where("id = ? AND parent_id = ? AND product_type = ?", source.ID, rootID, product.ProductTypeHub).First(&currentSource).Error; err != nil {
			return nil, err
		}
	}
	if err := product.ValidateHubSpecification(root.HubSpecification); err != nil {
		return nil, err
	}

	// Source updates acquire the same root lock before writing shared facts.
	// Reload rows here so a translation never persists an earlier API snapshot.
	refreshedSource := *source
	refreshedSource.HubSpecification = root.HubSpecification
	if err := transaction.Where("product_id = ?", source.ID).Order("sort_order ASC, id ASC").Find(&refreshedSource.Variants).Error; err != nil {
		return nil, err
	}
	for _, variant := range refreshedSource.Variants {
		if err := product.ValidateHubVariantSpecification(root.HubSpecification, variant.HubVariantSpecification); err != nil {
			return nil, err
		}
	}
	target.HubSpecification = root.HubSpecification
	return &refreshedSource, nil
}
