package admin

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"commerce-platform/internal/api/middleware"
	"commerce-platform/internal/domain/auth"
	"commerce-platform/internal/domain/axleinterfacecatalog"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BicycleAxleInterfaceStandardHandler struct {
	service *service.BicycleAxleInterfaceStandardService
}

type bicycleAxleInterfaceStandardRequest struct {
	StandardCode               string                        `json:"standard_code"`
	DisplayName                string                        `json:"display_name"`
	Position                   axleinterfacecatalog.Position `json:"position"`
	AxleType                   axleinterfacecatalog.AxleType `json:"axle_type"`
	HubOverLocknutDimensionMM  int                           `json:"hub_over_locknut_dimension_mm"`
	DropoutInterfaceDiameterMM *float64                      `json:"dropout_interface_diameter_mm"`
	InterfaceVariant           string                        `json:"interface_variant"`
	Notes                      string                        `json:"notes"`
	SortOrder                  int                           `json:"sort_order"`
}

type bicycleAxleInterfaceSourceRequest struct {
	SourceType         axleinterfacecatalog.SourceType `json:"source_type"`
	PublisherName      string                          `json:"publisher_name"`
	DocumentTitle      string                          `json:"document_title"`
	SourceURL          string                          `json:"source_url"`
	DocumentIdentifier string                          `json:"document_identifier"`
	PageReference      string                          `json:"page_reference"`
	PublishedAt        *time.Time                      `json:"published_at"`
	SourceVersion      string                          `json:"source_version"`
}

type bicycleAxleInterfaceSourceReviewRequest struct {
	ReviewStatus   axleinterfacecatalog.SourceReviewStatus `json:"review_status"`
	ReviewedFields []string                                `json:"reviewed_fields"`
	ReviewNotes    string                                  `json:"review_notes"`
}

type bicycleAxleInterfaceStandardLifecycleRequest struct {
	LifecycleStatus axleinterfacecatalog.LifecycleStatus `json:"lifecycle_status"`
	Reason          string                               `json:"reason"`
}

func NewBicycleAxleInterfaceStandardHandler(
	standardService *service.BicycleAxleInterfaceStandardService,
) *BicycleAxleInterfaceStandardHandler {
	return &BicycleAxleInterfaceStandardHandler{service: standardService}
}

func (handler *BicycleAxleInterfaceStandardHandler) List(c *gin.Context) {
	page, pageSize := parseFitmentPagination(c)
	standards, total, err := handler.service.List(service.BicycleAxleInterfaceStandardListInput{
		Page:                 page,
		PageSize:             pageSize,
		Search:               c.Query("search"),
		Position:             axleinterfacecatalog.Position(c.Query("position")),
		AxleType:             axleinterfacecatalog.AxleType(c.Query("axle_type")),
		LifecycleStatus:      axleinterfacecatalog.LifecycleStatus(c.Query("lifecycle_status")),
		IncludeReviewHistory: true,
	})
	if err != nil {
		respondBicycleAxleInterfaceStandardError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"standards": standards,
		"pagination": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

func (handler *BicycleAxleInterfaceStandardHandler) Get(c *gin.Context) {
	id, ok := parseBicycleAxleInterfaceStandardID(c, "axle interface standard ID")
	if !ok {
		return
	}
	standard, err := handler.service.Get(id)
	if err != nil {
		respondBicycleAxleInterfaceStandardError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"standard": standard})
}

func (handler *BicycleAxleInterfaceStandardHandler) Create(c *gin.Context) {
	var request bicycleAxleInterfaceStandardRequest
	if err := bindFitmentJSON(c, &request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	standard, err := handler.service.Create(toBicycleAxleInterfaceStandardInput(request))
	if err != nil {
		respondBicycleAxleInterfaceStandardError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"standard": standard})
}

func (handler *BicycleAxleInterfaceStandardHandler) UpdateDraft(c *gin.Context) {
	id, ok := parseBicycleAxleInterfaceStandardID(c, "axle interface standard ID")
	if !ok {
		return
	}
	var request bicycleAxleInterfaceStandardRequest
	if err := bindFitmentJSON(c, &request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	standard, err := handler.service.UpdateDraft(id, toBicycleAxleInterfaceStandardInput(request))
	if err != nil {
		respondBicycleAxleInterfaceStandardError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"standard": standard})
}

func (handler *BicycleAxleInterfaceStandardHandler) AddSource(c *gin.Context) {
	standardID, ok := parseBicycleAxleInterfaceStandardID(c, "axle interface standard ID")
	if !ok {
		return
	}
	var request bicycleAxleInterfaceSourceRequest
	if err := bindFitmentJSON(c, &request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	standard, err := handler.service.AddSource(standardID, service.BicycleAxleInterfaceSourceInput{
		SourceType:         request.SourceType,
		PublisherName:      request.PublisherName,
		DocumentTitle:      request.DocumentTitle,
		SourceURL:          request.SourceURL,
		DocumentIdentifier: request.DocumentIdentifier,
		PageReference:      request.PageReference,
		PublishedAt:        request.PublishedAt,
		SourceVersion:      request.SourceVersion,
	})
	if err != nil {
		respondBicycleAxleInterfaceStandardError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"standard": standard})
}

func (handler *BicycleAxleInterfaceStandardHandler) ReviewSource(c *gin.Context) {
	standardID, ok := parseBicycleAxleInterfaceStandardID(c, "axle interface standard ID")
	if !ok {
		return
	}
	sourceIDValue, err := strconv.ParseUint(c.Param("source_id"), 10, 32)
	if err != nil || sourceIDValue == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid axle interface source evidence ID"})
		return
	}
	userID, authenticated := currentAdminUserID(c)
	if !authenticated {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "administrator identity is unavailable"})
		return
	}
	var request bicycleAxleInterfaceSourceReviewRequest
	if err := bindFitmentJSON(c, &request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	standard, err := handler.service.ReviewSource(standardID, uint(sourceIDValue), service.BicycleAxleInterfaceSourceReviewInput{
		ReviewStatus:   request.ReviewStatus,
		ReviewedFields: request.ReviewedFields,
		ReviewNotes:    request.ReviewNotes,
		ReviewerUserID: userID,
	})
	if err != nil {
		respondBicycleAxleInterfaceStandardError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"standard": standard})
}

