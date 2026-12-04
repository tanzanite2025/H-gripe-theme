package localbackup

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"

	fitmenthttp "commerce-platform/internal/api/v1/fitmentcatalog"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"
)

func TestConfigurationFitmentCatalogWriteScopeStaysInsideConfigurationExportWithoutGrantingOtherModules(t *testing.T) {
	configuration := selectedBusinessModuleCompleteSnapshot{Modules: []string{"configuration"}}
	exported := selectedBusinessModuleTableSelectors(configuration.Modules)
	require.Len(t, exported, 85)
	allowed := configurationModuleMissingBusinessConfigurationWritableTableNames()
	require.Len(t, allowed, 80)
	require.Len(t, configurationModuleMissingFitmentSpokeAndTireCatalogWritableTableNames(), 18)
	seen := map[string]bool{}
	for _, table := range allowed {
		require.Contains(t, exported, table)
		require.False(t, seen[table], table)
		seen[table] = true
		require.True(t, configurationModuleHasMissingSiteContentWriteContract(configuration, table))
		for _, modules := range [][]string{{"products"}, {"media"}, {"orders"}, {"customers"}, {"customer_service"}, {"configuration", "products"}} {
			require.False(t, configurationModuleHasMissingSiteContentWriteContract(selectedBusinessModuleCompleteSnapshot{Modules: modules}, table))
		}
	}
	for table := range exported {
		require.Equal(t, seen[table], configurationModuleHasMissingSiteContentWriteContract(configuration, table), table)
	}
	for _, table := range []string{"spoke_histories", "quick_buy_sessions", "quick_buy_session_items", "products", "product_variants", "orders", "media_assets", "audit_logs"} {
		require.False(t, configurationModuleHasMissingSiteContentWriteContract(configuration, table), table)
	}
}

func TestConfigurationFitmentCatalogDomainValidationDoesNotNormalizeBackupRowsOrAcceptInvalidFields(t *testing.T) {
	for _, entry := range []struct{ table, validRow, invalidRow string }{
		{"bicycle_axle_interface_standards", `{"standard_code":"front_ta_15x100","display_name":"Front 15 x 100 mm","position":"front","axle_type":"thru_axle","hub_over_locknut_dimension_mm":100,"dropout_interface_diameter_mm":15,"interface_variant":"","lifecycle_status":"draft","notes":"","sort_order":0}`, `{"standard_code":"FRONT TA","display_name":"Front","position":"center","axle_type":"thru_axle","hub_over_locknut_dimension_mm":100,"lifecycle_status":"unknown"}`},
		{"bicycle_axle_interface_standard_sources", `{"standard_id":1,"source_type":"manufacturer_document","publisher_name":"Example","document_title":"Front axle","source_url":"https://example.invalid/spec.pdf","reviewed_fields":[],"review_status":"submitted"}`, `{"source_type":"unknown","publisher_name":"","document_title":"","review_status":"verified"}`},
		{"fitment_frame_entries", `{"brand_name":"Test","model_name":"Frame","year_mode":"range","year_from":2020,"year_to":2024}`, `{"brand_name":"Test","model_name":"Frame","year_mode":"range","year_from":2024,"year_to":2020}`},
		{"fitment_fork_entries", `{"brand_name":"Test","model_name":"Fork","year_mode":"unknown"}`, `{"brand_name":"","model_name":"Fork","year_mode":"unknown"}`},
	} {
		t.Run(entry.table, func(t *testing.T) {
			row := json.RawMessage(entry.validRow)
			require.NoError(t, validateConfigurationModuleMissingFitmentCatalogDomainRows(map[string][]json.RawMessage{entry.table: {row}}))
			require.Equal(t, entry.validRow, string(row))
			require.Error(t, validateConfigurationModuleMissingFitmentCatalogDomainRows(map[string][]json.RawMessage{entry.table: {json.RawMessage(entry.invalidRow)}}))
			require.Error(t, validateConfigurationModuleMissingFitmentCatalogDomainRows(map[string][]json.RawMessage{entry.table: {json.RawMessage(`{"id":`)}}))
		})
	}
}

