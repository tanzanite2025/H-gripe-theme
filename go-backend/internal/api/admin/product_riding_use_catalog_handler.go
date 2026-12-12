package admin

import (
	"errors"
	"net/http"
	"strconv"

	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductRidingUseCatalogHandler struct {
	service *service.ProductRidingUseCatalogService
}

type productRidingUseCatalogRequest struct {
	Code      string `json:"code" binding:"required"`
	NameZh    string `json:"name_zh" binding:"required"`
	NameEn    string `json:"name_en" binding:"required"`
	IsEnabled *bool  `json:"is_enabled" binding:"required"`
	SortOrder int    `json:"sort_order"`
}

func NewProductRidingUseCatalogHandler(catalogService *service.ProductRidingUseCatalogService) *ProductRidingUseCatalogHandler {
	return &ProductRidingUseCatalogHandler{service: catalogService}
}

func (h *ProductRidingUseCatalogHandler) List(c *gin.Context) {
	items, err := h.service.List(c.Query("include_disabled") == "true")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch product riding uses"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *ProductRidingUseCatalogHandler) Create(c *gin.Context) {
	var request productRidingUseCatalogRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := h.service.Create(productRidingUseCatalogInput(request, true))
	if err != nil {
		respondProductRidingUseCatalogError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item})
}

func (h *ProductRidingUseCatalogHandler) Update(c *gin.Context) {
	id, ok := parseProductRidingUseCatalogID(c)
	if !ok {
		return
	}
	var request productRidingUseCatalogRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := h.service.Update(id, productRidingUseCatalogInput(request, false))
	if err != nil {
		respondProductRidingUseCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func productRidingUseCatalogInput(request productRidingUseCatalogRequest, creating bool) service.ProductRidingUseCatalogInput {
	enabled := creating
	if request.IsEnabled != nil {
		enabled = *request.IsEnabled
	}
	return service.ProductRidingUseCatalogInput{
		Code:      request.Code,
		NameZh:    request.NameZh,
		NameEn:    request.NameEn,
		IsEnabled: enabled,
		SortOrder: request.SortOrder,
	}
}

func parseProductRidingUseCatalogID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product riding-use ID"})
		return 0, false
	}
	return uint(id), true
}

func respondProductRidingUseCatalogError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrProductRidingUseNotFound), errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Product riding use not found"})
	case errors.Is(err, service.ErrProductRidingUseCodeExists):
		c.JSON(http.StatusConflict, gin.H{"error": "Product riding-use code already exists"})
	case errors.Is(err, service.ErrProductRidingUseInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save product riding use"})
	}
}
