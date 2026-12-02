package localbackup

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	"commerce-platform/internal/domain/fitmentcatalog"
)

// Parent-first order is part of this configuration write contract. These are
// catalog facts; quick-buy sessions, calculator histories and stock stay read-only.
func configurationModuleMissingFitmentSpokeAndTireCatalogWritableTableNames() []string {
	return []string{
		"bicycle_axle_interface_standards", "bicycle_axle_interface_standard_sources",
		"bicycle_axle_interface_standard_status_events",
		"spoke_rim_brands", "spoke_hub_brands",
		"spoke_rim_models", "spoke_hub_models", "spoke_build_presets",
		"fitment_frame_entries", "fitment_fork_entries",
		"fitment_frame_axle_interface_standards", "fitment_fork_axle_interface_standards",
		"schwalbe_tire_specifications", "schwalbe_tire_hookless_compatibility",
	}
}

// Reuse domain validation on a copy, without normalizing or rewriting backup
// bytes. SQL constraints still enforce the original full row during insertion.
func validateConfigurationModuleMissingFitmentCatalogDomainRows(missing map[string][]json.RawMessage) error {
	for _, row := range missing["bicycle_axle_interface_standards"] {
		standard := &axleinterfacecatalog.BicycleAxleInterfaceStandard{}
		if err := json.Unmarshal(row, standard); err != nil {
			return errors.New("轴接口标准完整行格式无效")
		}
		if err := standard.Validate(); err != nil {
			return fmt.Errorf("轴接口标准字段不符合当前领域规则：%w", err)
		}
	}
	for _, row := range missing["bicycle_axle_interface_standard_sources"] {
		source := &axleinterfacecatalog.BicycleAxleInterfaceSource{}
		if err := json.Unmarshal(row, source); err != nil {
			return errors.New("轴接口标准来源完整行格式无效")
		}
		if err := source.Validate(); err != nil {
			return fmt.Errorf("轴接口标准来源字段不符合当前领域规则：%w", err)
		}
	}
	for _, row := range missing["bicycle_axle_interface_standard_status_events"] {
		var event axleinterfacecatalog.StandardStatusEvent
		if err := json.Unmarshal(row, &event); err != nil || event.StandardID == 0 || strings.TrimSpace(event.Reason) == "" {
			return errors.New("轴接口标准生命周期审计行无效")
		}
	}
	for _, table := range []string{"fitment_frame_entries", "fitment_fork_entries"} {
		for _, row := range missing[table] {
			var record interface{ Validate() error }
			switch table {
			case "fitment_frame_entries":
				record = &fitmentcatalog.FrameFitmentEntry{}
			case "fitment_fork_entries":
				record = &fitmentcatalog.ForkFitmentEntry{}
			}
			if err := json.Unmarshal(row, record); err != nil {
				return fmt.Errorf("适配目录完整行格式无效：%s", table)
			}
			if err := record.Validate(); err != nil {
				return fmt.Errorf("适配目录字段不符合当前领域规则：%s", table)
			}
		}
	}
	return nil
}

