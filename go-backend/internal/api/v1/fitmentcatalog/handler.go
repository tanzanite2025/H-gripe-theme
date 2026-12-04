package fitmentcatalog

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	frameEntries                  *service.FrameFitmentEntryService
	forkEntries                   *service.ForkFitmentEntryService
	bicycleAxleInterfaceStandards *service.BicycleAxleInterfaceStandardService
	bicycleWheelsetFitment        *service.BicycleModelWheelsetFitmentService
}

const publicFitmentCatalogMaximumPageSize = 20

func NewHandler(
	frameEntries *service.FrameFitmentEntryService,
	forkEntries *service.ForkFitmentEntryService,
	bicycleAxleInterfaceStandards *service.BicycleAxleInterfaceStandardService,
	bicycleWheelsetFitment *service.BicycleModelWheelsetFitmentService,
) *Handler {
	return &Handler{
		frameEntries:                  frameEntries,
		forkEntries:                   forkEntries,
		bicycleAxleInterfaceStandards: bicycleAxleInterfaceStandards,
		bicycleWheelsetFitment:        bicycleWheelsetFitment,
	}
}

func (h *Handler) RegisterRoutes(group *gin.RouterGroup) {
	group.GET("/bicycle-wheelset-options", h.ListBicycleWheelsetOptions)
	group.GET("/axle-interface-standards", h.ListActiveAxleInterfaceStandards)
	group.GET("/frame-entries", h.ListFrameEntries)
	group.GET("/frame-entries/:id", h.GetFrameEntry)
	group.GET("/fork-entries", h.ListForkEntries)
	group.GET("/fork-entries/:id", h.GetForkEntry)
}

func (h *Handler) ListActiveAxleInterfaceStandards(c *gin.Context) {
	if h.bicycleAxleInterfaceStandards == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "bicycle axle interface standards are unavailable"})
		return
	}

	page, pageSize := parsePagination(c)
	active := axleinterfacecatalog.LifecycleStatusActive
	standards, total, err := h.bicycleAxleInterfaceStandards.List(service.BicycleAxleInterfaceStandardListInput{
		Page:            page,
		PageSize:        pageSize,
		LifecycleStatus: active,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load active bicycle axle interface standards"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"standards":  newUsableAxleInterfaceStandardResponses(standards),
		"pagination": newPaginationResponse(page, pageSize, total),
	}})
}

func (h *Handler) ListBicycleWheelsetOptions(c *gin.Context) {
	search := strings.TrimSpace(c.Query("search"))
	if search != "" && len([]rune(search)) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "search must contain at least two characters"})
		return
	}
	if h.bicycleWheelsetFitment == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "bicycle wheelset fitment is unavailable"})
		return
	}

	result, err := h.bicycleWheelsetFitment.ListBicycleWheelsetOptions(service.BicycleModelWheelsetFitmentListInput{
		Search: search,
	})
	if err != nil {
		if errors.Is(err, service.ErrBicycleModelWheelsetFitmentInvalid) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load bicycle wheelset fitment"})
		return
	}

	brandGroups := make([]bicycleWheelsetBrandGroupResponse, 0, len(result.BrandGroups))
	for _, group := range result.BrandGroups {
		brandGroup := bicycleWheelsetBrandGroupResponse{
			BrandName: group.BrandName,
			Options:   make([]bicycleWheelsetOptionResponse, 0, len(group.Options)),
		}
		for _, option := range group.Options {
			optionResponse := bicycleWheelsetOptionResponse{
				Frame:                 newFrameEntryResponse(option.Frame, option.FrameLatestVerifiedAt),
				Fork:                  newForkEntryResponse(option.Fork, option.ForkLatestVerifiedAt),
				SelectionStatus:       option.SelectionStatus,
				UnavailabilityReasons: option.UnavailabilityReasons,
			}
			if option.SelectionStatus == service.BicycleModelWheelsetSelectionStatusAvailable {
				optionResponse.WheelsetProductQuery = &wheelsetProductQueryResponse{
					CategorySlug: "wheelset",
					SpecFilters:  option.WheelsetProductSpecFilters,
				}
			}
			brandGroup.Options = append(brandGroup.Options, optionResponse)
		}
		brandGroups = append(brandGroups, brandGroup)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"brand_groups":            brandGroups,
		"requires_refined_search": result.RequiresRefinedSearch,
	}})
}

func (h *Handler) ListFrameEntries(c *gin.Context) {
	page, pageSize := parsePagination(c)
	year, ok := parseYear(c)
	if !ok {
		return
	}
	enabled := true
	entries, total, err := h.frameEntries.List(service.FrameFitmentEntryListInput{
		Page:                           page,
		PageSize:                       pageSize,
		Search:                         c.Query("search"),
		IsEnabled:                      &enabled,
		Year:                           year,
		RequireCurrentVerifiedEvidence: true,
	})
	if err != nil {
		respondFitmentCatalogError(c, err)
		return
	}

	responses := make([]frameEntryResponse, 0, len(entries))
	for _, entry := range entries {
		detail, err := h.frameEntries.Get(entry.ID)
		if err != nil {
			respondFitmentCatalogError(c, err)
			return
		}
		if detail == nil || !detail.IsEnabled {
			continue
		}
		latestVerifiedAt, err := h.frameEntries.LatestCurrentVerifiedEvidenceAt(detail.ID)
		if err != nil {
			respondFitmentCatalogError(c, err)
			return
		}
		responses = append(responses, newFrameEntryResponse(detail, latestVerifiedAt))
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"frame_entries": responses,
		"pagination":    newPaginationResponse(page, pageSize, total),
	}})
}

