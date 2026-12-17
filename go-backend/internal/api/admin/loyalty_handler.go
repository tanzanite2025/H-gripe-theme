package admin

import (
	"strconv"

	"commerce-platform/internal/pkg/apierror"
	"commerce-platform/internal/pkg/pagination"
	"commerce-platform/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

func (h *MarketingHandler) ListLoyaltyTransactions(c *gin.Context) {
	params := pagination.ParsePagination(c)
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)
	if userID == 0 {
		response.SuccessWithMessage(c, "please provide user_id", gin.H{
			"transactions": []interface{}{},
			"total":        0,
			"page":         params.Page,
			"page_size":    params.PageSize,
		})
		return
	}

	transactions, total, err := h.marketingService.ListLoyaltyTransactions(uint(userID), params.Page, params.PageSize)
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}

	response.Paged(c, gin.H{"transactions": transactions}, params.Page, params.PageSize, total)
}

func (h *MarketingHandler) CreateLoyaltyTransaction(c *gin.Context) {
	var request struct {
		UserID      uint   `json:"user_id" binding:"required"`
		Points      int    `json:"points" binding:"required"`
		Description string `json:"description" binding:"required"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		apierror.RespondValidationError(c, err.Error())
		return
	}

	transaction, err := h.marketingService.AdminAdjustPointsWithTransaction(request.UserID, request.Points, request.Description)
	if err != nil {
		apierror.RespondBadRequest(c, err.Error())
		return
	}
	response.Created(c, gin.H{"transaction": transaction})
}

func (h *MarketingHandler) ListCheckIns(c *gin.Context) {
	params := pagination.ParsePagination(c)
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)
	if userID == 0 {
		apierror.RespondBadRequest(c, "please provide user_id")
		return
	}

	checkIns, total, err := h.marketingService.ListCheckIns(uint(userID), params.Page, params.PageSize)
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}

	response.Paged(c, gin.H{"check_ins": checkIns}, params.Page, params.PageSize, total)
}
