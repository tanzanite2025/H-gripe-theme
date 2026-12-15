package repository

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"commerce-platform/internal/domain/product"

	"gorm.io/gorm"
)

func wheelsetSpecificationJSONPathExpression(path []string, dialect string) string {
	if dialect == "postgres" {
		return fmt.Sprintf("products.wheelset_specification #>> '{%s}'", strings.Join(path, ","))
	}
	return fmt.Sprintf("json_extract(products.wheelset_specification, '$.%s')", strings.Join(path, "."))
}

func wheelsetSpecificationFilterUsesCaseInsensitiveWheelSizeComparison(slug string) bool {
	switch slug {
	case product.WheelsetFilterKeyWheelSize, product.WheelsetFilterKeyFrontWheelSize, product.WheelsetFilterKeyRearWheelSize:
		return true
	default:
		return false
	}
}

func wheelsetSpecificationFilterSQLCondition(definition product.WheelsetSpecificationFilterDefinition, values []string, dialect string) (string, []interface{}) {
	valueConditions := make([]string, 0, len(values))
	args := []interface{}{product.ProductTypeWheelset}
	pathExpressions := make([]string, 0, len(definition.JSONPaths))
	for _, path := range definition.JSONPaths {
		pathExpressions = append(pathExpressions, wheelsetSpecificationJSONPathExpression(path, dialect))
	}

	for _, value := range values {
		pathConditions := make([]string, 0, len(pathExpressions))
		for _, pathExpression := range pathExpressions {
			if wheelsetSpecificationFilterUsesCaseInsensitiveWheelSizeComparison(definition.Slug) {
				pathConditions = append(pathConditions, "LOWER(TRIM("+pathExpression+")) = LOWER(?)")
			} else {
				pathConditions = append(pathConditions, pathExpression+" = ?")
			}
			args = append(args, value)
		}
		joinOperator := " OR "
		if definition.RequiresSameValueInPaths {
			joinOperator = " AND "
		}
		valueConditions = append(valueConditions, "("+strings.Join(pathConditions, joinOperator)+")")
	}

	return "(products.product_type = ? AND products.wheelset_specification IS NOT NULL AND (" + strings.Join(valueConditions, " OR ") + "))", args
}

func carbonRimWheelSizeFilterSQLCondition(values []string, dialect string) (string, []interface{}) {
	wheelSizeExpression := "json_extract(products.carbon_rim_specification, '$.wheel_size')"
	if dialect == "postgres" {
		wheelSizeExpression = "products.carbon_rim_specification ->> 'wheel_size'"
	}

	valueConditions := make([]string, 0, len(values))
	arguments := make([]interface{}, 0, len(values)+1)
	arguments = append(arguments, product.ProductTypeCarbonRim)
	for _, value := range values {
		valueConditions = append(valueConditions, "LOWER(TRIM("+wheelSizeExpression+")) = LOWER(?)")
		arguments = append(arguments, value)
	}

	return "(products.product_type = ? AND products.carbon_rim_specification IS NOT NULL AND (" + strings.Join(valueConditions, " OR ") + "))", arguments
}

const publicBicycleTireFilterSpecificationSQL = `COALESCE((
	SELECT source_tire.bicycle_tire_specification
	FROM products source_tire
	WHERE source_tire.id = products.parent_id
	  AND source_tire.product_type = 'bicycle_tire'
	  AND source_tire.deleted_at IS NULL
), products.bicycle_tire_specification)`

const bicycleTireTubelessSupportFilterSlug = product.BicycleTireTubelessSupportFilterSlug

func bicycleTireSealSQLExpression(dialect string) string {
	if dialect == "postgres" {
		return publicBicycleTireFilterSpecificationSQL + " ->> 'seal'"
	}
	return "json_extract(" + publicBicycleTireFilterSpecificationSQL + ", '$.seal')"
}

