package repository

import (
	productdomain "commerce-platform/internal/domain/product"
	"commerce-platform/internal/domain/spoke"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

type SpokeRepository struct {
	db           *gorm.DB
	productBrand *ProductBrandRepository
}

func NewSpokeRepository(db *gorm.DB) *SpokeRepository {
	return &SpokeRepository{db: db}
}

func (r *SpokeRepository) ConfigureProductBrandRepository(productBrandRepository *ProductBrandRepository) {
	if r == nil {
		return
	}
	r.productBrand = productBrandRepository
}

func (r *SpokeRepository) UsesProductBrands() bool {
	return r != nil && r.productBrand != nil
}

func (r *SpokeRepository) ListProductBrands(includeDisabled bool) ([]productdomain.ProductBrand, error) {
	if r == nil || r.productBrand == nil {
		return nil, errors.New("product brand repository is unavailable")
	}
	return r.productBrand.List(includeDisabled)
}

func (r *SpokeRepository) GetCatalogExport() (spoke.ExportResponse, bool, error) {
	if r == nil || r.db == nil {
		return spoke.ExportResponse{}, false, errors.New("spoke repository is unavailable")
	}
	if !r.UsesProductBrands() {
		return spoke.ExportResponse{}, false, errors.New("product brand repository is unavailable")
	}

	var rimBrandCount int64
	if err := r.db.Model(&spoke.CatalogRimBrand{}).Where("product_brand_id IS NOT NULL").Count(&rimBrandCount).Error; err != nil {
		return spoke.ExportResponse{}, false, err
	}
	var presetCount int64
	if err := r.db.Model(&spoke.CatalogBuildPreset{}).Count(&presetCount).Error; err != nil {
		return spoke.ExportResponse{}, false, err
	}

	var hubBrandCount int64
	if err := r.db.Model(&spoke.CatalogHubBrand{}).Count(&hubBrandCount).Error; err != nil {
		return spoke.ExportResponse{}, false, err
	}
	if rimBrandCount == 0 && hubBrandCount == 0 && presetCount == 0 {
		return spoke.ExportResponse{}, false, nil
	}

	var rimBrands []spoke.CatalogRimBrand
	if err := r.db.
		Where("product_brand_id IS NOT NULL").
		Where("is_enabled = ?", true).
		Order("sort_order ASC, name ASC, id ASC").
		Preload("ProductBrand").
		Preload("Models", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_enabled = ?", true).Order("sort_order ASC, name ASC, id ASC")
		}).
		Find(&rimBrands).Error; err != nil {
		return spoke.ExportResponse{}, true, err
	}

	var hubBrands []spoke.CatalogHubBrand
	if err := r.db.
		Where("is_enabled = ?", true).
		Order("sort_order ASC, name ASC, id ASC").
		Preload("Models", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_enabled = ?", true).Order("sort_order ASC, name ASC, id ASC")
		}).
		Find(&hubBrands).Error; err != nil {
		return spoke.ExportResponse{}, true, err
	}

	export := spoke.ExportResponse{
		Options: spoke.DefaultOptions(),
		Rims:    make([]spoke.RimBrand, 0, len(rimBrands)),
		Hubs:    make([]spoke.HubBrand, 0, len(hubBrands)),
	}
	rimBrandCodesByID := make(map[uint]string)
	rimModelCodesByID := make(map[uint]string)
	hubBrandCodesByID := make(map[uint]string)
	hubModelCodesByID := make(map[uint]string)
	hubModelBrandIDsByID := make(map[uint]uint)
	hubModelsByID := make(map[uint]spoke.CatalogHubModel)

	for _, brand := range rimBrands {
		if brand.ProductBrandID == nil || brand.ProductBrand.ID == 0 {
			continue
		}
		brandID := normalizeSpokeCatalogID(brand.ProductBrand.Slug)
		if brandID == "" {
			continue
		}
		rimBrandCodesByID[brand.ID] = brandID
		items := make([]spoke.RimModel, 0, len(brand.Models))
		for _, model := range brand.Models {
			rimModelCodesByID[model.ID] = model.Code
			items = append(items, spoke.RimModel{
				ID:     model.Code,
				Name:   model.Name,
				ERD:    model.ERD,
				Weight: model.Weight,
			})
		}
		export.Rims = append(export.Rims, spoke.RimBrand{
			ID:    brandID,
			Name:  brand.ProductBrand.Name,
			Items: items,
		})
	}

	for _, brand := range hubBrands {
		hubBrandCodesByID[brand.ID] = brand.Code
		items := make([]spoke.HubModel, 0, len(brand.Models))
		for _, model := range brand.Models {
			hubModelCodesByID[model.ID] = model.Code
			hubModelBrandIDsByID[model.ID] = model.BrandID
			hubModelsByID[model.ID] = model
			items = append(items, spoke.HubModel{
				ID:    model.Code,
				Name:  model.Name,
				Front: catalogHubGeometry(model.FrontLeftFlange, model.FrontRightFlange, model.FrontLeftFlangePCD, model.FrontRightFlangePCD, model.FrontSpokeHoleDiameter),
				Rear:  catalogHubGeometry(model.RearLeftFlange, model.RearRightFlange, model.RearLeftFlangePCD, model.RearRightFlangePCD, model.RearSpokeHoleDiameter),
			})
		}
		export.Hubs = append(export.Hubs, spoke.HubBrand{
			ID:    brand.Code,
			Name:  brand.Name,
			Items: items,
		})
	}

	var presets []spoke.CatalogBuildPreset
	if err := r.db.
		Where("is_enabled = ?", true).
		Order("sort_order ASC, name ASC, id ASC").
		Find(&presets).Error; err != nil {
		return spoke.ExportResponse{}, true, err
	}

	export.Presets = make([]spoke.WheelBuildPreset, 0, len(presets))
	for _, preset := range presets {
		rimBrandCode, hasRimBrand := rimBrandCodesByID[preset.RimBrandID]
		rimModelCode, hasRimModel := rimModelCodesByID[preset.RimModelID]
		hubBrandCode, hasHubBrand := hubBrandCodesByID[preset.HubBrandID]
		hubModelCode, hasHubModel := hubModelCodesByID[preset.HubModelID]
		if !hasRimBrand || !hasRimModel || !hasHubBrand || !hasHubModel {
			continue
		}
		if hubModelBrandIDsByID[preset.HubModelID] != preset.HubBrandID {
			continue
		}
		export.Presets = append(export.Presets, spoke.WheelBuildPreset{
			ID:            preset.Code,
			Name:          preset.Name,
			Keywords:      decodeKeywords(preset.KeywordsJSON),
			Description:   preset.Description,
			RimBrandID:    rimBrandCode,
			RimModelID:    rimModelCode,
			HubBrandID:    hubBrandCode,
			HubModelID:    hubModelCode,
			WheelPosition: preset.WheelPosition,
			SpokeCount:    preset.SpokeCount,
			Crossing:      preset.Crossing,
			NippleType:    preset.NippleType,
			NippleLength:  preset.NippleLength,
			ActualLengths: catalogActualLengths(preset),
		})
	}

	return export, true, nil
}

