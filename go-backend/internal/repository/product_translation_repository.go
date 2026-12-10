package repository

import (
	"context"
	"fmt"
	"strings"

	"commerce-platform/internal/domain/product"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type productTranslationRouteRecord struct {
	ID       uint
	ParentID *uint
	Locale   string
	Slug     string
}

type productTranslationGroupRecord struct {
	ID       uint
	ParentID *uint
	Locale   string
	Name     string
	Slug     string
	SKU      string
	Status   string
}

func (r *ProductRepository) FindTranslationParent(id uint) (*product.Product, error) {
	var parent product.Product
	if err := r.db.
		Select("id, parent_id, locale, slug").
		Where("id = ?", id).
		First(&parent).Error; err != nil {
		return nil, err
	}
	return &parent, nil
}

func (r *ProductRepository) TranslationLocaleExists(parentID uint, locale string, excludeID uint) (bool, error) {
	query := r.db.Model(&product.Product{}).
		Where("parent_id = ? AND locale = ?", parentID, locale)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ProductRepository) ProductSlugExists(slug, locale string) (bool, error) {
	var count int64
	if err := r.db.Model(&product.Product{}).
		Where("slug = ? AND locale = ?", slug, locale).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ProductRepository) FindTranslationGroupMembers(rootIDs []uint) (map[uint][]product.ProductTranslation, error) {
	result := make(map[uint][]product.ProductTranslation)
	if len(rootIDs) == 0 {
		return result, nil
	}

	var records []productTranslationGroupRecord
	if err := r.db.Model(&product.Product{}).
		Select(`
			products.id,
			products.parent_id,
			products.locale,
			products.name,
			products.slug,
			COALESCE((
				SELECT pv.sku
				FROM product_variants pv
				WHERE pv.product_id = products.id
				  AND pv.deleted_at IS NULL
				ORDER BY pv.is_default DESC, pv.sort_order ASC, pv.id ASC
				LIMIT 1
			), '') AS sku,
			products.status`).
		Where("id IN ? OR parent_id IN ?", rootIDs, rootIDs).
		Order("locale ASC, id ASC").
		Find(&records).Error; err != nil {
		return nil, err
	}

	for _, record := range records {
		rootID := record.ID
		isRoot := record.ParentID == nil || *record.ParentID == 0
		if !isRoot {
			rootID = *record.ParentID
		}

		result[rootID] = append(result[rootID], product.ProductTranslation{
			ID:       record.ID,
			ParentID: record.ParentID,
			Locale:   strings.TrimSpace(record.Locale),
			Name:     strings.TrimSpace(record.Name),
			Slug:     strings.TrimSpace(record.Slug),
			SKU:      strings.TrimSpace(record.SKU),
			Status:   strings.TrimSpace(record.Status),
			IsRoot:   isRoot,
		})
	}

	return result, nil
}

func (r *ProductRepository) CreateTranslatedCopy(source, target *product.Product, variantSKUs map[uint]string) error {
	if source == nil || target == nil {
		return fmt.Errorf("source and target products are required")
	}

	return r.db.Transaction(func(tx *gorm.DB) error {
		sourceForCopy := source
		if target.ProductType == product.ProductTypeHub {
			var err error
			sourceForCopy, err = reloadHubTranslationSourceSeriesAndSalesVariantFactsUnderRootLock(tx, source, target)
			if err != nil {
				return err
			}
		}

		if target.ProductType == product.ProductTypeSpoke {
			if target.ParentID == nil || *target.ParentID == 0 {
				return fmt.Errorf("spoke translation requires a source product")
			}
			var canonicalSource product.Product
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Select("spoke_specification").
				Where("id = ? AND product_type = ? AND (parent_id IS NULL OR parent_id = 0)", *target.ParentID, product.ProductTypeSpoke).
				First(&canonicalSource).Error; err != nil {
				return err
			}
			// A translation may have loaded its source before a concurrent fact
			// update. Persist only the value observed while holding the root lock.
			target.SpokeSpecification = canonicalSource.SpokeSpecification
		}
		if target.ProductType == product.ProductTypeCarbonSpoke {
			if err := reloadCarbonSpokeTranslationSpecificationUnderSourceLock(tx, target); err != nil {
				return err
			}
		}
		if target.ProductType == product.ProductTypeSpokeNipple {
			if target.ParentID == nil || *target.ParentID == 0 {
				return fmt.Errorf("spoke nipple translation requires a source product")
			}
			var canonicalSource product.Product
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Select("spoke_nipple_specification").
				Where("id = ? AND product_type = ? AND (parent_id IS NULL OR parent_id = 0)", *target.ParentID, product.ProductTypeSpokeNipple).
				First(&canonicalSource).Error; err != nil {
				return err
			}
			target.SpokeNippleSpecification = canonicalSource.SpokeNippleSpecification
		}

		// A translation creates new placements and must revalidate the current
		// asset lifecycle, rather than trusting a previously loaded source copy.
		if err := r.validateAndCanonicalizeCombinedProductMediaBindings(tx, target, &product.Product{}, sourceForCopy.Media, true, sourceForCopy.VariantOptionValues, true); err != nil {
			return err
		}
		variants := make([]product.ProductVariant, 0, len(sourceForCopy.Variants))
		for _, sourceVariant := range sourceForCopy.Variants {
			sku := strings.TrimSpace(variantSKUs[sourceVariant.ID])
			if sku == "" {
				return fmt.Errorf("missing translated SKU for variant %d", sourceVariant.ID)
			}

			clonedVariant := sourceVariant
			clonedVariant.ID = 0
			clonedVariant.ProductID = 0
			clonedVariant.DeletedAt = gorm.DeletedAt{}
			clonedVariant.DisplayPriceData = nil
			clonedVariant.DisplayPriceSnapshot = nil
			clonedVariant.SKU = sku
			// A translated variant is a localized presentation of the source
			// variant. Inventory remains owned by the root variant.
			masterVariantID := sourceVariant.ID
			if sourceVariant.MasterVariantID != nil && *sourceVariant.MasterVariantID > 0 {
				masterVariantID = *sourceVariant.MasterVariantID
			}
			clonedVariant.MasterVariantID = &masterVariantID
			variants = append(variants, clonedVariant)
		}

		if err := tx.Omit("Media", "VariantOptionValues").Create(target).Error; err != nil {
			return err
		}

		if len(sourceForCopy.SpecValues) > 0 {
			specValues := make([]product.ProductSpecValue, 0, len(sourceForCopy.SpecValues))
			for _, sourceSpec := range sourceForCopy.SpecValues {
				clonedSpec := sourceSpec
				clonedSpec.ID = 0
				clonedSpec.ProductID = target.ID
				clonedSpec.SpecDefinition = nil
				specValues = append(specValues, clonedSpec)
			}
			if err := tx.Create(&specValues).Error; err != nil {
				return err
			}
		}

		optionValueIDs := make(map[uint]uint, len(sourceForCopy.VariantOptionValues))
		if len(sourceForCopy.VariantOptionValues) > 0 {
			optionValues := make([]product.ProductVariantOptionValue, 0, len(sourceForCopy.VariantOptionValues))
			for _, sourceOptionValue := range sourceForCopy.VariantOptionValues {
				clonedOptionValue := sourceOptionValue
				clonedOptionValue.ID = 0
				clonedOptionValue.ProductID = target.ID
				clonedOptionValue.CustomOptionPolicy = nil
				optionValues = append(optionValues, clonedOptionValue)
			}
			if err := tx.Create(&optionValues).Error; err != nil {
				return err
			}
			for index, sourceOptionValue := range sourceForCopy.VariantOptionValues {
				optionValueIDs[sourceOptionValue.ID] = optionValues[index].ID
				if sourceOptionValue.CustomOptionPolicy == nil {
					continue
				}
				policy := *sourceOptionValue.CustomOptionPolicy
				policy.ID = 0
				policy.ProductVariantOptionValueID = optionValues[index].ID
				if err := tx.Create(&policy).Error; err != nil {
					return err
				}
			}
		}

		variantIDs := make(map[uint]uint, len(sourceForCopy.Variants))
		if len(variants) > 0 {
			for index := range variants {
				variants[index].ProductID = target.ID
				variants[index].Stock = 0
			}
			if err := tx.Omit("DisplayPriceData").Create(&variants).Error; err != nil {
				return err
			}
			for index, sourceVariant := range sourceForCopy.Variants {
				variantIDs[sourceVariant.ID] = variants[index].ID
			}
		}

		// Copy the canonical selections and map SKU ownership to the new rows.
		// This does not inspect carrier routes or reinterpret shipping prices.
		var sourceBindings []product.ProductShippingTemplateBinding
		if err := tx.Where("product_id = ?", sourceForCopy.ID).Find(&sourceBindings).Error; err != nil {
			return err
		}
		copiedBindings := make([]product.ProductShippingTemplateBinding, 0, len(sourceBindings))
		for _, binding := range sourceBindings {
			binding.ID = 0
			binding.ProductID = target.ID
			translatedVariantID, exists := variantIDs[binding.VariantID]
			if !exists {
				continue
			}
			binding.VariantID = translatedVariantID
			copiedBindings = append(copiedBindings, binding)
		}
		if len(copiedBindings) > 0 {
			if err := tx.Create(&copiedBindings).Error; err != nil {
				return err
			}
		}

		if len(sourceForCopy.Media) > 0 {
			mediaItems := make([]product.ProductMedia, 0, len(sourceForCopy.Media))
			for _, sourceMedia := range sourceForCopy.Media {
				clonedMedia := sourceMedia
				clonedMedia.ID = 0
				clonedMedia.ProductID = target.ID
				clonedMedia.DeletedAt = gorm.DeletedAt{}

				if sourceMedia.VariantID != nil {
					if translatedVariantID, ok := variantIDs[*sourceMedia.VariantID]; ok {
						clonedMedia.VariantID = &translatedVariantID
					} else {
						clonedMedia.VariantID = nil
					}
				}
				if sourceMedia.VariantOptionValueID != nil {
					if translatedOptionValueID, ok := optionValueIDs[*sourceMedia.VariantOptionValueID]; ok {
						clonedMedia.VariantOptionValueID = &translatedOptionValueID
					} else {
						clonedMedia.VariantOptionValueID = nil
					}
				}
				mediaItems = append(mediaItems, clonedMedia)
			}

			if err := ensureProductMediaReferencesBelongToProduct(tx, target.ID, mediaItems); err != nil {
				return err
			}
			if err := tx.Create(&mediaItems).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// FindPublicTranslationRoutes returns active localized routes in the current
// product's translation group. Product translations are direct children of a
// root product; the service layer must enforce that relationship for writes.
func (r *ProductRepository) FindPublicTranslationRoutes(productID uint) ([]product.ProductTranslationRoute, error) {
	return r.FindPublicTranslationRoutesContext(context.Background(), productID)
}

func (r *ProductRepository) FindPublicTranslationRoutesContext(ctx context.Context, productID uint) ([]product.ProductTranslationRoute, error) {
	var current productTranslationRouteRecord
	if err := r.db.WithContext(ctx).Model(&product.Product{}).
		Select("id, parent_id").
		Where("id = ?", productID).
		First(&current).Error; err != nil {
		return nil, err
	}

	rootID := current.ID
	if current.ParentID != nil && *current.ParentID > 0 {
		rootID = *current.ParentID
	}

	var records []productTranslationRouteRecord
	if err := r.db.WithContext(ctx).Model(&product.Product{}).
		Select("id, locale, slug").
		Where("status = ?", "active").
		Where("(id = ? OR parent_id = ?)", rootID, rootID).
		Order("id ASC").
		Find(&records).Error; err != nil {
		return nil, err
	}

	routes := make([]product.ProductTranslationRoute, 0, len(records))
	seenLocales := make(map[string]struct{}, len(records))
	for _, record := range records {
		locale := strings.TrimSpace(record.Locale)
		slug := strings.TrimSpace(record.Slug)
		if locale == "" || slug == "" {
			continue
		}
		if _, exists := seenLocales[locale]; exists {
			continue
		}
		seenLocales[locale] = struct{}{}
		routes = append(routes, product.ProductTranslationRoute{
			Locale: locale,
			Slug:   slug,
		})
	}

	return routes, nil
}
