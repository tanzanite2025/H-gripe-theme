package repository

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"commerce-platform/internal/domain/media"
)

type carbonRimSelectableOptionImageReference struct {
	Value             string `json:"value"`
	Label             string `json:"label"`
	ImageURL          string `json:"image_url"`
	ImageMediaAssetID *uint  `json:"image_media_asset_id"`
}

type carbonRimSpecificationImageReferences struct {
	FinishOptions []carbonRimSelectableOptionImageReference `json:"finish_options"`
	DecalOptions  []carbonRimSelectableOptionImageReference `json:"decal_options"`
}

func (r *MediaRepository) carbonRimSelectableOptionImageReferences(query mediaAssetReferenceQuery) ([]media.AssetReference, error) {
	if !r.hasTable("products") || !r.db.Migrator().HasColumn("products", "carbon_rim_specification") {
		return []media.AssetReference{}, nil
	}

	type productRow struct {
		ID                     uint
		CarbonRimSpecification []byte
		DeletedAt              *time.Time
	}

	references := make([]media.AssetReference, 0)
	for afterID := uint(0); ; {
		var rows []productRow
		scan := r.db.Table("products").
			Select("id, carbon_rim_specification, deleted_at").
			Where("product_type = ? AND id > ? AND carbon_rim_specification IS NOT NULL", "carbon_rim", afterID).
			Order("id ASC").
			Limit(256)
		if !query.IncludeRetainedDeletedPlacements {
			scan = scan.Where("deleted_at IS NULL")
		}
		if err := scan.Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
			if len(row.CarbonRimSpecification) == 0 {
				continue
			}
			var specification carbonRimSpecificationImageReferences
			if err := json.Unmarshal(row.CarbonRimSpecification, &specification); err != nil {
				return nil, fmt.Errorf("parse carbon rim option images for product %d: %w", row.ID, err)
			}
			r.appendCarbonRimOptionImageReferences(&references, query, row.ID, row.DeletedAt, "finish_options", specification.FinishOptions)
			r.appendCarbonRimOptionImageReferences(&references, query, row.ID, row.DeletedAt, "decal_options", specification.DecalOptions)
		}
		if len(rows) < 256 {
			return references, nil
		}
		afterID = rows[len(rows)-1].ID
	}
}

func (r *MediaRepository) appendCarbonRimOptionImageReferences(
	references *[]media.AssetReference,
	query mediaAssetReferenceQuery,
	productID uint,
	productDeletedAt *time.Time,
	optionField string,
	options []carbonRimSelectableOptionImageReference,
) {
	for index, option := range options {
		var fields []string
		if query.AssetID != 0 && option.ImageMediaAssetID != nil && *option.ImageMediaAssetID == query.AssetID {
			fields = append(fields, fmt.Sprintf("%s[%d].image_media_asset_id", optionField, index))
		}
		if rURL := strings.TrimSpace(option.ImageURL); rURL != "" && r.matchesExactRegisteredOrTrustedMediaReference(query, rURL) {
			fields = append(fields, fmt.Sprintf("%s[%d].image_url", optionField, index))
		}
		if len(fields) == 0 {
			continue
		}

		label := strings.TrimSpace(option.Label)
		reference := newMediaReference(
			media.ReferenceCategoryCatalog,
			"carbon_rim_option_image",
			productID,
			productID,
			fmt.Sprintf("车圈商品 #%d 的%s图片：%s", productID, carbonRimOptionImageFieldLabel(optionField), truncateMediaReferenceLabel(label)),
			strings.Join(fields, ", "),
		)
		if productDeletedAt != nil {
			reference.UsageState = "retained_deleted_parent"
			reference.Label += "（已删除商品保留）"
		} else {
			reference.UsageState = "active"
		}
		*references = append(*references, reference)
	}
}

func carbonRimOptionImageFieldLabel(field string) string {
	if field == "decal_options" {
		return "水标/LOGO选项"
	}
	return "涂装选项"
}
