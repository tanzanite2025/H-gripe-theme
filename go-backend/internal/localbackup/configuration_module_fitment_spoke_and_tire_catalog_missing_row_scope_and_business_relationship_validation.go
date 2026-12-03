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
		"fitment_frame_axle_interface_standard_evidence", "fitment_fork_axle_interface_standard_evidence",
		"fitment_frame_axle_interface_standard_evidence_review_events", "fitment_fork_axle_interface_standard_evidence_review_events",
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
	for _, table := range []string{"fitment_frame_axle_interface_standard_evidence", "fitment_fork_axle_interface_standard_evidence"} {
		for _, row := range missing[table] {
			var evidence fitmentcatalog.AxleInterfaceStandardEvidenceFields
			if err := json.Unmarshal(row, &evidence); err != nil {
				return fmt.Errorf("车型轴标准来源证据完整行格式无效：%s", table)
			}
			if err := evidence.ValidateForSubmission(); err != nil {
				return fmt.Errorf("车型轴标准来源证据字段无效：%s", table)
			}
			switch evidence.ReviewStatus {
			case fitmentcatalog.EvidenceReviewSubmitted, fitmentcatalog.EvidenceReviewRejected, fitmentcatalog.EvidenceReviewWithdrawn:
				if evidence.VerifiedAt != nil || evidence.VerifiedByUserID != nil {
					return fmt.Errorf("非已核验车型来源证据不能保留核验操作者：%s", table)
				}
			case fitmentcatalog.EvidenceReviewVerified:
				if evidence.VerifiedAt == nil || evidence.VerifiedByUserID == nil {
					return fmt.Errorf("已核验车型来源证据缺少核验身份：%s", table)
				}
			default:
				return fmt.Errorf("车型来源证据审核状态无效：%s", table)
			}
		}
	}
	for _, table := range []string{"fitment_frame_axle_interface_standard_evidence_review_events", "fitment_fork_axle_interface_standard_evidence_review_events"} {
		for _, row := range missing[table] {
			var event struct {
				EvidenceID uint `json:"evidence_id"`
				fitmentcatalog.EvidenceReviewEventFields
			}
			if err := json.Unmarshal(row, &event); err != nil || event.EvidenceID == 0 || event.ReviewerUserID == 0 || len(event.ReviewedFields) > 16 {
				return fmt.Errorf("车型来源审核事件完整行无效：%s", table)
			}
			if event.PreviousStatus != fitmentcatalog.EvidenceReviewSubmitted && event.PreviousStatus != fitmentcatalog.EvidenceReviewVerified && event.PreviousStatus != fitmentcatalog.EvidenceReviewRejected && event.PreviousStatus != fitmentcatalog.EvidenceReviewWithdrawn {
				return fmt.Errorf("车型来源审核事件原状态无效：%s", table)
			}
			if event.NewStatus != fitmentcatalog.EvidenceReviewVerified && event.NewStatus != fitmentcatalog.EvidenceReviewRejected && event.NewStatus != fitmentcatalog.EvidenceReviewWithdrawn {
				return fmt.Errorf("车型来源审核事件目标状态无效：%s", table)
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
	for _, evidenceContract := range []struct {
		evidenceTable string
		eventTable    string
	}{
		{"fitment_frame_axle_interface_standard_evidence", "fitment_frame_axle_interface_standard_evidence_review_events"},
		{"fitment_fork_axle_interface_standard_evidence", "fitment_fork_axle_interface_standard_evidence_review_events"},
	} {
		evidenceIDs := []string{}
		for _, row := range missing[evidenceContract.evidenceTable] {
			id, err := readBusinessModuleSnapshotRowColumnText(row, "id")
			if err != nil || id == "" {
				return errors.New("车型来源证据缺少完整主键")
			}
			evidenceIDs = append(evidenceIDs, id)
		}
		if len(evidenceIDs) == 0 {
			continue
		}
		var invalid bool
		query := `SELECT EXISTS (
SELECT 1
FROM public.` + pq.QuoteIdentifier(evidenceContract.evidenceTable) + ` evidence
WHERE evidence.id::text=ANY($1)
  AND evidence.review_status IN ('verified','rejected','withdrawn')
  AND NOT EXISTS (
      SELECT 1
      FROM public.` + pq.QuoteIdentifier(evidenceContract.eventTable) + ` event
      WHERE event.evidence_id=evidence.id
        AND event.new_status=evidence.review_status
        AND (
            (evidence.review_status='verified'
             AND event.previous_status='submitted'
             AND event.reviewer_user_id=evidence.verified_by_user_id
             AND event.reviewed_fields @> '["brand_model_identity", "model_year_scope", "market_scope", "axle_interface_standard"]'::jsonb)
            OR (evidence.review_status='rejected' AND event.previous_status='submitted')
            OR (evidence.review_status='withdrawn' AND event.previous_status IN ('submitted','verified','rejected'))
        )
  )
)`
		if err := tx.QueryRowContext(ctx, query, pq.Array(evidenceIDs)).Scan(&invalid); err != nil {
			return err
		}
		if invalid {
			return fmt.Errorf("车型来源证据缺少与当前审核状态匹配的审核事件：%s", evidenceContract.evidenceTable)
		}
	}
	for _, group := range []struct {
		parentTable, associationTable, evidenceTable, parentColumn, position string
	}{
		{"fitment_frame_entries", "fitment_frame_axle_interface_standards", "fitment_frame_axle_interface_standard_evidence", "frame_entry_id", "rear"},
		{"fitment_fork_entries", "fitment_fork_axle_interface_standards", "fitment_fork_axle_interface_standard_evidence", "fork_entry_id", "front"},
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
		relationIDs := []string{}
		for _, row := range missing[group.evidenceTable] {
			relationID, err := readBusinessModuleSnapshotRowColumnText(row, "relation_id")
			if err != nil || relationID == "" {
				return errors.New("车型来源证据缺少强类型关联身份")
			}
			relationIDs = append(relationIDs, relationID)
		}
		if len(relationIDs) > 0 {
			var parentIDs []string
			// The table and column come from the fixed descriptors above and are quoted as SQL identifiers.
			// #nosec G202
			parentQuery := `SELECT DISTINCT ` + pq.QuoteIdentifier(group.parentColumn) + `::text FROM public.` + pq.QuoteIdentifier(group.associationTable) + ` WHERE id::text=ANY($1)`
			rows, err := tx.QueryContext(ctx, parentQuery, pq.Array(relationIDs))
			if err != nil {
				return err
			}
			for rows.Next() {
				var parentID string
				if scanErr := rows.Scan(&parentID); scanErr != nil {
					if closeErr := rows.Close(); closeErr != nil {
						return errors.Join(scanErr, closeErr)
					}
					return scanErr
				}
				parentIDs = append(parentIDs, parentID)
			}
			if rowsErr := rows.Err(); rowsErr != nil {
				if closeErr := rows.Close(); closeErr != nil {
					return errors.Join(rowsErr, closeErr)
				}
				return rowsErr
			}
			if closeErr := rows.Close(); closeErr != nil {
				return closeErr
			}
			ids = append(ids, parentIDs...)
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
 OR (p.deleted_at IS NULL AND p.is_enabled AND (
 NOT EXISTS(
 SELECT 1 FROM public.` + pq.QuoteIdentifier(group.associationTable) + ` a
 JOIN public.bicycle_axle_interface_standards standard ON standard.id=a.standard_id
 WHERE a.` + pq.QuoteIdentifier(group.parentColumn) + `=p.id AND a.is_active AND standard.position=$2 AND standard.lifecycle_status IN ('active','retired'))
 OR EXISTS (
 SELECT 1 FROM public.` + pq.QuoteIdentifier(group.associationTable) + ` a
 JOIN public.bicycle_axle_interface_standards standard ON standard.id=a.standard_id
 WHERE a.` + pq.QuoteIdentifier(group.parentColumn) + `=p.id AND a.is_active
 AND (standard.position<>$2 OR (standard.lifecycle_status IN ('active','retired') AND NOT EXISTS (
   SELECT 1 FROM public.` + pq.QuoteIdentifier(group.evidenceTable) + ` evidence
   WHERE evidence.relation_id=a.id AND evidence.review_status='verified'
     AND evidence.applicability_snapshot=jsonb_build_object(
       'brand_name',p.brand_name,'model_name',p.model_name,'series_name',COALESCE(p.series_name,''),
       'generation_name',COALESCE(p.generation_name,''),'year_mode',p.year_mode,'year_from',p.year_from,
       'year_to',p.year_to,'market_code',COALESCE(p.market_code,''),'standard_code',standard.standard_code
     )
 )))))))`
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