// Validate the final SQL graph, including target-only associations on affected
// parents. FK existence alone cannot establish front/rear or model/brand identity.
func validateConfigurationModuleRestoredFitmentCatalogBusinessRelationships(ctx context.Context, tx *sql.Tx, missing map[string][]json.RawMessage) error {
	standardIDs := make([]string, 0, len(missing["bicycle_axle_interface_standards"])+len(missing["bicycle_axle_interface_standard_sources"]))
	for _, row := range missing["bicycle_axle_interface_standards"] {
		id, err := readBusinessModuleSnapshotRowColumnText(row, "id")
		if err != nil || id == "" {
			return errors.New("轴接口标准缺少完整主键")
		}
		standardIDs = append(standardIDs, id)
	}
	for _, row := range missing["bicycle_axle_interface_standard_sources"] {
		id, err := readBusinessModuleSnapshotRowColumnText(row, "standard_id")
		if err != nil || id == "" {
			return errors.New("轴接口标准来源缺少所属标准")
		}
		standardIDs = append(standardIDs, id)
	}
	if len(standardIDs) > 0 {
		var invalid bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (
SELECT 1
FROM public.bicycle_axle_interface_standards standard
WHERE standard.id::text = ANY($1)
  AND standard.lifecycle_status = 'active'
  AND (
    standard.dropout_interface_diameter_mm IS NULL
    OR NOT EXISTS (
      SELECT 1
      FROM public.bicycle_axle_interface_standard_sources source
      WHERE source.standard_id = standard.id
        AND source.review_status = 'verified'
        AND source.verified_at IS NOT NULL
        AND source.verified_by_user_id IS NOT NULL
        AND source.reviewed_fields @> '["position", "axle_type", "hub_over_locknut_dimension_mm", "dropout_interface_diameter_mm"]'::jsonb
        AND (standard.interface_variant = '' OR source.reviewed_fields @> '["interface_variant"]'::jsonb)
    )
  )
)`, pq.Array(standardIDs)).Scan(&invalid); err != nil {
			return err
		}
		if invalid {
			return errors.New("恢复后的启用轴接口标准缺少完整核验来源")
		}
	}
	for _, group := range []struct {
		parentTable, associationTable, parentColumn, position string
	}{
		{"fitment_frame_entries", "fitment_frame_axle_interface_standards", "frame_entry_id", "rear"},
		{"fitment_fork_entries", "fitment_fork_axle_interface_standards", "fork_entry_id", "front"},
	} {
		ids := []string{}
		for _, entry := range []struct{ table, column string }{{group.parentTable, "id"}, {group.associationTable, group.parentColumn}} {
			for _, row := range missing[entry.table] {
				id, err := readBusinessModuleSnapshotRowColumnText(row, entry.column)
				if err != nil || id == "" {
					return errors.New("适配目录缺少完整父记录身份")
				}
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			continue
		}
		var invalid bool
		query := `SELECT EXISTS(SELECT 1 FROM public.` + pq.QuoteIdentifier(group.parentTable) + ` p
WHERE p.id::text=ANY($1) AND (
 EXISTS(SELECT 1 FROM public.` + pq.QuoteIdentifier(group.associationTable) + ` a
 LEFT JOIN public.bicycle_axle_interface_standards standard ON standard.id=a.standard_id
 WHERE a.` + pq.QuoteIdentifier(group.parentColumn) + `=p.id
 AND (standard.id IS NULL OR standard.position<>$2 OR standard.lifecycle_status NOT IN ('active','retired','withdrawn')))
 OR (p.deleted_at IS NULL AND p.is_enabled AND NOT EXISTS(
 SELECT 1 FROM public.` + pq.QuoteIdentifier(group.associationTable) + ` a
 JOIN public.bicycle_axle_interface_standards standard ON standard.id=a.standard_id
 WHERE a.` + pq.QuoteIdentifier(group.parentColumn) + `=p.id AND standard.position=$2 AND standard.lifecycle_status IN ('active','retired')))))`
		if err := tx.QueryRowContext(ctx, query, pq.Array(ids), group.position).Scan(&invalid); err != nil {
			return err
		}
		if invalid {
			return fmt.Errorf("适配目录前后轮、启用状态或关联规格不一致：%s", group.parentTable)
		}
	}
	ids := []string{}
	for _, row := range missing["spoke_build_presets"] {
		id, err := readBusinessModuleSnapshotRowColumnText(row, "id")
		if err != nil || id == "" {
			return errors.New("辐条计算预设缺少完整身份")
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil
	}
	var invalid bool
	query := `SELECT EXISTS(SELECT 1 FROM public.spoke_build_presets p
JOIN public.spoke_rim_models rim ON rim.id=p.rim_model_id
JOIN public.spoke_hub_models hub ON hub.id=p.hub_model_id
JOIN public.spoke_rim_brands rb ON rb.id=p.rim_brand_id
JOIN public.spoke_hub_brands hb ON hb.id=p.hub_brand_id
WHERE p.id::text=ANY($1) AND (
 rim.brand_id<>p.rim_brand_id OR hub.brand_id<>p.hub_brand_id
 OR (p.deleted_at IS NULL AND p.is_enabled AND (
 rim.deleted_at IS NOT NULL OR hub.deleted_at IS NOT NULL OR rb.deleted_at IS NOT NULL OR hb.deleted_at IS NOT NULL
 OR NOT rim.is_enabled OR NOT hub.is_enabled OR NOT rb.is_enabled OR NOT hb.is_enabled
 OR (p.wheel_position='front' AND (hub.front_left_flange_mm IS NULL OR hub.front_right_flange_mm IS NULL OR hub.front_left_flange_pcd_mm IS NULL OR hub.front_right_flange_pcd_mm IS NULL))
 OR (p.wheel_position='rear' AND (hub.rear_left_flange_mm IS NULL OR hub.rear_right_flange_mm IS NULL OR hub.rear_left_flange_pcd_mm IS NULL OR hub.rear_right_flange_pcd_mm IS NULL))
 OR (p.wheel_position='auto' AND NOT (
     (hub.front_left_flange_mm IS NOT NULL AND hub.front_right_flange_mm IS NOT NULL AND hub.front_left_flange_pcd_mm IS NOT NULL AND hub.front_right_flange_pcd_mm IS NOT NULL)
     OR (hub.rear_left_flange_mm IS NOT NULL AND hub.rear_right_flange_mm IS NOT NULL AND hub.rear_left_flange_pcd_mm IS NOT NULL AND hub.rear_right_flange_pcd_mm IS NOT NULL)
 )))))`
	if err := tx.QueryRowContext(ctx, query, pq.Array(ids)).Scan(&invalid); err != nil {
		return err
	}
	if invalid {
		return errors.New("辐条计算预设的型号品牌、启用状态或前后轮归属不一致")
	}
	return nil
}
