package testfixtures

import (
	"commerce-platform/internal/domain/axleinterfacecatalog"
	"commerce-platform/internal/domain/product"
	"gorm.io/gorm"
	"testing"
	"time"
)

func SeedVerifiedBicycleAxleInterfaceStandardCatalogForProductTests(t testing.TB, database *gorm.DB) {
	t.Helper()
	if err := database.AutoMigrate(&axleinterfacecatalog.BicycleAxleInterfaceStandard{}, &axleinterfacecatalog.BicycleAxleInterfaceSource{}, &axleinterfacecatalog.StandardStatusEvent{}); err != nil {
		t.Fatal(err)
	}
	for _, fixture := range []struct {
		code, position string
		diameter       float64
		spacing        int
	}{
		{"front_ta_12x100", "front", 12, 100}, {"front_ta_15x100", "front", 15, 100},
		{"front_ta_15x110", "front", 15, 110}, {"rear_ta_12x142", "rear", 12, 142}, {"rear_ta_12x148", "rear", 12, 148},
	} {
		standard := axleinterfacecatalog.BicycleAxleInterfaceStandard{StandardCode: fixture.code, DisplayName: fixture.code, Position: axleinterfacecatalog.Position(fixture.position), AxleType: axleinterfacecatalog.AxleTypeThruAxle, HubOverLocknutDimensionMM: fixture.spacing, DropoutInterfaceDiameterMM: &fixture.diameter, LifecycleStatus: axleinterfacecatalog.LifecycleStatusActive}
		if err := database.Where("standard_code = ?", fixture.code).FirstOrCreate(&standard).Error; err != nil {
			t.Fatal(err)
		}
		now, reviewer := time.Now().UTC(), uint(1)
		source := axleinterfacecatalog.BicycleAxleInterfaceSource{StandardID: standard.ID, SourceType: axleinterfacecatalog.SourceTypeManufacturerDocument, PublisherName: "Test manufacturer", DocumentTitle: "Test-only verified mechanical dimensions", SourceURL: "https://example.invalid/test-fixture.pdf", ReviewStatus: axleinterfacecatalog.SourceReviewStatusVerified, ReviewedFields: []string{"position", "axle_type", "hub_over_locknut_dimension_mm", "dropout_interface_diameter_mm"}, VerifiedAt: &now, VerifiedByUserID: &reviewer}
		if err := database.Create(&source).Error; err != nil {
			t.Fatal(err)
		}
	}
}

func NewVerifiedWheelsetSalesVariantAxleInterfaceSpecificationForProductTests() *product.WheelsetVariantSpecification {
	return &product.WheelsetVariantSpecification{SchemaVersion: 2, FrontWheel: product.WheelsetVariantAxleInterfaceConfiguration{AxleInterfaceStandardCodes: []string{"front_ta_15x110"}}, RearWheel: product.WheelsetVariantAxleInterfaceConfiguration{AxleInterfaceStandardCodes: []string{"rear_ta_12x148"}}}
}