func (handler *BicycleAxleInterfaceStandardHandler) UpdateLifecycleStatus(c *gin.Context) {
	id, ok := parseBicycleAxleInterfaceStandardID(c, "axle interface standard ID")
	if !ok {
		return
	}
	userID, authenticated := currentAdminUserID(c)
	if !authenticated {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "administrator identity is unavailable"})
		return
	}
	var request bicycleAxleInterfaceStandardLifecycleRequest
	if err := bindFitmentJSON(c, &request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	standard, err := handler.service.UpdateLifecycleStatus(id, service.BicycleAxleInterfaceStandardLifecycleInput{
		LifecycleStatus: request.LifecycleStatus,
		ChangedByUserID: userID,
		Reason:          request.Reason,
	})
	if err != nil {
		respondBicycleAxleInterfaceStandardError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"standard": standard})
}

func toBicycleAxleInterfaceStandardInput(
	request bicycleAxleInterfaceStandardRequest,
) service.BicycleAxleInterfaceStandardInput {
	return service.BicycleAxleInterfaceStandardInput{
		StandardCode:               request.StandardCode,
		DisplayName:                request.DisplayName,
		Position:                   request.Position,
		AxleType:                   request.AxleType,
		HubOverLocknutDimensionMM:  request.HubOverLocknutDimensionMM,
		DropoutInterfaceDiameterMM: request.DropoutInterfaceDiameterMM,
		InterfaceVariant:           request.InterfaceVariant,
		Notes:                      request.Notes,
		SortOrder:                  request.SortOrder,
	}
}

func parseBicycleAxleInterfaceStandardID(c *gin.Context, label string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid " + label})
		return 0, false
	}
	return uint(id), true
}

func respondBicycleAxleInterfaceStandardError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrBicycleAxleInterfaceStandardNotFound), errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "bicycle axle interface standard not found"})
	case errors.Is(err, service.ErrBicycleAxleInterfaceStandardDuplicate):
		c.JSON(http.StatusConflict, gin.H{"error": "standard_code already exists"})
	case errors.Is(err, service.ErrBicycleAxleInterfaceStandardInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to manage bicycle axle interface standard"})
	}
}

func registerBicycleAxleInterfaceStandardRoutes(
	authenticated *gin.RouterGroup,
	handler *BicycleAxleInterfaceStandardHandler,
) {
	standards := authenticated.Group("/axle-interface-standards")
	standards.Use(middleware.RequireAnyPermission(auth.PermFitmentCatalogView, auth.PermProductView))
	standards.GET("", handler.List)
	standards.GET("/:id", handler.Get)
	standards.POST("", middleware.RequirePermission(auth.PermFitmentCatalogCreate), handler.Create)
	standards.PUT("/:id", middleware.RequirePermission(auth.PermFitmentCatalogEdit), handler.UpdateDraft)
	standards.POST("/:id/sources", middleware.RequirePermission(auth.PermFitmentCatalogCreate), handler.AddSource)
	standards.PATCH("/:id/sources/:source_id/review", middleware.RequirePermission(auth.PermFitmentCatalogEdit), handler.ReviewSource)
	standards.PATCH("/:id/status", middleware.RequirePermission(auth.PermFitmentCatalogEdit), handler.UpdateLifecycleStatus)
}
