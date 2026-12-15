package repository

import (
	"encoding/json"
	"sort"
	"strings"

	"commerce-platform/internal/domain/product"
)

type ProductCategoryFilterableSpecification struct {
	Slug      string   `json:"slug"`
	Name      string   `json:"name"`
	FieldType string   `json:"field_type"`
	Unit      string   `json:"unit"`
	Options   []string `json:"options"`
	Values    []string `json:"values"`
}

type PublicProductCategoryFilterOptions struct {
	Specifications   []ProductCategoryFilterableSpecification `json:"specifications"`
	RidingUseCodes   []string                                 `json:"riding_use_codes"`
	WheelSizeOptions []product.ProductWheelSizeFilterOption   `json:"wheel_size_options"`
}

type productCategoryFilterContext struct {
	CategoryIDs               []uint
	CategorySlugs             []string
	ProductIDs                []uint
	ProductIDsByType          map[string][]uint
	WheelsetSpecificationJSON [][]byte
	CarbonRimProducts         []product.Product
	HubVariantSpecifications  []product.ProductVariant
	BicycleTireSpecifications []bicycleTireCategoryFilterSpecification
}

type bicycleTireCategoryFilterSpecification struct {
	BicycleTireSpecification *product.BicycleTireSpecification `gorm:"serializer:json"`
}

type productCategoryFilterProduct struct {
	ID          uint
	ProductType string
}

func (r *ProductRepository) ListFilterableSpecificationsWithDynamicValuesForCategory(categorySlug string) ([]ProductCategoryFilterableSpecification, error) {
	options, err := r.listProductCategoryFilterOptions(categorySlug, false)
	return options.Specifications, err
}

func (r *ProductRepository) ListPublicFilterableSpecificationsWithDynamicValuesForCategory(categorySlug string) ([]ProductCategoryFilterableSpecification, error) {
	options, err := r.listProductCategoryFilterOptions(categorySlug, true)
	return options.Specifications, err
}

func (r *ProductRepository) ListPublicRidingUseCodesForCategory(categorySlug string) ([]string, error) {
	filterContext, err := r.loadProductCategoryFilterContext(categorySlug, true)
	if err != nil {
		return nil, err
	}
	return filterContext.ridingUseCodes(), nil
}

func (r *ProductRepository) ListPublicProductCategoryFilterOptions(categorySlug string) (PublicProductCategoryFilterOptions, error) {
	return r.listProductCategoryFilterOptions(categorySlug, true)
}

