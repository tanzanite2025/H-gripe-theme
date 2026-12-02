package service

import (
	"encoding/json"
	"fmt"
	"testing"

	outboxdomain "commerce-platform/internal/domain/outbox"
	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/repository"
	"github.com/stretchr/testify/require"
)

func TestHubSourceFactsRefreshTranslatedSeriesIdentifiersCachesAndMerchantEvents(t *testing.T) {
	for _, transactional := range []bool{false, true} {
		t.Run(fmt.Sprintf("transactional_outbox_%t", transactional), func(t *testing.T) {
			database, productService := newTestProductService(t)
			source, err := productService.CreateAdminProduct(createHubDedicatedProductServiceTestInput(t, database))
			require.NoError(t, err)
			translated, _, err := productService.CopyAdminProductTranslation(source.ID, "zh_cn")
			require.NoError(t, err)
			merchantPublisher := &recordingMerchantProductEventPublisher{}
			productService.ConfigureMerchantEventPublisher(merchantPublisher)
			if transactional {
				require.NoError(t, database.AutoMigrate(&outboxdomain.Event{}))
				manager := repository.NewTxManager(database, nil, repository.NewProductRepository(database), nil, nil, nil)
				manager.ConfigureOutboxRepository(repository.NewOutboxRepository(database))
				productService.ConfigureTxManager(manager)
			}
			cacheRecorder := &recordingProductDetailCache{}
			productService.productCacheInvalidator = NewProductDetailCacheInvalidator(&fakeProductCacheIdentityRepository{productsByID: map[uint]product.Product{source.ID: *source, translated.ID: *translated}}, cacheRecorder)
			_, err = productService.UpdateAdminProduct(source.ID, ProductUpdateInput{UpdateHubSpecification: true, HubSpecification: &product.HubSpecification{SchemaVersion: 2, SeriesName: "Corrected series"}})
			require.NoError(t, err)
			variant := source.Variants[0]
			variant.HubVariantSpecification.Model = "Corrected front model"
			variant.HubVariantSpecification.FrontHub.WeightG = hubDedicatedTestFloat64Pointer(145)
			_, err = productService.UpdateAdminProduct(source.ID, ProductUpdateInput{UpdateVariants: true, Variants: []ProductVariantInput{{ID: &variant.ID, SKU: variant.SKU, PriceMinor: variant.PriceMinor, Stock: variant.Stock, IsDefault: true, HubVariantSpecification: variant.HubVariantSpecification, ManufacturerProductIdentifier: "CORRECTED-MPN", StandardProductIdentifier: variant.StandardProductIdentifier}}})
			require.NoError(t, err)
			translatedReadback, err := productService.GetAdminProduct(translated.ID)
			require.NoError(t, err)
			require.Equal(t, "Corrected series", translatedReadback.HubSpecification.SeriesName)
			require.Equal(t, "Corrected front model", translatedReadback.Variants[0].HubVariantSpecification.Model)
			require.Equal(t, "CORRECTED-MPN", translatedReadback.Variants[0].ManufacturerProductIdentifier)
			require.Equal(t, variant.Stock, translatedReadback.Variants[0].Stock)
			require.Contains(t, cacheRecorder.deletedKeys, productSlugCacheKey(translated.Slug, translated.Locale))
			for _, reason := range []string{"product_hub_specification_changed", "product_variants_changed"} {
				var notifiedProducts []uint
				if transactional {
					var events []outboxdomain.Event
					require.NoError(t, database.Where("event_type IN ?", []string{outboxdomain.EventTypeMerchantProductUpsert, outboxdomain.EventTypeMerchantProductWithdraw}).Find(&events).Error)
					for _, event := range events {
						var payload outboxdomain.MerchantProductSyncPayload
						require.NoError(t, json.Unmarshal(event.Payload, &payload))
						if payload.Reason == reason {
							notifiedProducts = append(notifiedProducts, payload.ProductID)
						}
					}
				} else {
					for _, event := range merchantPublisher.events {
						if event.reason == reason {
							notifiedProducts = append(notifiedProducts, event.productID)
						}
					}
				}
				require.ElementsMatch(t, []uint{source.ID, translated.ID}, notifiedProducts)
			}
			if transactional {
				require.NoError(t, database.Exec(`CREATE TRIGGER reject_hub_translation_merchant_update BEFORE INSERT ON outbox_events WHEN NEW.event_type = 'merchant.product_upsert' BEGIN SELECT RAISE(ABORT, 'simulated hub Merchant failure'); END`).Error)
				_, err = productService.UpdateAdminProduct(source.ID, ProductUpdateInput{UpdateHubSpecification: true, HubSpecification: &product.HubSpecification{SchemaVersion: 2, SeriesName: "Must roll back"}})
				require.ErrorContains(t, err, "simulated hub Merchant failure")
				for _, id := range []uint{source.ID, translated.ID} {
					unchanged, readError := productService.GetAdminProduct(id)
					require.NoError(t, readError)
					require.Equal(t, "Corrected series", unchanged.HubSpecification.SeriesName)
				}
			}
		})
	}
}
