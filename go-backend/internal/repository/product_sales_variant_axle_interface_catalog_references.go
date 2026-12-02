package repository

import (
	"encoding/json"
	"fmt"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	"commerce-platform/internal/domain/product"
)

func (repository *ProductRepository) FindProductIDsReferencingAxleInterfaceStandardCode(code string) ([]uint, error) {
	encodedCode, err := json.Marshal(code)
	if err != nil {
		return nil, err
	}
	ids := []uint{}
	err = repository.db.Model(&product.ProductVariant{}).Distinct("product_id").Where("CAST(hub_variant_specification AS TEXT) LIKE ? OR CAST(wheelset_variant_specification AS TEXT) LIKE ?", "%"+string(encodedCode)+"%", "%"+string(encodedCode)+"%").Pluck("product_id", &ids).Error
	return ids, err
}

func (repository *ProductRepository) ValidateSalesVariantAxleInterfaceStandardCodes(codes, previousCodes []string, position string) error {
	if err := product.ValidateProductAxleInterfaceStandardCodes(codes); err != nil {
		return err
	}
	standards := []axleinterfacecatalog.BicycleAxleInterfaceStandard{}
	if err := repository.db.Preload("Sources").Where("standard_code IN ?", codes).Find(&standards).Error; err != nil {
		return err
	}
	byCode := make(map[string]axleinterfacecatalog.BicycleAxleInterfaceStandard, len(standards))
	for _, standard := range standards {
		byCode[standard.StandardCode] = standard
	}
	previous := make(map[string]bool, len(previousCodes))
	for _, code := range previousCodes {
		previous[code] = true
	}
	for _, code := range codes {
		standard, exists := byCode[code]
		if !exists || string(standard.Position) != position {
			return fmt.Errorf("axle standard %q is unknown or belongs to another position", code)
		}
		if standard.LifecycleStatus != axleinterfacecatalog.LifecycleStatusActive && !(previous[code] && standard.LifecycleStatus == axleinterfacecatalog.LifecycleStatusRetired) {
			return fmt.Errorf("axle standard %q is not available for this SKU", code)
		}
		verified := false
		for _, source := range standard.Sources {
			if source.ReviewStatus == axleinterfacecatalog.SourceReviewStatusVerified && source.Validate() == nil && source.CoversAllInterfaceFields() {
				verified = true
			}
		}
		if !verified || standard.DropoutInterfaceDiameterMM == nil {
			return fmt.Errorf("axle standard %q has no complete verified evidence", code)
		}
	}
	return nil
}

func (repository *ProductRepository) attachSalesVariantAxleInterfaceCatalogReferences(products []product.Product) error {
	codes := []string{}
	for _, item := range products {
		for _, variant := range item.Variants {
			for _, positionCodes := range product.SalesVariantAxleInterfaceStandardCodes(variant) {
				codes = append(codes, positionCodes...)
			}
		}
	}
	if len(codes) == 0 {
		return nil
	}
	standards := []axleinterfacecatalog.BicycleAxleInterfaceStandard{}
	if err := repository.db.Where("standard_code IN ?", codes).Order("sort_order, standard_code").Find(&standards).Error; err != nil {
		return err
	}
	byCode := map[string]axleinterfacecatalog.BicycleAxleInterfaceStandard{}
	for _, standard := range standards {
		byCode[standard.StandardCode] = standard
	}
	for index := range products {
		for variantIndex := range products[index].Variants {
			variant := &products[index].Variants[variantIndex]
			variant.AxleInterfaceStandards = []product.SalesVariantAxleInterfaceStandardReference{}
			for _, position := range []string{"front", "rear"} {
				for _, code := range product.SalesVariantAxleInterfaceStandardCodes(*variant)[position] {
					if standard, exists := byCode[code]; exists && string(standard.Position) == position {
						variant.AxleInterfaceStandards = append(variant.AxleInterfaceStandards, product.SalesVariantAxleInterfaceStandardReference{StandardCode: standard.StandardCode, DisplayName: standard.DisplayName, Position: string(standard.Position), AxleType: string(standard.AxleType), HubOverLocknutDimensionMM: standard.HubOverLocknutDimensionMM, DropoutInterfaceDiameterMM: standard.DropoutInterfaceDiameterMM, LifecycleStatus: string(standard.LifecycleStatus)})
					}
				}
			}
		}
	}
	return nil
}
