package product

import (
	productdomain "commerce-platform/internal/domain/product"
)

func productRidingUseDisplayLabels(codes []string, locale string, configuredLabels map[string]string) []string {
	labels := make([]string, 0, len(codes))
	for _, code := range codes {
		if label, exists := configuredLabels[code]; exists && label != "" {
			labels = append(labels, label)
			continue
		}
		labels = append(labels, productdomain.ProductRidingUseDisplayLabels([]string{code}, locale)...)
	}
	return labels
}
