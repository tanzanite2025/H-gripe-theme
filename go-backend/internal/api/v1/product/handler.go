package product

import (
	"errors"
	"math"
	"sort"
	"strconv"
	"strings"

	"commerce-platform/internal/api/middleware"
	domainmoney "commerce-platform/internal/domain/money"
	productdomain "commerce-platform/internal/domain/product"
	"commerce-platform/internal/pkg/apierror"
	"commerce-platform/internal/pkg/pagination"
	"commerce-platform/internal/pkg/response"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	productService         *service.ProductService
	productCategoryService *service.ProductCategoryService
	mediaService           *service.MediaService
	storefrontContext      *service.StorefrontContextService
	reviewService          *service.ReviewService
	shippingService        *service.ShippingService
}

type publicProductRidingUseFilterOption struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

const (
	publicCatalogDefaultPageSize = 12
	publicCatalogMaxPageSize     = 24
)

func NewHandler(productService *service.ProductService) *Handler {
	return &Handler{
		productService: productService,
	}
}

func (h *Handler) ConfigureProductCategoryService(categoryService *service.ProductCategoryService) {
	if h == nil {
		return
	}
	h.productCategoryService = categoryService
}

func (h *Handler) ConfigureMediaService(mediaService *service.MediaService) {
	if h == nil {
		return
	}
	h.mediaService = mediaService
}

func (h *Handler) ConfigureStorefrontContext(contextService *service.StorefrontContextService) {
	if h == nil {
		return
	}
	h.storefrontContext = contextService
}

func (h *Handler) ConfigureReviewService(reviewService *service.ReviewService) {
	if h == nil {
		return
	}
	h.reviewService = reviewService
}

func (h *Handler) ConfigureShippingService(shippingService *service.ShippingService) {
	if h == nil {
		return
	}
	h.shippingService = shippingService
}

func (h *Handler) ListProducts(c *gin.Context) {
	publicContext := h.resolvePublicContext(c)
	locale := publicContext.Locale
	featured := c.Query("featured") == "true"
	categorySlug := strings.ToLower(strings.TrimSpace(c.Query("product_category")))
	ridingUse := strings.TrimSpace(c.Query("riding_use"))
	rawProductID, productIDSpecified := c.GetQuery("product_id")
	parsedProductID := parsePublicProductID(rawProductID)
	specFilters, err := parseAndValidatePublicProductCategoryFilters(c)
	if err != nil {
		apierror.RespondBadRequest(c, err.Error())
		return
	}
	params := pagination.ParsePagination(c)

	if c.Query("page_size") == "" {
		params.PageSize = publicCatalogDefaultPageSize
	}
	if params.PageSize > publicCatalogMaxPageSize {
		params.PageSize = publicCatalogMaxPageSize
	}

	var products []productdomain.Product
	var total int64
	if categorySlug == "" && !productIDSpecified && len(specFilters) == 0 && ridingUse == "" {
		products, total, err = h.productService.ListPublic(
			locale,
			featured,
			params.Page,
			params.PageSize,
		)
	} else {
		var featuredFilter *bool
		if featured {
			featuredFilter = &featured
		}
		products, total, err = h.productService.SearchPublic(service.ProductSearchInput{
			Locale:             locale,
			Featured:           featuredFilter,
			CategorySlug:       categorySlug,
			RidingUse:          ridingUse,
			ProductID:          parsedProductID,
			ProductIDSpecified: productIDSpecified,
			PriceCurrency:      publicContext.DisplayCurrency,
			SpecFilters:        specFilters,
			Page:               params.Page,
			PageSize:           params.PageSize,
		})
	}
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}

	hasMore := hasMorePublicProductPage(total, params.Page, params.PageSize)
	publicProductResponses := PublicProductsFromDomainWithLocaleAndDisplayCurrencyAndRidingUseLabels(
		products,
		publicContext.DisplayCurrency,
		locale,
		h.productRidingUseLabelMap(locale),
		h.mediaService,
	)
	h.attachReviewSummaries(publicProductResponses)
	c.JSON(200, gin.H{
		"code":      0,
		"data":      publicProductResponses,
		"context":   publicContext.Response,
		"page":      params.Page,
		"page_size": params.PageSize,
		"total":     total,
		"has_more":  hasMore,
	})
}

