package service

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"commerce-platform/internal/domain/product"
)

// Product identifiers are carrier-independent catalog data. Never manufacture
// an identifier from a SKU or copy the merchant identifier into the factory code.
func normalizeAndValidateRequiredProductIdentifiers(record *product.Product) error {
	if record.ProductType == product.ProductTypeHub && (strings.TrimSpace(record.ManufacturerProductIdentifier) != "" || strings.TrimSpace(record.StandardProductIdentifier) != "") {
		return fmt.Errorf("%w: hub manufacturer and standard identifiers belong to individual SKUs", ErrProductCustomsInfoInvalid)
	}
	identifiersRequired := strings.TrimSpace(record.Status) != "inactive" || (record.ProductType != product.ProductTypeSpoke && record.ProductType != product.ProductTypeSpokeNipple && record.ProductType != product.ProductTypeCarbonRim)
	fields := []struct {
		value    *string
		label    string
		required bool
	}{
		{&record.MerchantProductIdentifier, "商家产品识别码（MPID）", identifiersRequired},
		{&record.ManufacturerProductIdentifier, "制造商产品识别码（NSPID）", identifiersRequired && record.ProductType != product.ProductTypeHub},
		{&record.StandardProductIdentifier, "国际标准商品编码（SPID）", false},
	}
	for _, field := range fields {
		*field.value = strings.TrimSpace(*field.value)
		if field.required && *field.value == "" {
			return fmt.Errorf("%w: 请填写%s", ErrProductCustomsInfoInvalid, field.label)
		}
		if utf8.RuneCountInString(*field.value) > 70 {
			return fmt.Errorf("%w: %s不能超过 70 个字符", ErrProductCustomsInfoInvalid, field.label)
		}
	}
	if (record.ProductType == product.ProductTypeWheelset || record.ProductType == product.ProductTypeSpoke || record.ProductType == product.ProductTypeSpokeNipple) && record.StandardProductIdentifier != "" && !product.IsValidGS1GlobalTradeItemNumber(record.StandardProductIdentifier) {
		return fmt.Errorf("%w: EAN/GTIN must be a valid 8-, 12-, 13-, or 14-digit GS1 identifier with a correct check digit", ErrProductCustomsInfoInvalid)
	}
	return nil
}