func (r *SpokeRepository) ReplaceCatalog(export spoke.ExportResponse) error {
	if r == nil || r.db == nil {
		return errors.New("spoke repository is unavailable")
	}
	if !r.UsesProductBrands() {
		return errors.New("product brand repository is unavailable")
	}

	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().Where("1 = 1").Delete(&spoke.CatalogBuildPreset{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("1 = 1").Delete(&spoke.CatalogRimModel{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("1 = 1").Delete(&spoke.CatalogRimBrand{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("1 = 1").Delete(&spoke.CatalogHubModel{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("1 = 1").Delete(&spoke.CatalogHubBrand{}).Error; err != nil {
			return err
		}

		productBrandRepo := r.productBrand.WithTx(tx)
		productBrands, err := productBrandRepo.List(true)
		if err != nil {
			return err
		}
		productBrandsByRef := make(map[string]productdomain.ProductBrand, len(productBrands)*2)
		for _, brand := range productBrands {
			productBrandsByRef[strconv.FormatUint(uint64(brand.ID), 10)] = brand
			productBrandsByRef[normalizeSpokeCatalogID(brand.Slug)] = brand
		}

		rimBrandIDs := make(map[string]uint)
		rimModelIDs := make(map[string]uint)
		hubBrandIDs := make(map[string]uint)
		hubModelIDs := make(map[string]uint)

		for brandIndex, brand := range export.Rims {
			productBrand, exists := lookupProductBrandReference(brand.ID, productBrandsByRef)
			if !exists {
				return fmt.Errorf("spoke rim brand %q references an unavailable product brand", brand.ID)
			}
			record := spoke.CatalogRimBrand{
				Code:           normalizeSpokeCatalogID(productBrand.Slug),
				Name:           productBrand.Name,
				ProductBrandID: &productBrand.ID,
				SortOrder:      brandIndex,
				IsEnabled:      true,
			}
			if err := tx.Create(&record).Error; err != nil {
				return err
			}
			rimBrandIDs[record.Code] = record.ID

			for modelIndex, model := range brand.Items {
				modelRecord := spoke.CatalogRimModel{
					BrandID:   record.ID,
					Code:      model.ID,
					Name:      model.Name,
					ERD:       model.ERD,
					Weight:    model.Weight,
					SortOrder: modelIndex,
					IsEnabled: true,
				}
				if err := tx.Create(&modelRecord).Error; err != nil {
					return err
				}
				rimModelIDs[model.ID] = modelRecord.ID
			}
		}

		for brandIndex, brand := range export.Hubs {
			record := spoke.CatalogHubBrand{
				Code:      brand.ID,
				Name:      brand.Name,
				SortOrder: brandIndex,
				IsEnabled: true,
			}
			if err := tx.Create(&record).Error; err != nil {
				return err
			}
			hubBrandIDs[brand.ID] = record.ID

			for modelIndex, model := range brand.Items {
				modelRecord := spoke.CatalogHubModel{
					BrandID:   record.ID,
					Code:      model.ID,
					Name:      model.Name,
					SortOrder: modelIndex,
					IsEnabled: true,
				}
				assignCatalogGeometry(&modelRecord, model.Front, "front")
				assignCatalogGeometry(&modelRecord, model.Rear, "rear")
				if err := tx.Create(&modelRecord).Error; err != nil {
					return err
				}
				hubModelIDs[model.ID] = modelRecord.ID
			}
		}

		for presetIndex, preset := range export.Presets {
			keywords, err := json.Marshal(preset.Keywords)
			if err != nil {
				return err
			}
			normalizedRimBrandID := normalizeSpokeCatalogID(preset.RimBrandID)
			if productBrand, exists := lookupProductBrandReference(normalizedRimBrandID, productBrandsByRef); exists {
				normalizedRimBrandID = normalizeSpokeCatalogID(productBrand.Slug)
			}
			rimBrandID, hasRimBrand := rimBrandIDs[normalizedRimBrandID]
			rimModelID, hasRimModel := rimModelIDs[preset.RimModelID]
			hubBrandID, hasHubBrand := hubBrandIDs[preset.HubBrandID]
			hubModelID, hasHubModel := hubModelIDs[preset.HubModelID]
			if !hasRimBrand || !hasRimModel || !hasHubBrand || !hasHubModel {
				return fmt.Errorf("spoke preset %q references a catalog item that is not available", preset.ID)
			}
			record := spoke.CatalogBuildPreset{
				Code:          preset.ID,
				Name:          preset.Name,
				Description:   preset.Description,
				KeywordsJSON:  string(keywords),
				RimBrandID:    rimBrandID,
				RimModelID:    rimModelID,
				HubBrandID:    hubBrandID,
				HubModelID:    hubModelID,
				WheelPosition: preset.WheelPosition,
				SpokeCount:    preset.SpokeCount,
				Crossing:      preset.Crossing,
				NippleType:    preset.NippleType,
				NippleLength:  preset.NippleLength,
				SortOrder:     presetIndex,
				IsEnabled:     true,
			}
			assignCatalogActualLengths(&record, preset.ActualLengths)
			if err := tx.Create(&record).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *SpokeRepository) ListHistory(search string, page, pageSize int) ([]spoke.History, int64, error) {
	return r.listHistory(search, page, pageSize, nil)
}

func (r *SpokeRepository) ListHistoryByUserID(userID uint, search string, page, pageSize int) ([]spoke.History, int64, error) {
	return r.listHistory(search, page, pageSize, &userID)
}

func (r *SpokeRepository) CreateHistory(history *spoke.History) error {
	if r == nil || r.db == nil {
		return errors.New("spoke repository is unavailable")
	}
	if history == nil {
		return errors.New("spoke history is required")
	}
	return r.db.Create(history).Error
}

func (r *SpokeRepository) listHistory(search string, page, pageSize int, userID *uint) ([]spoke.History, int64, error) {
	var items []spoke.History
	var total int64

	query := r.db.Model(&spoke.History{})
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	search = strings.ToLower(strings.TrimSpace(search))
	if search != "" {
		like := "%" + search + "%"
		query = query.Where(
			"LOWER(COALESCE(rim_brand, '')) LIKE ? OR LOWER(COALESCE(rim_model, '')) LIKE ? OR LOWER(COALESCE(hub_brand, '')) LIKE ? OR LOWER(COALESCE(hub_model, '')) LIKE ?",
			like,
			like,
			like,
			like,
		)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func catalogHubGeometry(leftFlange, rightFlange, leftFlangePCD, rightFlangePCD, spokeHoleDiameter *float64) *spoke.HubGeometry {
	if leftFlange == nil && rightFlange == nil && leftFlangePCD == nil && rightFlangePCD == nil && spokeHoleDiameter == nil {
		return nil
	}
	return &spoke.HubGeometry{
		LeftFlange:        leftFlange,
		RightFlange:       rightFlange,
		LeftFlangePCD:     leftFlangePCD,
		RightFlangePCD:    rightFlangePCD,
		SpokeHoleDiameter: spokeHoleDiameter,
	}
}

func assignCatalogGeometry(model *spoke.CatalogHubModel, geometry *spoke.HubGeometry, position string) {
	if geometry == nil {
		return
	}

	switch position {
	case "front":
		model.FrontLeftFlange = geometry.LeftFlange
		model.FrontRightFlange = geometry.RightFlange
		model.FrontLeftFlangePCD = geometry.LeftFlangePCD
		model.FrontRightFlangePCD = geometry.RightFlangePCD
		model.FrontSpokeHoleDiameter = geometry.SpokeHoleDiameter
	case "rear":
		model.RearLeftFlange = geometry.LeftFlange
		model.RearRightFlange = geometry.RightFlange
		model.RearLeftFlangePCD = geometry.LeftFlangePCD
		model.RearRightFlangePCD = geometry.RightFlangePCD
		model.RearSpokeHoleDiameter = geometry.SpokeHoleDiameter
	}
}

func catalogActualLengths(preset spoke.CatalogBuildPreset) *spoke.WheelBuildActualLengths {
	notes := strings.TrimSpace(preset.ActualLengthNotes)
	if preset.ActualFrontLeftLength == nil &&
		preset.ActualFrontRightLength == nil &&
		preset.ActualRearLeftLength == nil &&
		preset.ActualRearRightLength == nil &&
		notes == "" {
		return nil
	}
	return &spoke.WheelBuildActualLengths{
		FrontLeft:  preset.ActualFrontLeftLength,
		FrontRight: preset.ActualFrontRightLength,
		RearLeft:   preset.ActualRearLeftLength,
		RearRight:  preset.ActualRearRightLength,
		Notes:      notes,
	}
}

func assignCatalogActualLengths(record *spoke.CatalogBuildPreset, actual *spoke.WheelBuildActualLengths) {
	if actual == nil {
		return
	}

	record.ActualFrontLeftLength = actual.FrontLeft
	record.ActualFrontRightLength = actual.FrontRight
	record.ActualRearLeftLength = actual.RearLeft
	record.ActualRearRightLength = actual.RearRight
	record.ActualLengthNotes = strings.TrimSpace(actual.Notes)
}

func decodeKeywords(value string) []string {
	var keywords []string
	if err := json.Unmarshal([]byte(value), &keywords); err != nil {
		return []string{}
	}
	return keywords
}

func normalizeSpokeCatalogID(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func lookupProductBrandReference(reference string, brands map[string]productdomain.ProductBrand) (productdomain.ProductBrand, bool) {
	normalized := normalizeSpokeCatalogID(reference)
	if normalized == "" {
		return productdomain.ProductBrand{}, false
	}
	if brand, exists := brands[normalized]; exists {
		return brand, true
	}
	return productdomain.ProductBrand{}, false
}

func emptySpokeExport() spoke.ExportResponse {
	return spoke.ExportResponse{
		Options: spoke.DefaultOptions(),
		Rims:    []spoke.RimBrand{},
		Hubs:    []spoke.HubBrand{},
		Presets: []spoke.WheelBuildPreset{},
	}
}
