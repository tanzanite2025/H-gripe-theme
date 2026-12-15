package product

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	productdomain "commerce-platform/internal/domain/product"

	"github.com/gin-gonic/gin"
)

var publicProductCategoryFilterSpecificationSlugs = buildPublicProductCategoryFilterSpecificationSlugSets()

func buildPublicProductCategoryFilterSpecificationSlugSets() map[string]map[string]struct{} {
	wheelsetFilterSlugs := make(map[string]struct{})
	for _, definition := range productdomain.WheelsetProductLevelSpecificationFilterDefinitions() {
		wheelsetFilterSlugs[definition.Slug] = struct{}{}
	}
	axleFilterSlugs := map[string]struct{}{
		productdomain.WheelsetFilterKeyFrontAxle: {},
		productdomain.WheelsetFilterKeyRearAxle:  {},
	}
	wheelSizeFilterSlugs := map[string]struct{}{
		productdomain.WheelsetFilterKeyWheelSize: {},
	}
	tireFilterSlugs := map[string]struct{}{
		productdomain.WheelsetFilterKeyWheelSize:           {},
		productdomain.BicycleTireTubelessSupportFilterSlug: {},
	}

	return map[string]map[string]struct{}{
		"wheelset":        wheelsetFilterSlugs,
		"carbon-wheelset": wheelsetFilterSlugs,
		"carbon-rim":      wheelSizeFilterSlugs,
		"hub":             axleFilterSlugs,
		"tire":            tireFilterSlugs,
	}
}

func validatePublicProductCategoryAndRidingUseFilters(categorySlug, ridingUse string, specFilters map[string][]string) error {
	if len(specFilters) == 0 && strings.TrimSpace(ridingUse) == "" {
		return nil
	}

	categorySlugs := make([]string, 0, 1)
	for _, rawCategorySlug := range strings.Split(categorySlug, ",") {
		if slug := strings.ToLower(strings.TrimSpace(rawCategorySlug)); slug != "" {
			categorySlugs = append(categorySlugs, slug)
		}
	}
	if len(categorySlugs) != 1 {
		return fmt.Errorf("category-specific product filters require exactly one product category")
	}

	categoryFilterSlugs, supportedCategory := publicProductCategoryFilterSpecificationSlugs[categorySlugs[0]]
	if !supportedCategory {
		return fmt.Errorf("category-specific product filters are not available for category %q", categorySlugs[0])
	}
	if strings.TrimSpace(ridingUse) != "" {
		if _, supported := publicProductCategoryRidingUseFilterSlugs[categorySlugs[0]]; !supported {
			return fmt.Errorf("riding-use filters are not available for category %q", categorySlugs[0])
		}
	}
	for rawFilterSlug := range specFilters {
		filterSlug := strings.ToLower(strings.TrimSpace(rawFilterSlug))
		if _, supported := categoryFilterSlugs[filterSlug]; !supported {
			return fmt.Errorf("specification filter %q does not belong to category %q", filterSlug, categorySlugs[0])
		}
	}
	return nil
}

var publicProductCategoryRidingUseFilterSlugs = map[string]struct{}{
	"wheelset": {}, "carbon-wheelset": {}, "carbon-rim": {}, "tire": {},
}

func parseAndValidatePublicProductCategoryFilters(c *gin.Context) (map[string][]string, error) {
	specFilters, err := parseSpecFilterQuery(c)
	if err != nil {
		return nil, err
	}
	if err := validatePublicProductCategoryAndRidingUseFilters(
		strings.Join(c.QueryArray("product_category"), ","), c.Query("riding_use"), specFilters,
	); err != nil {
		return nil, err
	}
	return specFilters, nil
}

func parseOptionalMinorQuery(c *gin.Context, key string) *int64 {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return nil
	}

	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil
	}
	return &value
}

func parseSpecFilterQuery(c *gin.Context) (map[string][]string, error) {
	filters := make(map[string][]string)
	query := c.Request.URL.Query()

	for key, values := range query {
		switch {
		case key == "attributes":
			for _, raw := range values {
				if err := mergeAttributeJSON(filters, raw); err != nil {
					return nil, err
				}
			}
		case strings.HasPrefix(key, "attributes["):
			slug := strings.TrimPrefix(key, "attributes[")
			switch {
			case strings.HasSuffix(slug, "][]"):
				slug = strings.TrimSuffix(slug, "][]")
			case strings.HasSuffix(slug, "]"):
				slug = strings.TrimSuffix(slug, "]")
			default:
				return nil, fmt.Errorf("malformed product specification filter parameter %q", key)
			}
			if strings.TrimSpace(slug) == "" {
				return nil, fmt.Errorf("product specification filter name cannot be empty")
			}
			appendSpecFilterValues(filters, slug, values)
		case strings.HasPrefix(key, "attributes."):
			slug := strings.TrimPrefix(key, "attributes.")
			slug = strings.TrimSuffix(slug, "[]")
			if strings.TrimSpace(slug) == "" {
				return nil, fmt.Errorf("product specification filter name cannot be empty")
			}
			appendSpecFilterValues(filters, slug, values)
		}
	}

	return filters, nil
}

func mergeAttributeJSON(filters map[string][]string, raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	var rawValuesBySlug map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &rawValuesBySlug); err != nil || rawValuesBySlug == nil {
		return fmt.Errorf("product specification filters must be a JSON object")
	}

	for rawSlug, rawValues := range rawValuesBySlug {
		slug := strings.ToLower(strings.TrimSpace(rawSlug))
		if slug == "" {
			return fmt.Errorf("product specification filter name cannot be empty")
		}

		var listValues []string
		if err := json.Unmarshal(rawValues, &listValues); err == nil {
			appendSpecFilterValues(filters, slug, listValues)
			continue
		}

		var singleValue string
		if err := json.Unmarshal(rawValues, &singleValue); err != nil {
			return fmt.Errorf("product specification filter %q must have a string or an array of strings", slug)
		}
		appendSpecFilterValues(filters, slug, []string{singleValue})
	}
	return nil
}

func appendSpecFilterValues(filters map[string][]string, slug string, values []string) {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if slug == "" {
		return
	}
	if _, exists := filters[slug]; !exists {
		filters[slug] = []string{}
	}

	for _, raw := range values {
		for _, part := range strings.Split(raw, ",") {
			value := strings.TrimSpace(part)
			if value == "" {
				continue
			}
			filters[slug] = append(filters[slug], value)
		}
	}
}
