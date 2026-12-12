package admin

import (
	"errors"
	"net/http"
	"strconv"

	"commerce-platform/internal/api/middleware"
	"commerce-platform/internal/domain/auth"
	"commerce-platform/internal/pkg/pagination"
	"commerce-platform/internal/pkg/response"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GlobalPartnershipInquiryAdminHandler struct {
	service *service.GlobalPartnershipInquiryService
}

func NewGlobalPartnershipInquiryAdminHandler(inquiryService *service.GlobalPartnershipInquiryService) *GlobalPartnershipInquiryAdminHandler {
	return &GlobalPartnershipInquiryAdminHandler{service: inquiryService}
}

func (h *GlobalPartnershipInquiryAdminHandler) ListGlobalPartnershipInquiries(c *gin.Context) {
	if h == nil || h.service == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Partnership inquiry service is unavailable."})
		return
	}
	params := pagination.ParsePagination(c)
	items, total, err := h.service.ListGlobalPartnershipInquirySummariesAndEmailDeliveryStatuses(c.Request.Context(), params.Page, params.PageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Unable to load partnership inquiries."})
		return
	}
	response.Success(c, gin.H{
		"inquiries": items,
		"pagination": gin.H{
			"page":        params.Page,
			"page_size":   params.PageSize,
			"total":       total,
			"total_pages": (int(total) + params.PageSize - 1) / params.PageSize,
		},
	})
}

func (h *GlobalPartnershipInquiryAdminHandler) GetGlobalPartnershipInquiry(c *gin.Context) {
	if h == nil || h.service == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Partnership inquiry service is unavailable."})
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid partnership inquiry ID."})
		return
	}
	inquiry, err := h.service.GetGlobalPartnershipInquiry(c.Request.Context(), uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Partnership inquiry not found."})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Unable to load partnership inquiry."})
		return
	}
	delivery, err := h.service.GetGlobalPartnershipInquiryEmailDeliveryStatus(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Unable to load partnership inquiry delivery status."})
		return
	}
	response.Success(c, gin.H{"inquiry": inquiry, "email": delivery})
}

func registerGlobalPartnershipInquiryRoutes(authenticated *gin.RouterGroup, handler *GlobalPartnershipInquiryAdminHandler) {
	group := authenticated.Group("/global-partnership-inquiries")
	group.Use(middleware.RequirePermission(auth.PermPartnershipInquiryView))
	group.GET("", handler.ListGlobalPartnershipInquiries)
	group.GET("/:id", handler.GetGlobalPartnershipInquiry)
}