func (r *ProductRepository) listProductCategoryFilterOptions(
	categorySlug string,
	publicOnly bool,
) (PublicProductCategoryFilterOptions, error) {
	categorySlug = strings.TrimSpace(categorySlug)
	options := PublicProductCategoryFilterOptions{
		Specifications:   []ProductCategoryFilterableSpecification{},
		RidingUseCodes:   []string{},
		WheelSizeOptions: []product.ProductWheelSizeFilterOption{},
	}
	if !publicOnly && !strings.EqualFold(categorySlug, product.ProductTypeWheelset) {
		return options, nil
	}

	filterContext, err := r.loadProductCategoryFilterContext(categorySlug, publicOnly)
	if err != nil {
		return PublicProductCategoryFilterOptions{}, err
	}

	categorySlugs := make(map[string]struct{}, len(filterContext.CategorySlugs))
	for _, categorySlug := range filterContext.CategorySlugs {
		categorySlugs[strings.ToLower(strings.TrimSpace(categorySlug))] = struct{}{}
	}
	categorySubtreeIncludesSlug := func(slug string) bool {
		_, exists := categorySlugs[strings.ToLower(slug)]
		return exists
	}
	wheelsetCategory := categorySubtreeIncludesSlug(product.ProductTypeWheelset)
	hubCategory := categorySubtreeIncludesSlug(product.ProductTypeHub)
	carbonRimCategory := categorySubtreeIncludesSlug(product.CarbonRimProductCategorySlug)
	if publicOnly && categorySlug != "" && categorySubtreeIncludesSlug(product.BicycleTireProductCategorySlug) &&
		!wheelsetCategory && !hubCategory && !carbonRimCategory {
		options.RidingUseCodes = filterContext.ridingUseCodes()
		options.WheelSizeOptions = product.ProductBicycleTireWheelSizeFilterOptions()
		wheelSizeValues := []string{}
		for _, option := range options.WheelSizeOptions {
			wheelSizeValues = append(wheelSizeValues, option.Values...)
		}
		options.Specifications = append(options.Specifications, ProductCategoryFilterableSpecification{
			Slug: product.WheelsetFilterKeyWheelSize, Name: "Wheel size", FieldType: "select",
			Options: wheelSizeValues, Values: []string{},
		}, ProductCategoryFilterableSpecification{
			Slug: bicycleTireTubelessSupportFilterSlug, Name: "Tubeless support", FieldType: "select",
			Options: []string{"true"}, Values: []string{},
		})
		return options, nil
	}
	if categorySlug != "" && publicOnly && len(filterContext.ProductIDs) == 0 && !wheelsetCategory && !hubCategory && !carbonRimCategory {
		return options, nil
	}

	definitions := product.WheelsetProductLevelSpecificationFilterDefinitions()
	if categorySlug != "" && !wheelsetCategory {
		if hubCategory || len(filterContext.ProductIDsByType[product.ProductTypeHub]) > 0 {
			definitions = axleInterfaceSpecificationFilterDefinitions(definitions)
		} else if carbonRimCategory || len(filterContext.ProductIDsByType[product.ProductTypeCarbonRim]) > 0 {
			definitions = carbonRimWheelSizeSpecificationFilterDefinitions()
		}
	}

	options.Specifications = make([]ProductCategoryFilterableSpecification, 0, len(definitions))
	valuesBySlug := make(map[string]map[string]struct{}, len(definitions))
	filterSlugs := make([]string, 0, len(definitions))
	for _, definition := range definitions {
		filterSlugs = append(filterSlugs, definition.Slug)
		valuesBySlug[definition.Slug] = make(map[string]struct{})
		options.Specifications = append(options.Specifications, ProductCategoryFilterableSpecification{
			Slug:      definition.Slug,
			Name:      definition.Name,
			FieldType: definition.FieldType,
			Unit:      definition.Unit,
			Options:   []string{},
		})
	}
	if len(filterSlugs) > 0 {
		var err error
		if publicOnly {
			err = r.addVerifiedAxleInterfaceCatalogFilterValues(valuesBySlug)
		} else {
			err = r.addSalesVariantAxleInterfaceCatalogFilterValues(filterContext.ProductIDs, valuesBySlug)
		}
		if err != nil {
			return PublicProductCategoryFilterOptions{}, err
		}
		addWheelsetSpecificationFilterValues(filterContext.WheelsetSpecificationJSON, filterSlugs, valuesBySlug)
		addCarbonRimWheelSizeFilterValues(filterContext.CarbonRimProducts, valuesBySlug)
	}
	for index := range options.Specifications {
		valuesSet := valuesBySlug[options.Specifications[index].Slug]
		values := make([]string, 0, len(valuesSet))
		for value := range valuesSet {
			values = append(values, value)
		}
		sort.Strings(values)
		options.Specifications[index].Values = values
	}
	if publicOnly {
		options.RidingUseCodes = filterContext.ridingUseCodes()
		if _, supportsWheelSize := valuesBySlug[product.WheelsetFilterKeyWheelSize]; supportsWheelSize {
			options.WheelSizeOptions = product.ProductWheelSizeFilterOptions()
		}
	}
	return options, nil
}