func (h *Handler) GetFrameEntry(c *gin.Context) {
	id, ok := parseID(c, "frame fitment entry ID")
	if !ok {
		return
	}

	entry, err := h.frameEntries.Get(id)
	if err != nil {
		respondFitmentCatalogError(c, err)
		return
	}
	if entry == nil || !entry.IsEnabled {
		c.JSON(http.StatusNotFound, gin.H{"error": "frame fitment entry not found"})
		return
	}
	verified, err := h.frameEntries.HasCurrentVerifiedEvidence(id)
	if err != nil {
		respondFitmentCatalogError(c, err)
		return
	}
	if !verified {
		c.JSON(http.StatusNotFound, gin.H{"error": "frame fitment entry not found"})
		return
	}
	latestVerifiedAt, err := h.frameEntries.LatestCurrentVerifiedEvidenceAt(entry.ID)
	if err != nil {
		respondFitmentCatalogError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"entry": newFrameEntryResponse(entry, latestVerifiedAt)}})
}

func (h *Handler) ListForkEntries(c *gin.Context) {
	page, pageSize := parsePagination(c)
	year, ok := parseYear(c)
	if !ok {
		return
	}
	enabled := true
	entries, total, err := h.forkEntries.List(service.ForkFitmentEntryListInput{
		Page:                           page,
		PageSize:                       pageSize,
		Search:                         c.Query("search"),
		IsEnabled:                      &enabled,
		Year:                           year,
		RequireCurrentVerifiedEvidence: true,
	})
	if err != nil {
		respondFitmentCatalogError(c, err)
		return
	}

	responses := make([]forkEntryResponse, 0, len(entries))
	for _, entry := range entries {
		detail, err := h.forkEntries.Get(entry.ID)
		if err != nil {
			respondFitmentCatalogError(c, err)
			return
		}
		if detail == nil || !detail.IsEnabled {
			continue
		}
		latestVerifiedAt, err := h.forkEntries.LatestCurrentVerifiedEvidenceAt(detail.ID)
		if err != nil {
			respondFitmentCatalogError(c, err)
			return
		}
		responses = append(responses, newForkEntryResponse(detail, latestVerifiedAt))
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"fork_entries": responses,
		"pagination":   newPaginationResponse(page, pageSize, total),
	}})
}

func (h *Handler) GetForkEntry(c *gin.Context) {
	id, ok := parseID(c, "fork fitment entry ID")
	if !ok {
		return
	}

	entry, err := h.forkEntries.Get(id)
	if err != nil {
		respondFitmentCatalogError(c, err)
		return
	}
	if entry == nil || !entry.IsEnabled {
		c.JSON(http.StatusNotFound, gin.H{"error": "fork fitment entry not found"})
		return
	}
	verified, err := h.forkEntries.HasCurrentVerifiedEvidence(id)
	if err != nil {
		respondFitmentCatalogError(c, err)
		return
	}
	if !verified {
		c.JSON(http.StatusNotFound, gin.H{"error": "fork fitment entry not found"})
		return
	}
	latestVerifiedAt, err := h.forkEntries.LatestCurrentVerifiedEvidenceAt(entry.ID)
	if err != nil {
		respondFitmentCatalogError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"entry": newForkEntryResponse(entry, latestVerifiedAt)}})
}

func parsePagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", strconv.Itoa(publicFitmentCatalogMaximumPageSize)))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > publicFitmentCatalogMaximumPageSize {
		pageSize = publicFitmentCatalogMaximumPageSize
	}
	return page, pageSize
}

func parseID(c *gin.Context, label string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid " + label})
		return 0, false
	}
	return uint(id), true
}

func parseYear(c *gin.Context) (*int, bool) {
	raw := strings.TrimSpace(c.Query("year"))
	if raw == "" {
		return nil, true
	}
	year, err := strconv.Atoi(raw)
	if err != nil || year < 1800 || year > 2200 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "year must be an integer between 1800 and 2200"})
		return nil, false
	}
	return &year, true
}

func normalizeQueryToken(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func respondFitmentCatalogError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrFrameFitmentEntryNotFound),
		errors.Is(err, service.ErrForkFitmentEntryNotFound),
		errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "fitment catalog record not found"})
	case errors.Is(err, service.ErrFrameFitmentEntryInvalid),
		errors.Is(err, service.ErrForkFitmentEntryInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load fitment catalog"})
	}
}
