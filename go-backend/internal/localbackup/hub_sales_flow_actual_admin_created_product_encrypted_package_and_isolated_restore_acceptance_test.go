package localbackup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"commerce-platform/internal/pkg/maintenancegate"

	"github.com/stretchr/testify/require"
)

func TestHubSalesFlowActualAdminProductEncryptedPackageAndIsolatedRestore(t *testing.T) {
	configurationFile := os.Getenv("H8_HUB_SALES_ACCEPTANCE_BACKUP_CONFIGURATION_FILE")
	databaseName := os.Getenv("H8_HUB_SALES_ACCEPTANCE_ISOLATED_DATABASE")
	evidenceDirectory := os.Getenv("H8_HUB_SALES_ACCEPTANCE_EVIDENCE_DIRECTORY")
	if configurationFile == "" || databaseName == "" || evidenceDirectory == "" {
		t.Skip("requires an explicitly owned H8 DEV clone and evidence directory")
	}
	require.True(t, strings.HasPrefix(databaseName, "h8_hub_sales_acceptance_"))
	liveConfiguration, err := LoadConfiguration(configurationFile)
	require.NoError(t, err)
	cfg := createIndependentRecoveryTestConfiguration(t)
	cfg.DatabaseURL = liveConfiguration.DatabaseURL
	cfg.DatabaseName = databaseName
	cfg.ApplicationVersion = liveConfiguration.ApplicationVersion
	cfg.ExpectedMigrationVersion = 457
	cfg.PublicOrigins = liveConfiguration.PublicOrigins
	cfg.MaxFiles = 10000
	cfg.MaxExpandedBytes = 1 << 30
	cfg.MaxWorkspaceBytes = 3 << 30
	database, err := cfg.connectDatabase(t.Context(), databaseName)
	require.NoError(t, err)
	defer database.Close()
	var productID int64
	require.NoError(t, database.QueryRowContext(t.Context(), "SELECT id FROM products WHERE slug LIKE 'h8-hub-flow-%' AND product_type='hub'").Scan(&productID))
	var initialFacts string
	query := `SELECT json_build_object('product',(SELECT hub_specification FROM products WHERE id=$1),'variants',(SELECT json_agg(json_build_object('id',id,'sku',sku,'specification',hub_variant_specification,'mpn',manufacturer_product_identifier,'gtin',standard_product_identifier,'price',price_minor,'stock',stock) ORDER BY id) FROM product_variants WHERE product_id=$1))::text`
	require.NoError(t, database.QueryRowContext(t.Context(), query, productID).Scan(&initialFacts))
	// This database is a disposable full DEV restore. Keep the hub acceptance
	// scoped to its actual Admin-created product, independently of other products.
	_, err = database.ExecContext(t.Context(), "DELETE FROM products WHERE id<>$1", productID)
	require.NoError(t, err)
	// Large historical site-quality reports are outside the product module and
	// are excluded only from this owned clone to keep the rehearsal bounded.
	_, err = database.ExecContext(t.Context(), "DELETE FROM site_quality_runs")
	require.NoError(t, err)
	rows, err := database.QueryContext(t.Context(), `SELECT storage_key FROM media_assets WHERE id IN (SELECT media_asset_id FROM product_media WHERE product_id=$1) UNION SELECT storage_key FROM media_asset_derivatives WHERE media_asset_id IN (SELECT media_asset_id FROM product_media WHERE product_id=$1)`, productID)
	require.NoError(t, err)
	for rows.Next() {
		var key string
		require.NoError(t, rows.Scan(&key))
		require.NotContains(t, key, "..")
		data, err := os.ReadFile(filepath.Join(liveConfiguration.StorageRoots["uploads"], filepath.FromSlash(key)))
		require.NoError(t, err)
		filename := filepath.Join(cfg.StorageRoots["uploads"], filepath.FromSlash(key))
		require.NoError(t, os.MkdirAll(filepath.Dir(filename), 0700))
		require.NoError(t, os.WriteFile(filename, data, 0600))
	}
	require.NoError(t, rows.Close())
	require.NoError(t, maintenancegate.RegisterApplicationBoundary(cfg.MaintenanceDirectory, cfg.DatabaseName, cfg.ApplicationVersion, cfg.StorageRoots, cfg.RecoverySecrets))
	manager, err := NewManager(cfg)
	require.NoError(t, err)
	defer manager.Close()
	defer func() {
		tasks, _ := manager.ListTasks()
		for _, task := range tasks {
			if task.StageDatabase != "" {
				require.NoError(t, cfg.dropOwnedStageDatabase(t.Context(), task.StageDatabase))
			}
		}
	}()
	backup, err := manager.CreateProductCatalogBackup("H8-owned-local-acceptance", "BACKUP PRODUCTS "+cfg.SiteID+"/"+cfg.Environment)
	require.NoError(t, err)
	backup = waitForIndependentRecoveryTask(t, manager, backup.ID, 10*time.Minute)
	require.Equal(t, "ready_to_download", backup.State, backup.Error)
	packagePath, err := manager.taskPackagePath(backup.ID)
	require.NoError(t, err)
	packageBytes, err := os.ReadFile(packagePath)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(evidenceDirectory, "temporary-hub-isolated-product-catalog-encrypted-package.bin"), packageBytes, 0600))
	_, beforeFingerprint, _, err := captureDatabaseInventory(t.Context(), database)
	require.NoError(t, err)
	verified := uploadProductCatalogPackageForIntegrationTest(t, manager, packageBytes, 10*time.Minute)
	require.Equal(t, "product_module_isolated_verified", verified.State, verified.Error)
	stage, err := cfg.connectDatabase(t.Context(), verified.StageDatabase)
	require.NoError(t, err)
	var restoredFacts string
	require.NoError(t, stage.QueryRowContext(t.Context(), query, productID).Scan(&restoredFacts))
	require.NoError(t, stage.Close())
	require.JSONEq(t, initialFacts, restoredFacts)
	_, afterFingerprint, _, err := captureDatabaseInventory(t.Context(), database)
	require.NoError(t, err)
	require.Equal(t, beforeFingerprint, afterFingerprint, "isolated restore must not change its source")
	evidence, err := json.MarshalIndent(map[string]any{"state": "passed", "source": "actual Admin-created temporary DEV hub in disposable full backup clone", "product_id": productID, "schema_version": 457, "sales_variants": 3, "encrypted_package_bytes": len(packageBytes), "restored_facts_equal": true, "source_database_preserved": true, "verified_images": verified.ProductCatalogRecovery.VerifiedImageFiles, "live_dev_overwritten": false}, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(evidenceDirectory, "temporary-hub-encrypted-product-catalog-isolated-recovery-result.json"), evidence, 0600))
}