func (r *ProductRepository) loadProductCategoryFilterContext(categorySlug string, publicOnly bool) (productCategoryFilterContext, error) {
	filterContext := productCategoryFilterContext{
		CategoryIDs:   []uint{},
		CategorySlugs: []string{},
		ProductIDs:    []uint{},
		ProductIDsByType: map[string][]uint{
			product.ProductTypeWheelset:  {},
			product.ProductTypeHub:       {},
			product.ProductTypeCarbonRim: {},
		},
	}
	var categories []productCategoryFilterCategory
	if err := r.db.Raw(`
		WITH RECURSIVE category_tree(id) AS (
			SELECT id FROM product_categories
			WHERE is_enabled = TRUE
			  AND ((? = '' AND parent_id IS NULL) OR (? <> '' AND (slug = ? OR public_route_slug = ?)))

			UNION ALL

			SELECT child.id
			FROM product_categories child
			JOIN category_tree parent ON child.parent_id = parent.id
			WHERE child.is_enabled = TRUE
		)
		SELECT category.id, category.slug
		FROM product_categories category
		JOIN category_tree ON category_tree.id = category.id
	`, categorySlug, categorySlug, categorySlug, categorySlug).Scan(&categories).Error; err != nil {
		return productCategoryFilterContext{}, err
	}
	for _, category := range categories {
		filterContext.CategoryIDs = append(filterContext.CategoryIDs, category.ID)
		filterContext.CategorySlugs = append(filterContext.CategorySlugs, category.Slug)
	}
	if len(filterContext.CategoryIDs) == 0 {
		return filterContext, nil
	}

	supportedProductTypes := []string{product.ProductTypeWheelset, product.ProductTypeHub, product.ProductTypeCarbonRim}
	if publicOnly {
		supportedProductTypes = append(supportedProductTypes, product.ProductTypeBicycleTire)
	}
	productQuery := r.db.Table("products").
		Select("products.id, products.product_type").
		Where("products.deleted_at IS NULL").
		Where("products.product_category_id IN ?", filterContext.CategoryIDs).
		Where("products.product_type IN ?", supportedProductTypes)
	if publicOnly {
		productQuery = productQuery.
			Where("products.status = ?", "active").
			Where(activeVariantExistsSQL("product_filter_options_variant"))
	}
	var products []productCategoryFilterProduct
	if err := productQuery.Scan(&products).Error; err != nil {
		return productCategoryFilterContext{}, err
	}
	for _, item := range products {
		filterContext.ProductIDs = append(filterContext.ProductIDs, item.ID)
		filterContext.ProductIDsByType[item.ProductType] = append(filterContext.ProductIDsByType[item.ProductType], item.ID)
	}

	if err := r.loadProductCategoryFilterSpecifications(&filterContext); err != nil {
		return productCategoryFilterContext{}, err
	}
	return filterContext, nil
}

type productCategoryFilterCategory struct {
	ID   uint
	Slug string
}

func (r *ProductRepository) loadProductCategoryFilterSpecifications(filterContext *productCategoryFilterContext) error {
	wheelsetProductIDs := filterContext.ProductIDsByType[product.ProductTypeWheelset]
	if len(wheelsetProductIDs) > 0 {
		if err := r.db.Table("products").
			Where("id IN ?", wheelsetProductIDs).
			Where("wheelset_specification IS NOT NULL").
			Pluck("wheelset_specification", &filterContext.WheelsetSpecificationJSON).Error; err != nil {
			return err
		}
	}

	carbonRimProductIDs := filterContext.ProductIDsByType[product.ProductTypeCarbonRim]
	if len(carbonRimProductIDs) > 0 {
		if err := r.db.Select("carbon_rim_specification").
			Where("id IN ?", carbonRimProductIDs).
			Find(&filterContext.CarbonRimProducts).Error; err != nil {
			return err
		}
	}

	hubProductIDs := filterContext.ProductIDsByType[product.ProductTypeHub]
	if len(hubProductIDs) > 0 {
		if err := r.db.Select("hub_variant_specification").
			Where("product_id IN ?", hubProductIDs).
			Where("is_active = TRUE").
			Where("hub_variant_specification IS NOT NULL").
			Find(&filterContext.HubVariantSpecifications).Error; err != nil {
			return err
		}
	}
	if tireProductIDs := filterContext.ProductIDsByType[product.ProductTypeBicycleTire]; len(tireProductIDs) > 0 {
		if err := r.db.Table("products").
			Select(publicBicycleTireFilterSpecificationSQL+" AS bicycle_tire_specification").
			Where("id IN ?", tireProductIDs).
			Find(&filterContext.BicycleTireSpecifications).Error; err != nil {
			return err
		}
	}
	return nil
}

func (filterContext productCategoryFilterContext) ridingUseCodes() []string {
	uniqueRidingUseCodes := make(map[string]struct{})
	for _, rawJSON := range filterContext.WheelsetSpecificationJSON {
		var specification struct {
			RidingUses []string `json:"riding_uses"`
		}
		if err := json.Unmarshal(rawJSON, &specification); err != nil {
			continue
		}
		addProductRidingUseCodesToSet(uniqueRidingUseCodes, specification.RidingUses)
	}
	for _, carbonRimProduct := range filterContext.CarbonRimProducts {
		if carbonRimProduct.CarbonRimSpecification != nil {
			addProductRidingUseCodesToSet(uniqueRidingUseCodes, carbonRimProduct.CarbonRimSpecification.RidingUses)
		}
	}
	for _, hubVariant := range filterContext.HubVariantSpecifications {
		if hubVariant.HubVariantSpecification != nil {
			addProductRidingUseCodesToSet(uniqueRidingUseCodes, hubVariant.HubVariantSpecification.RidingUses)
		}
	}
	for _, tire := range filterContext.BicycleTireSpecifications {
		if tire.BicycleTireSpecification != nil {
			addProductRidingUseCodesToSet(uniqueRidingUseCodes, tire.BicycleTireSpecification.RidingUses)
		}
	}

	ridingUseCodes := make([]string, 0, len(uniqueRidingUseCodes))
	for ridingUseCode := range uniqueRidingUseCodes {
		ridingUseCodes = append(ridingUseCodes, ridingUseCode)
	}
	sort.Strings(ridingUseCodes)
	return ridingUseCodes
}

