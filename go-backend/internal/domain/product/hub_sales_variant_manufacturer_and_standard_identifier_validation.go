package product

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func NormalizeAndValidateHubSalesVariantIdentifiers(variant *ProductVariant) error {
	variant.ManufacturerProductIdentifier = strings.TrimSpace(variant.ManufacturerProductIdentifier)
	variant.StandardProductIdentifier = strings.TrimSpace(variant.StandardProductIdentifier)
	if utf8.RuneCountInString(variant.ManufacturerProductIdentifier) > 70 || utf8.RuneCountInString(variant.StandardProductIdentifier) > 70 {
		return fmt.Errorf("hub SKU identifiers must not exceed 70 characters")
	}
	if variant.StandardProductIdentifier != "" && !IsValidGS1GlobalTradeItemNumber(variant.StandardProductIdentifier) {
		return fmt.Errorf("hub SKU GTIN must be a valid GS1 identifier with a correct check digit")
	}
	return nil
}
