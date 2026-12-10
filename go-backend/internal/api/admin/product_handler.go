package admin

import (
	"commerce-platform/internal/service"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type ProductHandler struct {
	productService *service.ProductService
}

var productSEORequestFields = []string{
	"meta_title",
	"meta_description",
}

func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

func rejectProductSEORequestFields(raw map[string]json.RawMessage) (string, bool) {
	for _, field := range productSEORequestFields {
		if _, exists := raw[field]; exists {
			return field, true
		}
	}
	return "", false
}

func retiredProductSpecificationRequestField(raw map[string]json.RawMessage) string {
	for _, field := range []string{
		"product_specification_template_id",
		"specs",
		"variant_option_values",
		"option_value_relations",
	} {
		if _, supplied := raw[field]; supplied {
			return field
		}
	}

	var variants []map[string]json.RawMessage
	if err := json.Unmarshal(raw["variants"], &variants); err == nil {
		for _, variant := range variants {
			for _, field := range []string{"option_values", "option_group_rules", "option_value_rules"} {
				if _, supplied := variant[field]; supplied {
					return "variants." + field
				}
			}
		}
	}

	var media []map[string]json.RawMessage
	if err := json.Unmarshal(raw["media"], &media); err == nil {
		for _, item := range media {
			if _, supplied := item["variant_option_value_id"]; supplied {
				return "media.variant_option_value_id"
			}
		}
	}
	return ""
}

func rejectRetiredProductSpecificationRequest(c *gin.Context, raw map[string]json.RawMessage) bool {
	if field := retiredProductSpecificationRequestField(raw); field != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": field + " is retired; maintain product facts in dedicated product fields and sale choices as SKU rows"})
		return true
	}
	return false
}

// ListProducts 获取商品列表
// GET /api/admin/products
func (h *ProductHandler) ListProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := c.Query("status")
	locale := c.Query("locale")
	search := c.Query("search")
	featured := c.Query("featured")
	customsStatus := c.Query("customs_status")
	categoryID := c.Query("category_id")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	products, total, err := h.productService.ListAdmin(page, pageSize, status, locale, search, featured, customsStatus, categoryID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products"})
		return
	}

	totalPages := (int(total) + pageSize - 1) / pageSize

	c.JSON(http.StatusOK, gin.H{
		"products": products,
		"pagination": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

// GetProduct 获取商品详情
// GET /api/admin/products/:id
func (h *ProductHandler) GetProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	product, err := h.productService.GetAdminProduct(uint(id))
	if err != nil {
		respondProductServiceError(c, err, "Failed to fetch product")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"product": product,
	})
}

// GetProductTranslations 获取商品翻译组
// GET /api/admin/products/:id/translations
func (h *ProductHandler) GetProductTranslations(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	group, err := h.productService.GetAdminProductTranslationGroup(uint(id))
	if err != nil {
		respondProductServiceError(c, err, "Failed to fetch product translations")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"translation_group": group,
	})
}