func addProductRidingUseCodesToSet(uniqueRidingUseCodes map[string]struct{}, ridingUseCodes []string) {
	for _, ridingUseCode := range ridingUseCodes {
		ridingUseCode = strings.TrimSpace(ridingUseCode)
		if ridingUseCode != "" {
			uniqueRidingUseCodes[ridingUseCode] = struct{}{}
		}
	}
}

func axleInterfaceSpecificationFilterDefinitions(
	definitions []product.WheelsetSpecificationFilterDefinition,
) []product.WheelsetSpecificationFilterDefinition {
	axleDefinitions := make([]product.WheelsetSpecificationFilterDefinition, 0, 2)
	for _, definition := range definitions {
		if definition.Slug == product.WheelsetFilterKeyFrontAxle || definition.Slug == product.WheelsetFilterKeyRearAxle {
			axleDefinitions = append(axleDefinitions, definition)
		}
	}
	return axleDefinitions
}

func carbonRimWheelSizeSpecificationFilterDefinitions() []product.WheelsetSpecificationFilterDefinition {
	return []product.WheelsetSpecificationFilterDefinition{{
		Slug:         product.WheelsetFilterKeyWheelSize,
		Name:         "Wheel size",
		FieldType:    "select",
		Presentation: "select",
	}}
}

func addCarbonRimWheelSizeFilterValues(carbonRimProducts []product.Product, valuesBySlug map[string]map[string]struct{}) {
	values := valuesBySlug[product.WheelsetFilterKeyWheelSize]
	if len(carbonRimProducts) == 0 || values == nil {
		return
	}
	for _, carbonRimProduct := range carbonRimProducts {
		if carbonRimProduct.CarbonRimSpecification == nil {
			continue
		}
		wheelSize := strings.TrimSpace(carbonRimProduct.CarbonRimSpecification.WheelSize)
		if wheelSize != "" {
			values[wheelSize] = struct{}{}
		}
	}
}

func addWheelsetSpecificationFilterValues(
	specifications [][]byte,
	slugs []string,
	valuesBySlug map[string]map[string]struct{},
) {
	if len(specifications) == 0 || len(slugs) == 0 {
		return
	}
	requestedSlugs := make(map[string]struct{}, len(slugs))
	for _, slug := range slugs {
		requestedSlugs[strings.TrimSpace(slug)] = struct{}{}
	}
	definitionsBySlug := make(map[string]product.WheelsetSpecificationFilterDefinition, len(slugs))
	for _, definition := range product.WheelsetProductLevelSpecificationFilterDefinitions() {
		if _, requested := requestedSlugs[definition.Slug]; requested {
			definitionsBySlug[definition.Slug] = definition
		}
	}
	if len(definitionsBySlug) == 0 {
		return
	}

	for _, rawJSON := range specifications {
		for slug, definition := range definitionsBySlug {
			values := valuesBySlug[slug]
			if values == nil {
				continue
			}
			for _, value := range wheelsetSpecificationFilterValuesFromJSON(rawJSON, definition) {
				values[value] = struct{}{}
			}
		}
	}
}

func (r *ProductRepository) addWheelsetSpecificationFilterValues(
	productIDs []uint,
	slugs []string,
	valuesBySlug map[string]map[string]struct{},
) error {
	if err := r.addSalesVariantAxleInterfaceCatalogFilterValues(productIDs, valuesBySlug); err != nil {
		return err
	}
	if len(productIDs) == 0 || len(slugs) == 0 {
		return nil
	}

	var specifications [][]byte
	if err := r.db.Table("products").
		Where("id IN ?", productIDs).
		Where("product_type = ?", product.ProductTypeWheelset).
		Where("wheelset_specification IS NOT NULL").
		Pluck("wheelset_specification", &specifications).Error; err != nil {
		return err
	}
	addWheelsetSpecificationFilterValues(specifications, slugs, valuesBySlug)
	return nil
}
