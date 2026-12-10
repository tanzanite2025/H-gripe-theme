package repository

import (
	"encoding/json"
	"fmt"

	"commerce-platform/internal/domain/product"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func reloadCarbonSpokeTranslationSpecificationUnderSourceLock(tx *gorm.DB, target *product.Product) error {
	if target.ParentID == nil || *target.ParentID == 0 {
		return fmt.Errorf("carbon spoke translation requires a source product")
	}
	var source product.Product
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Select("carbon_spoke_specification").
		Where("id = ? AND product_type = ? AND (parent_id IS NULL OR parent_id = 0)", *target.ParentID, product.ProductTypeCarbonSpoke).
		First(&source).Error; err != nil {
		return err
	}
	target.CarbonSpokeSpecification = source.CarbonSpokeSpecification
	return nil
}

func synchronizeTranslatedCarbonSpokeProductSpecificationsInTransaction(tx *gorm.DB, source *product.Product) error {
	if source.ProductType != product.ProductTypeCarbonSpoke || !source.CarbonSpokeSpecificationDirty {
		return nil
	}
	encodedSpecification, err := json.Marshal(source.CarbonSpokeSpecification)
	if err != nil {
		return err
	}
	return tx.Model(&product.Product{}).
		Where("parent_id = ? AND product_type = ?", source.ID, product.ProductTypeCarbonSpoke).
		Update("carbon_spoke_specification", string(encodedSpecification)).Error
}