func (h *Handler) attachReviewSummaries(items []PublicProduct) {
	if h == nil || h.reviewService == nil || len(items) == 0 {
		return
	}

	productIDs := make([]uint, 0, len(items))
	seen := make(map[uint]struct{}, len(items))
	for _, item := range items {
		if item.ID == 0 {
			continue
		}
		if _, exists := seen[item.ID]; exists {
			continue
		}
		seen[item.ID] = struct{}{}
		productIDs = append(productIDs, item.ID)
	}
	if len(productIDs) == 0 {
		return
	}

	summaries, err := h.reviewService.GetReviewSummaries(productIDs)
	if err != nil {
		return
	}
	for index := range items {
		if summary, ok := summaries[items[index].ID]; ok {
			items[index].ReviewSummary = PublicProductReviewSummaryFromDomain(&summary)
		}
	}
}

func (h *Handler) GetProduct(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("id"))
	publicContext := h.resolvePublicContext(c)
	locale := publicContext.Locale

	product, translationRoutes, err := h.productService.GetPublicBySlugWithRoutesContext(c.Request.Context(), slug, locale)
	if err != nil {
		if errors.Is(err, service.ErrProductNotFound) || repository.IsRecordNotFound(err) {
			apierror.RespondNotFound(c, "Product")
			return
		}
		apierror.RespondInternalError(c, err)
		return
	}

	publicProduct := PublicProductFromDomainWithLocaleAndRoutesAndRidingUseLabels(
		*product,
		publicContext.DisplayCurrency,
		publicContext.Locale,
		translationRoutes,
		h.productRidingUseLabelMap(publicContext.Locale),
		h.mediaService,
	)
	if h.productCategoryService != nil {
		if breadcrumb, breadcrumbErr := h.productCategoryService.BuildProductBreadcrumb(*product, publicContext.Locale); breadcrumbErr == nil {
			publicProduct.Breadcrumb = breadcrumb
		}
	}
	if h.reviewService != nil {
		if summary, summaryErr := h.reviewService.GetReviewSummary(product.ID); summaryErr == nil {
			publicProduct.ReviewSummary = PublicProductReviewSummaryFromDomain(summary)
		}
	}
	publicProduct.ShippingDetails = h.resolvePublicShippingDetails(*product, publicContext)

	c.JSON(200, gin.H{
		"code":    0,
		"data":    publicProduct,
		"context": publicContext.Response,
	})
}

func (h *Handler) productRidingUseLabelMap(locale string) map[string]string {
	if h == nil || h.productService == nil {
		return nil
	}
	labels, err := h.productService.ProductRidingUseLabelMap(locale)
	if err != nil {
		return nil
	}
	return labels
}

func (h *Handler) resolvePublicShippingDetails(item productdomain.Product, publicContext publicProductContext) *PublicProductShippingDetails {
	if h == nil || h.shippingService == nil || publicContext.Response == nil {
		return nil
	}

	country := strings.ToUpper(strings.TrimSpace(publicContext.Response.Country.Code))
	if country == "" || country == "ZZ" {
		return nil
	}

	variant := item.DefaultVariant()
	if variant == nil || variant.Weight <= 0 {
		return nil
	}

	currency := strings.TrimSpace(publicContext.Response.Currency.Base)
	if currency == "" {
		currency = item.DisplayPriceCurrency()
	}

	quote, err := h.shippingService.QuoteCart(service.ShippingQuoteInput{
		Country:         country,
		Currency:        currency,
		DisplayCurrency: publicContext.DisplayCurrency,
		Items: []service.ShippingQuoteItemInput{
			{
				ProductID: item.ID,
				VariantID: &variant.ID,
				Quantity:  1,
			},
		},
	})
	if err != nil || quote == nil || quote.SelectedPlan == nil {
		return nil
	}

	plan := quote.SelectedPlan
	if plan.EtaMinDays <= 0 && plan.EtaMaxDays <= 0 {
		return nil
	}

	amountDecimal := "0"
	amountCurrency := plan.Currency
	if feeMoney, feeErr := domainmoney.New(plan.ShippingFeeMinor, plan.Currency); feeErr == nil {
		amountDecimal, _ = feeMoney.FormatMajor()
	}
	if plan.DisplayPrice != nil {
		amountDecimal = plan.DisplayPrice.AmountDecimal
		amountCurrency = plan.DisplayPrice.Currency
	}
	if strings.TrimSpace(amountCurrency) == "" {
		amountCurrency = currency
	}

	return &PublicProductShippingDetails{
		Country:       country,
		AmountDecimal: amountDecimal,
		Currency:      strings.ToUpper(strings.TrimSpace(amountCurrency)),
		FreeShipping:  plan.FreeShipping,
		EtaMinDays:    plan.EtaMinDays,
		EtaMaxDays:    plan.EtaMaxDays,
	}
}

