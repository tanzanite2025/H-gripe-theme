package service

import (
	"fmt"

	"commerce-platform/internal/domain/product"
)

func (s *ProductService) enqueueMerchantProductUpsert(item *product.Product, reason string) error {
	if s == nil {
		return nil
	}
	return enqueueMerchantProductUpsertWithPublisher(s.merchantEvents, item, reason)
}

func enqueueMerchantProductUpsertWithPublisher(publisher MerchantProductEventPublisher, item *product.Product, reason string) error {
	if publisher == nil || item == nil {
		return nil
	}
	return publisher.EnqueueProductUpsert(item.ID, reason)
}

func (s *ProductService) enqueueMerchantProductWithdraw(item *product.Product, reason string) error {
	if s == nil {
		return nil
	}
	return enqueueMerchantProductWithdrawWithPublisher(s.merchantEvents, item, reason)
}

func enqueueMerchantProductWithdrawWithPublisher(publisher MerchantProductEventPublisher, item *product.Product, reason string) error {
	if publisher == nil || item == nil {
		return nil
	}
	return publisher.EnqueueProductWithdraw(item.ID, reason)
}

func (s *ProductService) enqueueMerchantProductChange(item *product.Product, reason string) error {
	return enqueueMerchantProductChangeWithPublisher(s.merchantEvents, item, reason)
}

func enqueueMerchantProductChangeWithPublisher(publisher MerchantProductEventPublisher, item *product.Product, reason string) error {
	if item == nil {
		return nil
	}
	if item.Status == "active" {
		return enqueueMerchantProductUpsertWithPublisher(publisher, item, reason)
	}
	return enqueueMerchantProductWithdrawWithPublisher(publisher, item, reason)
}

func enqueueMerchantProductTranslationGroupChangesWithPublisher(
	publisher MerchantProductEventPublisher,
	translations []product.ProductTranslation,
	reason string,
) error {
	if publisher == nil {
		return nil
	}
	for _, translation := range translations {
		if translation.Status == "active" {
			if err := publisher.EnqueueProductUpsert(translation.ID, reason); err != nil {
				return err
			}
			continue
		}
		if err := publisher.EnqueueProductWithdraw(translation.ID, reason); err != nil {
			return err
		}
	}
	return nil
}

func merchantProductSourceChangeReason(input ProductUpdateInput) string {
	switch {
	case input.Status != nil:
		return "product_status_changed"
	case input.UpdateCarbonSpokeSpecification:
		return "product_carbon_spoke_specification_changed"
	case input.UpdateSpokeNippleSpecification:
		return "product_spoke_nipple_specification_changed"
	case input.UpdateSpokeSpecification:
		return "product_spoke_specification_changed"
	case input.UpdateHubSpecification:
		return "product_hub_specification_changed"
	case input.UpdateVariants:
		return "product_variants_changed"
	case input.UpdateMedia:
		return "product_media_changed"
	case input.Name != nil:
		return "product_name_changed"
	case input.Slug != nil:
		return "product_slug_changed"
	case input.Description != nil || input.ShortDesc != nil:
		return "product_description_changed"
	case input.UpdateBrandID:
		return "product_brand_changed"
	case input.UpdateCurrency:
		return "product_currency_changed"
	case input.UpdateFulfillmentMode:
		return "product_fulfillment_mode_changed"
	default:
		return "product_source_changed"
	}
}

func merchantProductUpdateAffectsChannel(input ProductUpdateInput) bool {
	return input.UpdateCarbonRimSpecification || input.UpdateWheelsetSpecification || input.UpdateHubSpecification || input.UpdateSpokeSpecification || input.UpdateSpokeNippleSpecification || input.UpdateCarbonSpokeSpecification || input.Status != nil ||
		input.Name != nil ||
		input.Slug != nil ||
		input.Description != nil ||
		input.ShortDesc != nil ||
		input.UpdateBrandID ||
		input.UpdateCurrency ||
		input.UpdateFulfillmentMode ||
		input.UpdateVariants ||
		input.UpdateMedia ||
		input.UpdateAfterSalesTemplateID ||
		input.UpdatePackagingTemplateID
}

func merchantProductCoreChanged(previous, next *product.Product) bool {
	if previous == nil || next == nil {
		return true
	}
	return previous.SKU != next.SKU ||
		!uintPointerEqual(previous.BrandID, next.BrandID) ||
		previous.Name != next.Name ||
		previous.Slug != next.Slug ||
		previous.Description != next.Description ||
		previous.ShortDesc != next.ShortDesc ||
		previous.Currency != next.Currency ||
		previous.FulfillmentMode != next.FulfillmentMode ||
		previous.PriceMinor != next.PriceMinor ||
		previous.Stock != next.Stock ||
		previous.Status != next.Status
}

func int64PointerEqual(left, right *int64) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func uintPointerEqual(left, right *uint) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func requireMerchantEvent(err error, item *product.Product, reason string) error {
	if err == nil {
		return nil
	}
	if item == nil {
		return err
	}
	return fmt.Errorf("product %d saved but Merchant event was not queued: %w", item.ID, err)
}
