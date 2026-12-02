package repository

import (
	"testing"

	"commerce-platform/internal/domain/order"

	"github.com/stretchr/testify/require"
)

func TestHubOrderDeclarationIdentifiersUseRecordedSKUAndRequireSnapshotEvidence(t *testing.T) {
	item := order.OrderItem{ID: 8, ConfigurationSnapshotData: []byte(`{"hub_variant_specification":{"schema_version":3,"sales_unit":"rear_hub","model":"Recorded rear model","riding_uses":["road"],"rear_hub":{"axle_interface_standard_codes":["rear_ta_12x142"],"brake_interface":"center_lock","spoke_hole_count":24,"spoke_head_style":"j_bend","drive_interface":"freehub","freehub_body":"HG"}},"manufacturer_product_identifier":"RECORDED-REAR-MPN","standard_product_identifier":"4006381333931"}`)}
	identifiers, err := readHubOrderSalesVariantDeclarationIdentifiersFromSnapshot(item)
	require.NoError(t, err)
	require.Equal(t, "RECORDED-REAR-MPN", identifiers.ManufacturerProductIdentifier)
	require.Equal(t, "4006381333931", identifiers.StandardProductIdentifier)
	item.ConfigurationSnapshotData = []byte(`{}`)
	_, err = readHubOrderSalesVariantDeclarationIdentifiersFromSnapshot(item)
	require.ErrorContains(t, err, "requires its recorded SKU")
}