func (h *Handler) GetFilterableAttributes(c *gin.Context) {
	attrs, err := h.productService.GetFilterableAttributes()
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}
	c.JSON(200, gin.H{
		"success": true,
		"data":    PublicProductAttributesFromDomain(attrs),
	})
}

func (h *Handler) GetSpecificationFilterOptions(c *gin.Context) {
	categorySlug := strings.TrimSpace(c.Query("product_category"))

	filterOptions, err := h.productService.ListPublicProductCategoryFilterOptions(categorySlug)
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}

	publicContext := h.resolvePublicContext(c)
	ridingUseLabels, err := h.productService.ProductEnabledRidingUseFilterOptionLabelMap(publicContext.Locale)
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}

	ridingUseCodes := filterOptions.RidingUseCodes
	ridingUses := make([]publicProductRidingUseFilterOption, 0, len(ridingUseCodes))
	if categorySlug == "" || categorySlug == productdomain.ProductTypeWheelset ||
		categorySlug == productdomain.CarbonRimProductCategorySlug || categorySlug == productdomain.BicycleTireProductCategorySlug {
		ridingUseCodes = nil
		for code := range ridingUseLabels {
			ridingUseCodes = append(ridingUseCodes, code)
		}
		sort.Strings(ridingUseCodes)
	}
	for _, code := range ridingUseCodes {
		code = strings.TrimSpace(code)
		label := strings.TrimSpace(ridingUseLabels[code])
		if code == "" || label == "" {
			continue
		}
		ridingUses = append(ridingUses, publicProductRidingUseFilterOption{Code: code, Label: label})
	}

	c.JSON(200, gin.H{
		"success": true,
		"data": gin.H{
			"product_category":   categorySlug,
			"specifications":     filterOptions.Specifications,
			"riding_uses":        ridingUses,
			"wheel_size_options": filterOptions.WheelSizeOptions,
		},
	})
}

func (h *Handler) ListSchwalbeTireCatalog(c *gin.Context) {
	items, err := h.productService.ListSchwalbeTireCatalog(c.Query("search"))
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}
	response.Success(c, publicSchwalbeTireCatalogItems(items))
}

func (h *Handler) SearchSchwalbeTireCatalogSelector(c *gin.Context) {
	page, err := strconv.Atoi(c.Query("page"))
	if err != nil || page < 1 {
		page = 1
	}
	widthMin := parseSchwalbeTireSelectorPositiveInteger(c.Query("tire_width_min_mm"))
	widthMax := parseSchwalbeTireSelectorPositiveInteger(c.Query("tire_width_max_mm"))
	if widthMin != nil && widthMax != nil && *widthMin > *widthMax {
		widthMin, widthMax = widthMax, widthMin
	}

	query := service.SchwalbeTireCatalogSelectorQuery{
		Search:                c.Query("search"),
		Page:                  page,
		ModelName:             c.Query("model"),
		NominalTireWidthMinMM: widthMin,
		NominalTireWidthMaxMM: widthMax,
		NominalTireWidthsMM:   parseSchwalbeTireSelectorPositiveIntegers(c.QueryArray("tire_width_mm")),
		BeadSeatDiametersMM:   parseSchwalbeTireSelectorPositiveIntegers(c.QueryArray("bead_seat_diameter_mm")),
		WheelSizeKeys:         parseSchwalbeTireSelectorStringValues(c.QueryArray("wheel_size")),
		CasingConstructions:   c.QueryArray("casing"),
		RadialOnly:            c.Query("radial") == "1" || strings.EqualFold(c.Query("radial"), "true"),
		Beads:                 c.QueryArray("bead"),
		Seals:                 c.QueryArray("seal"),
		EBikeRatings:          parseSchwalbeTireSelectorEBikeRatings(c.QueryArray("e_bike_rating")),
		Colors:                c.QueryArray("color"),
		Compounds:             c.QueryArray("compound"),
		MinLoadKG:             parseSchwalbeTireSelectorMinimumLoadKG(c.Query("min_load_kg")),
		SortBy:                c.Query("sort"),
	}

	pageResult, err := h.productService.SearchSchwalbeTireCatalogSelector(query)
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}
	response.Success(c, publicSchwalbeTireCatalogSelectorResponseFromPage(pageResult))
}