func createConfigurationFitmentCatalogRestoreIntegrationFixture(t *testing.T, database *sql.DB, scenario string) {
	t.Helper()
	_, err := database.ExecContext(context.Background(), `
INSERT INTO product_brands(id,name,slug) VALUES(900060,'Preserved catalog product brand','configuration-catalog-brand');
INSERT INTO bicycle_axle_interface_standards(id,standard_code,display_name,position,axle_type,hub_over_locknut_dimension_mm,dropout_interface_diameter_mm,lifecycle_status)
VALUES(900060,'front_ta_15x100','Restored front hub','front','thru_axle',100,15,'draft'),(900061,'rear_ta_12x142','Restored rear hub','rear','thru_axle',142,12,'draft');
INSERT INTO bicycle_axle_interface_standard_sources(standard_id,source_type,publisher_name,document_title,source_url,reviewed_fields,review_status,verified_at,verified_by_user_id)
VALUES
(900060,'manufacturer_document','Restore fixture manufacturer','Front interface dimensions','https://synthetic.invalid/front-axle','["position","axle_type","hub_over_locknut_dimension_mm","dropout_interface_diameter_mm"]','verified',now(),900001),
(900061,'manufacturer_document','Restore fixture manufacturer','Rear interface dimensions','https://synthetic.invalid/rear-axle','["position","axle_type","hub_over_locknut_dimension_mm","dropout_interface_diameter_mm"]','verified',now(),900001);
UPDATE bicycle_axle_interface_standards SET lifecycle_status='active' WHERE id IN (900060,900061);
INSERT INTO bicycle_axle_interface_standard_status_events(standard_id,previous_status,new_status,changed_by_user_id,reason)
VALUES(900060,'draft','active',900001,'Restore fixture source review'),(900061,'draft','active',900001,'Restore fixture source review');
INSERT INTO spoke_rim_brands(id,code,name,product_brand_id) VALUES(900060,'configuration-rim-brand','Restored rim brand',900060);
INSERT INTO spoke_hub_brands(id,code,name) VALUES(900060,'configuration-hub-brand','Restored hub brand');
INSERT INTO spoke_rim_models(id,brand_id,code,name,erd_mm) VALUES(900060,900060,'configuration-rim-model','Restored rim model',600);
INSERT INTO spoke_hub_models(id,brand_id,code,name,front_left_flange_mm,front_right_flange_mm,front_left_flange_pcd_mm,front_right_flange_pcd_mm,front_spoke_hole_diameter_mm) VALUES(900060,900060,'configuration-hub-model','Restored hub model',30,35,45,45,2.6);
INSERT INTO spoke_build_presets(id,code,name,rim_brand_id,rim_model_id,hub_brand_id,hub_model_id,wheel_position,spoke_count,crossing)
VALUES(900060,'configuration-preset','Restored spoke preset',900060,900060,900060,900060,'front',32,3);
INSERT INTO fitment_frame_entries(id,brand_name,model_name,year_mode,is_enabled) VALUES(900060,'Configuration fixture','Restored frame','unknown',false);
INSERT INTO fitment_fork_entries(id,brand_name,model_name,year_mode,is_enabled) VALUES(900060,'Configuration fixture','Restored fork','unknown',false);
INSERT INTO fitment_frame_axle_interface_standards(frame_entry_id,standard_id) VALUES(900060,900061);
INSERT INTO fitment_fork_axle_interface_standards(fork_entry_id,standard_id) VALUES(900060,900060);
WITH inserted AS (
    INSERT INTO fitment_frame_axle_interface_standard_evidence(
        relation_id,source_type,publisher_name,document_title,source_url,applicability_scope,
        applicability_snapshot,review_status,submitted_by_user_id
    )
    SELECT relation.id,'manufacturer_document','Restore fixture manufacturer','Frame technical manual',
           'https://synthetic.invalid/frame-manual','All listed frame variants',
           jsonb_build_object('brand_name','Configuration fixture','model_name','Restored frame','series_name','','generation_name','','year_mode','unknown','year_from',NULL,'year_to',NULL,'market_code','','standard_code','rear_ta_12x142'),
           'submitted',900001
    FROM fitment_frame_axle_interface_standards relation WHERE relation.frame_entry_id=900060
    RETURNING id
)
INSERT INTO fitment_frame_axle_interface_standard_evidence_review_events(evidence_id,previous_status,new_status,reviewer_user_id,reviewed_fields,review_notes)
SELECT id,'submitted','verified',900001,'["brand_model_identity","model_year_scope","market_scope","axle_interface_standard"]','Verified against the manufacturer manual.' FROM inserted;
WITH inserted AS (
    INSERT INTO fitment_fork_axle_interface_standard_evidence(
        relation_id,source_type,publisher_name,document_title,source_url,applicability_scope,
        applicability_snapshot,review_status,submitted_by_user_id
    )
    SELECT relation.id,'manufacturer_document','Restore fixture manufacturer','Fork technical manual',
           'https://synthetic.invalid/fork-manual','All listed fork variants',
           jsonb_build_object('brand_name','Configuration fixture','model_name','Restored fork','series_name','','generation_name','','year_mode','unknown','year_from',NULL,'year_to',NULL,'market_code','','standard_code','front_ta_15x100'),
           'submitted',900001
    FROM fitment_fork_axle_interface_standards relation WHERE relation.fork_entry_id=900060
    RETURNING id
)
INSERT INTO fitment_fork_axle_interface_standard_evidence_review_events(evidence_id,previous_status,new_status,reviewer_user_id,reviewed_fields,review_notes)
SELECT id,'submitted','verified',900001,'["brand_model_identity","model_year_scope","market_scope","axle_interface_standard"]','Verified against the manufacturer manual.' FROM inserted;
UPDATE fitment_frame_axle_interface_standard_evidence SET review_status='verified',verified_at=now(),verified_by_user_id=900001;
UPDATE fitment_fork_axle_interface_standard_evidence SET review_status='verified',verified_at=now(),verified_by_user_id=900001;
UPDATE fitment_frame_entries SET is_enabled=true WHERE id=900060;
UPDATE fitment_fork_entries SET is_enabled=true WHERE id=900060;
INSERT INTO schwalbe_tire_specifications(article_no,model_name,etrto,source_url,source_checked_at)
VALUES('CONFIG-RESTORE','Restored tire candidate','40-622','https://synthetic.invalid/tire-catalog','2026-10-31');
INSERT INTO schwalbe_tire_hookless_compatibility(scope_key,article_no,model_name,status,source_basis,source_version,source_url,source_checked_at)
VALUES('article:CONFIG-RESTORE','CONFIG-RESTORE','Restored tire candidate','supported','Independent source fact','synthetic-v1','https://synthetic.invalid/hookless','2026-10-31');
`)
	require.NoError(t, err)
	mutation := map[string]string{
		"wrong_fork_axle_position":      `ALTER TABLE fitment_fork_axle_interface_standards DISABLE TRIGGER USER; UPDATE fitment_fork_axle_interface_standards SET standard_id=900061 WHERE fork_entry_id=900060; ALTER TABLE fitment_fork_axle_interface_standards ENABLE TRIGGER USER`,
		"wrong_frame_axle_position":     `ALTER TABLE fitment_frame_axle_interface_standards DISABLE TRIGGER USER; UPDATE fitment_frame_axle_interface_standards SET standard_id=900060 WHERE frame_entry_id=900060; ALTER TABLE fitment_frame_axle_interface_standards ENABLE TRIGGER USER`,
		"withdrawn_associated_standard": `ALTER TABLE bicycle_axle_interface_standards DISABLE TRIGGER USER; UPDATE bicycle_axle_interface_standards SET lifecycle_status='withdrawn' WHERE id=900061; ALTER TABLE bicycle_axle_interface_standards ENABLE TRIGGER USER`,
		"enabled_fork_without_standard": `ALTER TABLE fitment_fork_axle_interface_standards DISABLE TRIGGER USER; UPDATE fitment_fork_axle_interface_standards SET is_active=false WHERE fork_entry_id=900060; ALTER TABLE fitment_fork_axle_interface_standards ENABLE TRIGGER USER`,
		"wrong_preset_rim_brand":        `INSERT INTO spoke_rim_brands(id,code,name) VALUES(900062,'configuration-other-rim-brand','Other brand'); UPDATE spoke_build_presets SET rim_brand_id=900062 WHERE id=900060`,
		"invalid_catalog_domain_field":  `ALTER TABLE bicycle_axle_interface_standards DROP CONSTRAINT bicycle_axle_interface_standards_name_check; UPDATE bicycle_axle_interface_standards SET display_name='' WHERE id=900060`,
	}[scenario]
	if mutation != "" {
		_, err = database.ExecContext(context.Background(), mutation)
		require.NoError(t, err)
	}
}