// CopyProductTranslation 复制商品到目标语言
// POST /api/admin/products/:id/translations/copy
func (h *ProductHandler) CopyProductTranslation(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	var req struct {
		TargetLocale string `json:"target_locale" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	createdProduct, group, err := h.productService.CopyAdminProductTranslation(uint(id), req.TargetLocale)
	if err != nil {
		respondProductServiceError(c, err, "Failed to copy product translation")
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":           "Product translation copied successfully",
		"product":           createdProduct,
		"translation_group": group,
	})
}

// CreateProduct 创建商品
// POST /api/admin/products
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req productCreateRequest

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var raw map[string]json.RawMessage
	if err := c.ShouldBindBodyWith(&raw, binding.JSON); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if rejectRetiredProductSpecificationRequest(c, raw) {
		return
	}
	if _, supplied := raw["shipping_template_ids"]; supplied {
		c.JSON(http.StatusBadRequest, gin.H{"error": "shipping_template_ids must be configured on each SKU; product-level shipping templates are not supported"})
		return
	}
	if field, blocked := rejectProductSEORequestFields(raw); blocked {
		c.JSON(http.StatusBadRequest, gin.H{"error": field + " must be maintained from SEO / 产品"})
		return
	}

	newProduct, err := h.productService.CreateAdminProduct(service.ProductCreateInput{
		MerchantProductIdentifier:     req.MerchantProductIdentifier,
		ManufacturerProductIdentifier: req.ManufacturerProductIdentifier,
		StandardProductIdentifier:     req.StandardProductIdentifier,

		ProductType:                    req.ProductType,
		CarbonRimSpecification:         req.CarbonRimSpecification,
		BicycleTireSpecification:       req.BicycleTireSpecification,
		WheelsetSpecification:          req.WheelsetSpecification,
		HubSpecification:               req.HubSpecification,
		SpokeSpecification:             req.SpokeSpecification,
		SpokeNippleSpecification:       req.SpokeNippleSpecification,
		CarbonSpokeSpecification:       req.CarbonSpokeSpecification,
		GenericProductSchema:           req.GenericProductSchema,
		ProductCategoryID:              req.ProductCategoryID,
		BrandID:                        req.BrandID,
		AfterSalesTemplateID:           req.AfterSalesTemplateID,
		PackagingTemplateID:            req.PackagingTemplateID,
		CustomsClassificationProfileID: req.CustomsClassificationProfileID,
		HSCode:                         req.HSCode,
		CNCode:                         req.CNCode,
		CountryOfOrigin:                req.CountryOfOrigin,
		CustomsDescription:             req.CustomsDescription,
		Name:                           req.Name,
		Slug:                           req.Slug,
		Description:                    req.Description,
		ShortDesc:                      req.ShortDesc,
		Currency:                       req.Currency,
		FulfillmentMode:                req.FulfillmentMode,
		Status:                         req.Status,
		Locale:                         req.Locale,
		ParentID:                       req.ParentID,
		Featured:                       req.Featured,
		Variants:                       normalizeVariantRequests(req.Variants),
		Media:                          normalizeMediaRequests(req.Media),
		SpokeRepairKitModelKeys:        normalizeSpokeRepairKitModelKeys(req.SpokeRepairKitModelKeys),
	})
	if err != nil {
		respondProductServiceError(c, err, "Failed to create product")
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Product created successfully",
		"product": newProduct,
	})
}

// UpdateProduct 更新商品
// PUT /api/admin/products/:id
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	var req productUpdateRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var raw map[string]json.RawMessage
	if err := c.ShouldBindBodyWith(&raw, binding.JSON); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if rejectRetiredProductSpecificationRequest(c, raw) {
		return
	}
	if _, supplied := raw["shipping_template_ids"]; supplied {
		c.JSON(http.StatusBadRequest, gin.H{"error": "shipping_template_ids must be configured on each SKU; product-level shipping templates are not supported"})
		return
	}
	if field, blocked := rejectProductSEORequestFields(raw); blocked {
		c.JSON(http.StatusBadRequest, gin.H{"error": field + " must be maintained from SEO / 产品"})
		return
	}

	_, updateCarbonRimSpecification := raw["carbon_rim_specification"]
	_, updateBicycleTireSpecification := raw["bicycle_tire_specification"]
	_, updateWheelsetSpecification := raw["wheelset_specification"]
	_, updateHubSpecification := raw["hub_specification"]
	_, updateSpokeSpecification := raw["spoke_specification"]
	_, updateSpokeNippleSpecification := raw["spoke_nipple_specification"]
	_, updateCarbonSpokeSpecification := raw["carbon_spoke_specification"]
	_, updateGenericProductSchema := raw["generic_product_schema"]
	_, updateParentID := raw["parent_id"]
	_, updateProductCategoryID := raw["product_category_id"]
	_, updateBrandID := raw["brand_id"]
	_, updateAfterSalesTemplateID := raw["after_sales_template_id"]
	_, updatePackagingTemplateID := raw["packaging_template_id"]
	_, updateCustomsClassificationProfileID := raw["customs_classification_profile_id"]
	_, updateHSCode := raw["hs_code"]
	_, updateCNCode := raw["cn_code"]
	_, updateCountryOfOrigin := raw["country_of_origin"]
	_, updateCustomsDescription := raw["customs_description"]
	_, updateMerchantProductIdentifier := raw["merchant_product_identifier"]
	_, updateManufacturerProductIdentifier := raw["manufacturer_product_identifier"]
	_, updateStandardProductIdentifier := raw["standard_product_identifier"]

	_, updateCurrency := raw["currency"]
	_, updateFulfillmentMode := raw["fulfillment_mode"]
	_, updateVariants := raw["variants"]
	_, updateMedia := raw["media"]
	_, updateSpokeRepairKitModelKeys := raw["spoke_repair_kit_model_keys"]

	updatedProduct, err := h.productService.UpdateAdminProduct(uint(id), service.ProductUpdateInput{
		MerchantProductIdentifier:           req.MerchantProductIdentifier,
		UpdateMerchantProductIdentifier:     updateMerchantProductIdentifier,
		ManufacturerProductIdentifier:       req.ManufacturerProductIdentifier,
		UpdateManufacturerProductIdentifier: updateManufacturerProductIdentifier,
		StandardProductIdentifier:           req.StandardProductIdentifier,
		UpdateStandardProductIdentifier:     updateStandardProductIdentifier,

		ProductType:                          req.ProductType,
		CarbonRimSpecification:               req.CarbonRimSpecification,
		UpdateCarbonRimSpecification:         updateCarbonRimSpecification,
		BicycleTireSpecification:             req.BicycleTireSpecification,
		UpdateBicycleTireSpecification:       updateBicycleTireSpecification,
		WheelsetSpecification:                req.WheelsetSpecification,
		UpdateWheelsetSpecification:          updateWheelsetSpecification,
		HubSpecification:                     req.HubSpecification,
		UpdateHubSpecification:               updateHubSpecification,
		SpokeSpecification:                   req.SpokeSpecification,
		UpdateSpokeSpecification:             updateSpokeSpecification,
		SpokeNippleSpecification:             req.SpokeNippleSpecification,
		CarbonSpokeSpecification:             req.CarbonSpokeSpecification,
		UpdateSpokeNippleSpecification:       updateSpokeNippleSpecification,
		UpdateCarbonSpokeSpecification:       updateCarbonSpokeSpecification,
		GenericProductSchema:                 req.GenericProductSchema,
		UpdateGenericProductSchema:           updateGenericProductSchema,
		ProductCategoryID:                    req.ProductCategoryID,
		UpdateProductCategoryID:              updateProductCategoryID,
		BrandID:                              req.BrandID,
		UpdateBrandID:                        updateBrandID,
		AfterSalesTemplateID:                 req.AfterSalesTemplateID,
		UpdateAfterSalesTemplateID:           updateAfterSalesTemplateID,
		PackagingTemplateID:                  req.PackagingTemplateID,
		UpdatePackagingTemplateID:            updatePackagingTemplateID,
		CustomsClassificationProfileID:       req.CustomsClassificationProfileID,
		UpdateCustomsClassificationProfileID: updateCustomsClassificationProfileID,
		HSCode:                               req.HSCode,
		UpdateHSCode:                         updateHSCode,
		CNCode:                               req.CNCode,
		UpdateCNCode:                         updateCNCode,
		CountryOfOrigin:                      req.CountryOfOrigin,
		UpdateCountryOfOrigin:                updateCountryOfOrigin,
		CustomsDescription:                   req.CustomsDescription,
		UpdateCustomsDescription:             updateCustomsDescription,
		Name:                                 req.Name,
		Slug:                                 req.Slug,
		Description:                          req.Description,
		ShortDesc:                            req.ShortDesc,
		Currency:                             req.Currency,
		UpdateCurrency:                       updateCurrency,
		FulfillmentMode:                      req.FulfillmentMode,
		UpdateFulfillmentMode:                updateFulfillmentMode,
		Status:                               req.Status,
		Locale:                               req.Locale,
		ParentID:                             req.ParentID,
		UpdateParentID:                       updateParentID,
		Featured:                             req.Featured,
		Variants:                             normalizeVariantRequests(req.Variants),
		UpdateVariants:                       updateVariants,
		Media:                                normalizeMediaRequests(req.Media),
		UpdateMedia:                          updateMedia,
		SpokeRepairKitModelKeys:              normalizeSpokeRepairKitModelKeys(req.SpokeRepairKitModelKeys),
		UpdateSpokeRepairKitModelKeys:        updateSpokeRepairKitModelKeys,
	})
	if err != nil {
		respondProductServiceError(c, err, "Failed to update product")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Product updated successfully",
		"product": updatedProduct,
	})
}

// DeleteProduct 删除商品
// DELETE /api/admin/products/:id
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	if err := h.productService.Delete(uint(id)); err != nil {
		respondProductServiceError(c, err, "Failed to delete product")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Product deleted successfully",
	})
}

// UpdateProductStatus 更新商品状态
// PATCH /api/admin/products/:id/status
func (h *ProductHandler) UpdateProductStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required,oneof=active inactive out_of_stock"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.productService.UpdateStatus(uint(id), req.Status); err != nil {
		respondProductServiceError(c, err, "Failed to update product status")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Product status updated successfully",
	})
}

// GetProductStats 获取商品统计
// GET /api/admin/products/stats
func (h *ProductHandler) GetProductStats(c *gin.Context) {
	stats, err := h.productService.GetStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get product stats"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetCustomsSummary returns the customs completeness counters used by the customs workbench.
// GET /api/admin/products/customs-summary
func (h *ProductHandler) GetCustomsSummary(c *gin.Context) {
	summary, err := h.productService.GetCustomsSummary(c.Query("locale"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get customs summary"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"summary": summary})
}

// BatchUpdateStatus 批量更新商品状态
// POST /api/admin/products/batch-status
func (h *ProductHandler) BatchUpdateStatus(c *gin.Context) {
	var req struct {
		ProductIDs []uint `json:"product_ids" binding:"required,min=1"`
		Status     string `json:"status" binding:"required,oneof=active inactive out_of_stock"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.productService.BatchUpdateStatus(req.ProductIDs, req.Status)
	if err != nil {
		respondProductServiceError(c, err, "Failed to batch update product status")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Batch update completed",
		"updated": updated,
		"total":   len(req.ProductIDs),
	})
}

// BatchDelete 批量删除商品
// POST /api/admin/products/batch-delete
func (h *ProductHandler) BatchDelete(c *gin.Context) {
	var req struct {
		ProductIDs []uint `json:"product_ids" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	deleted, err := h.productService.BatchDelete(req.ProductIDs)
	if err != nil {
		respondProductServiceError(c, err, "Failed to batch delete products")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Batch delete completed",
		"deleted": deleted,
		"total":   len(req.ProductIDs),
	})
}

// GetFilterableAttributes 获取可过滤属性列表 (公开端点可借用)
func (h *ProductHandler) GetFilterableAttributes(c *gin.Context) {
	attrs, err := h.productService.GetFilterableAttributes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    attrs,
	})
}
