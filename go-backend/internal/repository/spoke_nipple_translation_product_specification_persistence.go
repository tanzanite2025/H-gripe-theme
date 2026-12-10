package repository

import (
	"encoding/json"

	"commerce-platform/internal/domain/product"

	"gorm.io/gorm"
)

func synchronizeTranslatedSpokeNippleProductSpecificationsInTransaction(tx *gorm.DB, source *product.Product) error {
	if tx == nil || source == nil || source.ProductType != product.ProductTypeSpokeNipple || !source.SpokeNippleSpecificationDirty || source.ParentID != nil {
		return nil
	}
	encodedSpecification, err := json.Marshal(source.SpokeNippleSpecification)
	if err != nil {
		return err
	}
	return tx.Model(&product.Product{}).
		Where("parent_id = ? AND product_type = ?", source.ID, product.ProductTypeSpokeNipple).
		Update("spoke_nipple_specification", string(encodedSpecification)).Error
}