func bicycleTireETRTOWheelDiameterSQLExpression(dialect string) string {
	if dialect == "postgres" {
		return "substring(TRIM(" + publicBicycleTireFilterSpecificationSQL + " ->> 'etrto') FROM '^[1-9][0-9]{1,2}-([1-9][0-9]{2})$')"
	}
	etrto := "TRIM(json_extract(" + publicBicycleTireFilterSpecificationSQL + ", '$.etrto'))"
	return "CASE WHEN " + etrto + " GLOB '[1-9][0-9]-[1-9][0-9][0-9]' OR " +
		etrto + " GLOB '[1-9][0-9][0-9]-[1-9][0-9][0-9]' THEN substr(" + etrto + ", -3) END"
}

func wheelsetSpecificationFilterValuesFromJSON(rawJSON []byte, definition product.WheelsetSpecificationFilterDefinition) []string {
	var object map[string]interface{}
	if err := json.Unmarshal(rawJSON, &object); err != nil {
		return nil
	}

	valuesByPath := make([]string, 0, len(definition.JSONPaths))
	for _, path := range definition.JSONPaths {
		var current interface{} = object
		for _, segment := range path {
			properties, ok := current.(map[string]interface{})
			if !ok {
				current = nil
				break
			}
			current = properties[segment]
		}
		value, ok := current.(string)
		if !ok || strings.TrimSpace(value) == "" {
			valuesByPath = append(valuesByPath, "")
			continue
		}
		valuesByPath = append(valuesByPath, strings.TrimSpace(value))
	}

	if definition.RequiresSameValueInPaths {
		if len(valuesByPath) == 0 || valuesByPath[0] == "" {
			return nil
		}
		for _, value := range valuesByPath[1:] {
			if wheelsetSpecificationFilterUsesCaseInsensitiveWheelSizeComparison(definition.Slug) {
				if !strings.EqualFold(value, valuesByPath[0]) {
					return nil
				}
				continue
			}
			if value != valuesByPath[0] {
				return nil
			}
		}
		return []string{valuesByPath[0]}
	}

	result := make([]string, 0, len(valuesByPath))
	for _, value := range valuesByPath {
		if value != "" {
			result = append(result, value)
		}
	}
	return normalizeSpecFilterValues(result)
}

func applyProductSpecFilters(query *gorm.DB, specFilters map[string][]string, dialect string) (*gorm.DB, error) {
	slugs := make([]string, 0, len(specFilters))
	valuesBySlug := make(map[string][]string, len(specFilters))
	for rawSlug, rawValues := range specFilters {
		slug := strings.TrimSpace(rawSlug)
		values := normalizeSpecFilterValues(rawValues)
		if slug == "" || len(values) == 0 {
			continue
		}
		slugs = append(slugs, slug)
		valuesBySlug[slug] = values
	}
	sort.Strings(slugs)

	definitionsBySlug := make(map[string]product.WheelsetSpecificationFilterDefinition)
	for _, definition := range product.WheelsetProductLevelSpecificationFilterDefinitions() {
		definitionsBySlug[definition.Slug] = definition
	}
	if condition, arguments := salesVariantAxleInterfaceCatalogFilterSQL("sales_variant", specFilters, dialect); condition != "" {
		query = query.Where("products.product_type IN ?", []string{product.ProductTypeHub, product.ProductTypeWheelset}).Where("EXISTS (SELECT 1 FROM product_variants sales_variant WHERE sales_variant.product_id=products.id AND sales_variant.deleted_at IS NULL AND sales_variant.is_active=TRUE AND "+condition+")", arguments...)
	}
	for _, slug := range slugs {
		if slug == product.WheelsetFilterKeyFrontAxle || slug == product.WheelsetFilterKeyRearAxle {
			continue
		}
		values := valuesBySlug[slug]
		if slug == bicycleTireTubelessSupportFilterSlug {
			if !slices.Contains(values, "true") {
				query = query.Where("1 = 0")
				continue
			}
			seal := "REPLACE(LOWER(TRIM(" + bicycleTireSealSQLExpression(dialect) + ")), '-', ' ')"
			query = query.Where("products.product_type = ? AND "+seal+" IN ?", product.ProductTypeBicycleTire,
				[]string{"tle", "tlr", "tubeless", "tubeless easy", "tubeless ready"})
			continue
		}
		definition, known := definitionsBySlug[slug]
		if !known {
			query = query.Where("1 = 0")
			continue
		}
		condition, args := wheelsetSpecificationFilterSQLCondition(definition, values, dialect)
		if slug == product.WheelsetFilterKeyWheelSize {
			carbonRimCondition, carbonRimArguments := carbonRimWheelSizeFilterSQLCondition(values, dialect)
			tireCondition := "(products.product_type = ? AND (" + bicycleTireETRTOWheelDiameterSQLExpression(dialect) + ") IN ?)"
			args = append(args, carbonRimArguments...)
			args = append(args, product.ProductTypeBicycleTire, product.BicycleTireWheelDiameterFilterValues(values))
			query = query.Where("("+condition+" OR "+carbonRimCondition+" OR "+tireCondition+")", args...)
			continue
		}
		query = query.Where(condition, args...)
	}
	return query, nil
}