func deleteConfigurationFitmentCatalogFixtureRowsAndAddPreservedTargetOnlyEntry(t *testing.T, database *sql.DB, scenario string) {
	t.Helper()
	_, err := database.ExecContext(context.Background(), `
DELETE FROM spoke_build_presets WHERE id=900060;
DELETE FROM spoke_rim_models WHERE id=900060;DELETE FROM spoke_hub_models WHERE id=900060;
DELETE FROM spoke_rim_brands WHERE id IN (900060,900062);DELETE FROM spoke_hub_brands WHERE id=900060;
ALTER TABLE fitment_frame_axle_interface_standard_evidence_review_events DISABLE TRIGGER USER;
ALTER TABLE fitment_fork_axle_interface_standard_evidence_review_events DISABLE TRIGGER USER;
DELETE FROM fitment_frame_axle_interface_standard_evidence_review_events WHERE evidence_id IN (SELECT evidence.id FROM fitment_frame_axle_interface_standard_evidence evidence JOIN fitment_frame_axle_interface_standards relation ON relation.id=evidence.relation_id WHERE relation.frame_entry_id=900060);
DELETE FROM fitment_fork_axle_interface_standard_evidence_review_events WHERE evidence_id IN (SELECT evidence.id FROM fitment_fork_axle_interface_standard_evidence evidence JOIN fitment_fork_axle_interface_standards relation ON relation.id=evidence.relation_id WHERE relation.fork_entry_id=900060);
ALTER TABLE fitment_frame_axle_interface_standard_evidence_review_events ENABLE TRIGGER USER;
ALTER TABLE fitment_fork_axle_interface_standard_evidence_review_events ENABLE TRIGGER USER;
DELETE FROM fitment_frame_axle_interface_standard_evidence WHERE relation_id IN (SELECT id FROM fitment_frame_axle_interface_standards WHERE frame_entry_id=900060);
DELETE FROM fitment_fork_axle_interface_standard_evidence WHERE relation_id IN (SELECT id FROM fitment_fork_axle_interface_standards WHERE fork_entry_id=900060);
DELETE FROM fitment_frame_entries WHERE id=900060;DELETE FROM fitment_fork_entries WHERE id=900060;
DELETE FROM bicycle_axle_interface_standard_sources WHERE standard_id IN (900060,900061);
DELETE FROM bicycle_axle_interface_standard_status_events WHERE standard_id IN (900060,900061);
DELETE FROM bicycle_axle_interface_standards WHERE id IN (900060,900061);
DELETE FROM schwalbe_tire_hookless_compatibility WHERE scope_key='article:CONFIG-RESTORE';
DELETE FROM schwalbe_tire_specifications WHERE article_no='CONFIG-RESTORE';
INSERT INTO fitment_frame_entries(id,brand_name,model_name,year_mode,is_enabled) VALUES(900080,'Current extra brand','Preserved current frame','unknown',false);
`)
	require.NoError(t, err)
	mutation := map[string]string{
		"missing_catalog_product_brand":     `DELETE FROM product_brands WHERE id=900060`,
		"catalog_natural_identity_conflict": `INSERT INTO spoke_rim_brands(id,code,name) VALUES(900080,'configuration-rim-brand','Current identity must survive')`,
		"changed_existing_catalog":          `INSERT INTO spoke_hub_brands(id,code,name) VALUES(900060,'configuration-hub-brand','Changed current brand')`,
	}[scenario]
	if mutation != "" {
		_, err = database.ExecContext(context.Background(), mutation)
		require.NoError(t, err)
	}
}