func parseSchwalbeTireSelectorMinimumLoadKG(value string) *float64 {
	return parseSchwalbeTireSelectorPositiveFiniteNumber(value)
}

func parseSchwalbeTireSelectorPositiveFiniteNumber(value string) *float64 {
	normalized := strings.TrimSpace(value)
	if normalized == "" {
		return nil
	}

	minimumLoadKG, err := strconv.ParseFloat(normalized, 64)
	if err != nil || minimumLoadKG <= 0 || math.IsNaN(minimumLoadKG) || math.IsInf(minimumLoadKG, 0) {
		return nil
	}
	return &minimumLoadKG
}

func parseSchwalbeTireSelectorPositiveIntegers(values []string) []int {
	parsed := make([]int, 0, len(values))
	for _, value := range values {
		number, err := strconv.Atoi(strings.TrimSpace(value))
		if err == nil && number > 0 {
			parsed = append(parsed, number)
		}
	}
	return parsed
}

func parseSchwalbeTireSelectorPositiveInteger(value string) *int {
	normalized := strings.TrimSpace(value)
	if normalized == "" {
		return nil
	}

	number, err := strconv.Atoi(normalized)
	if err != nil || number <= 0 {
		return nil
	}
	return &number
}

func parseSchwalbeTireSelectorStringValues(values []string) []string {
	parsed := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		normalized := strings.TrimSpace(value)
		if normalized == "" {
			continue
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		parsed = append(parsed, normalized)
	}
	return parsed
}

func parseSchwalbeTireSelectorEBikeRatings(values []string) []*string {
	parsed := make([]*string, 0, len(values))
	for _, value := range values {
		normalized := strings.TrimSpace(value)
		if normalized == "none" {
			parsed = append(parsed, nil)
			continue
		}
		if normalized == "" {
			continue
		}
		parsed = append(parsed, &normalized)
	}
	return parsed
}

func (h *Handler) ListCategories(c *gin.Context) {
	if h == nil || h.productCategoryService == nil {
		c.JSON(500, gin.H{
			"code":    apierror.ErrCodeInternal,
			"message": "product category service is unavailable",
		})
		return
	}

	locale := middleware.GetLocale(c)
	categories, err := h.productCategoryService.ListPublic(locale)
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"code":   0,
		"data":   PublicProductCategoryListWithMedia(categories, h.mediaService),
		"locale": locale,
	})
}

func (h *Handler) GetCategory(c *gin.Context) {
	if h == nil || h.productCategoryService == nil {
		c.JSON(500, gin.H{
			"code":    apierror.ErrCodeInternal,
			"message": "product category service is unavailable",
		})
		return
	}

	slug := strings.TrimSpace(c.Param("slug"))
	category, err := h.productCategoryService.GetPublicBySlug(slug, middleware.GetLocale(c))
	if err != nil {
		apierror.RespondNotFound(c, "Product category")
		return
	}

	c.JSON(200, gin.H{
		"code": 0,
		"data": PublicProductCategoryViewWithMedia(*category, h.mediaService),
	})
}

func trimPublicProductPage(products []productdomain.Product, pageSize int) ([]productdomain.Product, bool) {
	if pageSize < 1 || len(products) <= pageSize {
		return products, false
	}
	return products[:pageSize], true
}

func hasMorePublicProductPage(total int64, page, pageSize int) bool {
	if total <= 0 || page < 1 || pageSize < 1 {
		return false
	}
	return total > int64(page)*int64(pageSize)
}

func parsePublicProductID(value string) uint {
	id, err := strconv.ParseUint(strings.TrimSpace(value), 10, 32)
	if err != nil || id == 0 {
		return 0
	}
	return uint(id)
}