func productRidingUseJSONArrayContainsExpression(jsonColumn string, dialect string) string {
	if dialect == "postgres" {
		return fmt.Sprintf(`EXISTS (
			SELECT 1
			FROM jsonb_array_elements_text(COALESCE(%s -> 'riding_uses', '[]'::jsonb)) AS product_riding_use_codes(value)
			WHERE LOWER(TRIM(product_riding_use_codes.value)) = LOWER(?)
		)`, jsonColumn)
	}

	return fmt.Sprintf(`EXISTS (
		SELECT 1
		FROM json_each(COALESCE(json_extract(%s, '$.riding_uses'), '[]')) AS product_riding_use_codes
		WHERE LOWER(TRIM(CAST(product_riding_use_codes.value AS TEXT))) = LOWER(?)
	)`, jsonColumn)
}

func applyProductRidingUseFilter(query *gorm.DB, rawRidingUse string, dialect string) *gorm.DB {
	ridingUses := strings.Split(rawRidingUse, ",")
	uniqueRidingUses := make([]string, 0, len(ridingUses))
	seenRidingUses := make(map[string]struct{}, len(ridingUses))
	for _, ridingUse := range ridingUses {
		ridingUse = strings.TrimSpace(ridingUse)
		if ridingUse == "" {
			continue
		}
		if _, exists := seenRidingUses[ridingUse]; exists {
			continue
		}
		seenRidingUses[ridingUse] = struct{}{}
		uniqueRidingUses = append(uniqueRidingUses, ridingUse)
	}
	if len(uniqueRidingUses) == 0 {
		return query
	}

	carbonRimCondition := productRidingUseJSONArrayContainsExpression("products.carbon_rim_specification", dialect)
	bicycleTireCondition := productRidingUseJSONArrayContainsExpression(publicBicycleTireFilterSpecificationSQL, dialect)
	wheelsetCondition := productRidingUseJSONArrayContainsExpression("products.wheelset_specification", dialect)
	hubVariantCondition := productRidingUseJSONArrayContainsExpression("product_riding_use_variant.hub_variant_specification", dialect)
	conditions := make([]string, 0, len(uniqueRidingUses))
	arguments := make([]any, 0, len(uniqueRidingUses)*8)
	for _, ridingUse := range uniqueRidingUses {
		conditions = append(conditions, `(
			(products.product_type = ? AND products.carbon_rim_specification IS NOT NULL AND `+carbonRimCondition+`)
			OR (products.product_type = ? AND `+bicycleTireCondition+`)
			OR (products.product_type = ? AND products.wheelset_specification IS NOT NULL AND `+wheelsetCondition+`)
			OR (products.product_type = ? AND EXISTS (
				SELECT 1
				FROM product_variants product_riding_use_variant
				WHERE product_riding_use_variant.product_id = products.id
				  AND product_riding_use_variant.deleted_at IS NULL
				  AND product_riding_use_variant.is_active = TRUE
				  AND product_riding_use_variant.hub_variant_specification IS NOT NULL
				  AND `+hubVariantCondition+`
			))
		)`)
		arguments = append(arguments,
			product.ProductTypeCarbonRim, ridingUse,
			product.ProductTypeBicycleTire, ridingUse,
			product.ProductTypeWheelset, ridingUse,
			product.ProductTypeHub, ridingUse,
		)
	}
	return query.Where("("+strings.Join(conditions, " OR ")+")", arguments...)
}