func verifyRestoredConfigurationFitmentCatalogThroughPublicBusinessHTTPAndIndependentTireFacts(t *testing.T, database *sql.DB) {
	t.Helper()
	gormDatabase, err := gorm.Open(gormpostgres.New(gormpostgres.Config{Conn: database}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)
	standardRepository := repository.NewBicycleAxleInterfaceStandardRepository(gormDatabase)
	frameAssociations := repository.NewFitmentFrameAxleInterfaceStandardRepository(gormDatabase)
	forkAssociations := repository.NewFitmentForkAxleInterfaceStandardRepository(gormDatabase)
	frameService := service.NewFrameFitmentEntryService(repository.NewFrameFitmentEntryRepository(gormDatabase), standardRepository, frameAssociations)
	forkService := service.NewForkFitmentEntryService(repository.NewForkFitmentEntryRepository(gormDatabase), standardRepository, forkAssociations)
	router := gin.New()
	fitmenthttp.NewHandler(
		frameService,
		forkService,
		nil,
		service.NewBicycleModelWheelsetFitmentService(frameService, forkService),
	).RegisterRoutes(router.Group("/fitment"))
	for _, entry := range []struct{ path, expected string }{
		{"/fitment/frame-entries/900060", "Restored rear hub"},
		{"/fitment/fork-entries/900060", "Restored front hub"},
		{"/fitment/frame-entries?search=Restored%20frame", "Restored frame"},
	} {
		t.Run("restored_public_catalog"+entry.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequestWithContext(context.Background(), http.MethodGet, entry.path, nil))
			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
			require.Contains(t, response.Body.String(), entry.expected)
		})
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/fitment/hub-specifications/900060", nil))
	require.Equal(t, http.StatusNotFound, response.Code)
	var brand, model, status string
	require.NoError(t, database.QueryRowContext(context.Background(), `SELECT rb.name,rm.name FROM spoke_build_presets p JOIN spoke_rim_brands rb ON rb.id=p.rim_brand_id JOIN spoke_rim_models rm ON rm.id=p.rim_model_id WHERE p.id=900060`).Scan(&brand, &model))
	require.Equal(t, "Restored rim brand", brand)
	require.Equal(t, "Restored rim model", model)
	spokeRepository := repository.NewSpokeRepository(gormDatabase)
	spokeRepository.ConfigureProductBrandRepository(repository.NewProductBrandRepository(gormDatabase))
	export, configured, err := spokeRepository.GetCatalogExport()
	require.NoError(t, err)
	require.True(t, configured)
	catalog, err := json.Marshal(export)
	require.NoError(t, err)
	require.Contains(t, string(catalog), "configuration-rim-model")
	require.Contains(t, string(catalog), "Restored front hub")
	require.Contains(t, string(catalog), "configuration-preset")
	tireCandidates, err := repository.NewProductRepository(gormDatabase).ListSchwalbeTireCatalog("CONFIG-RESTORE")
	require.NoError(t, err)
	require.Len(t, tireCandidates, 1)
	require.Equal(t, "Restored tire candidate", tireCandidates[0].ModelName)
	require.False(t, tireCandidates[0].ProductExists)
	require.NoError(t, database.QueryRowContext(context.Background(), `SELECT status FROM schwalbe_tire_hookless_compatibility WHERE article_no='CONFIG-RESTORE'`).Scan(&status))
	require.Equal(t, "supported", status)
	var currentExtraRows int
	require.NoError(t, database.QueryRowContext(context.Background(), `SELECT count(*) FROM fitment_frame_entries WHERE id=900080 AND model_name='Preserved current frame'`).Scan(&currentExtraRows))
	require.Equal(t, 1, currentExtraRows)
}
