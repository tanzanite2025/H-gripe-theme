package service

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/repository"
	"github.com/stretchr/testify/require"
)

func TestHubTranslationCopyReloadsCurrentRootSeriesAndSalesVariantFacts(t *testing.T) {
	for _, copyFromTranslation := range []bool{false, true} {
		t.Run(fmt.Sprintf("copy_from_translation_%t", copyFromTranslation), func(t *testing.T) {
			database, productService := newTestProductService(t)
			root, err := productService.CreateAdminProduct(createHubDedicatedProductServiceTestInput(t, database))
			require.NoError(t, err)
			staleSource := root
			if copyFromTranslation {
				staleSource, _, err = productService.CopyAdminProductTranslation(root.ID, "zh_cn")
				require.NoError(t, err)
			}
			encoded, err := json.Marshal(root.Variants[0].HubVariantSpecification)
			require.NoError(t, err)
			var updatedSpecification product.HubVariantSpecification
			require.NoError(t, json.Unmarshal(encoded, &updatedSpecification))
			updatedSpecification.Model = "Current front model"
			updatedSpecification.RidingUses = []string{"gravel"}
			updatedSpecification.FrontHub.WeightG = hubDedicatedTestFloat64Pointer(146)
			rootVariant := root.Variants[0]
			updatedRoot, err := productService.UpdateAdminProduct(root.ID, ProductUpdateInput{
				UpdateHubSpecification: true, HubSpecification: &product.HubSpecification{SchemaVersion: 2, SeriesName: "Current canonical series"},
				UpdateVariants: true, Variants: []ProductVariantInput{{ID: &rootVariant.ID, SKU: rootVariant.SKU, PriceMinor: 20000, Stock: 9, IsDefault: true, HubVariantSpecification: &updatedSpecification, ManufacturerProductIdentifier: "CURRENT-FRONT-MPN", StandardProductIdentifier: rootVariant.StandardProductIdentifier}},
			})
			require.NoError(t, err)
			target := &product.Product{ProductType: product.ProductTypeHub, HubSpecification: staleSource.HubSpecification, ProductCategoryID: root.ProductCategoryID, ParentID: &root.ID, MerchantProductIdentifier: root.MerchantProductIdentifier, Name: "French translated hub", Slug: "french-hub-transactional-copy", Locale: "fr", Currency: "USD", Status: "inactive"}
			require.NoError(t, repository.NewProductRepository(database).CreateTranslatedCopy(staleSource, target, map[uint]string{staleSource.Variants[0].ID: "CURRENT-HUB-FRENCH"}))

			var storedSeries string
			require.NoError(t, database.Raw("SELECT hub_specification FROM products WHERE id=?", target.ID).Scan(&storedSeries).Error)
			var series product.HubSpecification
			require.NoError(t, json.Unmarshal([]byte(storedSeries), &series))
			require.Equal(t, *updatedRoot.HubSpecification, series)
			var storedVariant struct {
				HubVariantSpecification       string
				ManufacturerProductIdentifier string
				MasterVariantID               uint
				Stock                         int
			}
			require.NoError(t, database.Raw("SELECT hub_variant_specification,manufacturer_product_identifier,master_variant_id,stock FROM product_variants WHERE product_id=?", target.ID).Scan(&storedVariant).Error)
			var specification product.HubVariantSpecification
			require.NoError(t, json.Unmarshal([]byte(storedVariant.HubVariantSpecification), &specification))
			require.Equal(t, updatedSpecification, specification)
			require.Equal(t, "CURRENT-FRONT-MPN", storedVariant.ManufacturerProductIdentifier)
			require.Equal(t, rootVariant.ID, storedVariant.MasterVariantID)
			require.Zero(t, storedVariant.Stock, "a translation must not create inventory")

			var beforeEditorialUpdate, afterEditorialUpdate struct{ UpdatedAt time.Time }
			require.NoError(t, database.Raw("SELECT updated_at FROM product_variants WHERE product_id=?", target.ID).Scan(&beforeEditorialUpdate).Error)
			name := "Editorial series title correction"
			_, err = productService.UpdateAdminProduct(root.ID, ProductUpdateInput{Name: &name})
			require.NoError(t, err)
			require.NoError(t, database.Raw("SELECT updated_at FROM product_variants WHERE product_id=?", target.ID).Scan(&afterEditorialUpdate).Error)
			require.Equal(t, beforeEditorialUpdate, afterEditorialUpdate, "editorial changes must not rewrite translated SKU facts")
		})
	}
}
