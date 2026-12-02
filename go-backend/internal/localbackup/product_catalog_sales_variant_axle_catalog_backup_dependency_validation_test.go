package localbackup

import (
	"encoding/json"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestProductCatalogBackupChecksSharedAxleCodesBeforeAnyRestoreWrites(t *testing.T) {
	for _, scenario := range []struct {
		name, position, status string
		verified, rejected     bool
	}{
		{"active verified reference", "front", "active", true, false},
		{"existing retired reference", "front", "retired", true, false},
		{"wrong position", "rear", "active", true, true},
		{"withdrawn reference", "front", "withdrawn", true, true},
		{"missing evidence", "front", "active", false, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			database, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer database.Close()
			mock.ExpectBegin()
			transaction, err := database.Begin()
			require.NoError(t, err)
			snapshot := productCatalogModuleSnapshot{Tables: map[string]businessModuleCompleteTableSnapshot{
				"products":         {Rows: []json.RawMessage{json.RawMessage(`{"id":1,"product_type":"hub","hub_specification":{"schema_version":2,"series_name":"Test series"}}`)}},
				"product_variants": {Rows: []json.RawMessage{json.RawMessage(`{"id":1,"product_id":1,"hub_variant_specification":{"schema_version":3,"sales_unit":"front_hub","model":"Test model","riding_uses":["road"],"front_hub":{"axle_interface_standard_codes":["front_ta_15x110"],"brake_interface":"center_lock","spoke_hole_count":24,"spoke_head_style":"j_bend"}}}`)}},
			}}
			mock.ExpectQuery(`SELECT standard.position`).WithArgs("front_ta_15x110").WillReturnRows(sqlmock.NewRows([]string{"position", "status", "facts", "verified"}).AddRow(scenario.position, scenario.status, "{}", scenario.verified))
			dependencies := map[string]productCatalogExternalDependency{}
			err = captureProductCatalogSalesVariantAxleStandardDependencies(t.Context(), transaction, &snapshot, dependencies)
			if scenario.rejected {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Len(t, dependencies, 1)
			}
			mock.ExpectRollback()
			require.NoError(t, transaction.Rollback())
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
