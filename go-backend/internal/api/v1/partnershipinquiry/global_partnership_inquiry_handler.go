package partnershipinquiry

import (
	"errors"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

const maxGlobalPartnershipInquiryRequestBytes = 24 << 10

var globalPartnershipInquiryIdempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{8,100}$`)

type GlobalPartnershipInquiryHandler struct {
	service *service.GlobalPartnershipInquiryService
}

type submitGlobalPartnershipInquiryRequest struct {
	IdempotencyKey  string `json:"idempotency_key"`
	PartnershipType string `json:"partnership_type"`
	BusinessType    string `json:"business_type"`
	Organization    string `json:"organization"`
	Name            string `json:"name"`
	Email           string `json:"email"`
	WhatsApp        string `json:"whatsapp"`
	WeChat          string `json:"wechat"`
	Message         string `json:"message"`
	Locale          string `json:"locale"`
}

func NewGlobalPartnershipInquiryHandler(inquiryService *service.GlobalPartnershipInquiryService) *GlobalPartnershipInquiryHandler {
	return &GlobalPartnershipInquiryHandler{service: inquiryService}
}

func (h *GlobalPartnershipInquiryHandler) SubmitGlobalPartnershipInquiry(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxGlobalPartnershipInquiryRequestBytes)
	var request submitGlobalPartnershipInquiryRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid partnership inquiry."})
		return
	}
	request.IdempotencyKey = strings.TrimSpace(request.IdempotencyKey)
	request.PartnershipType = strings.TrimSpace(request.PartnershipType)
	request.BusinessType = strings.TrimSpace(request.BusinessType)
	request.Organization = strings.TrimSpace(request.Organization)
	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.TrimSpace(request.Email)
	request.WhatsApp = strings.TrimSpace(request.WhatsApp)
	request.WeChat = strings.TrimSpace(request.WeChat)
	request.Message = strings.TrimSpace(request.Message)
	request.Locale = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(request.Locale), "_", "-"))
	if !globalPartnershipInquiryIdempotencyKeyPattern.MatchString(request.IdempotencyKey) ||
		!validGlobalPartnershipInquiryType(request.PartnershipType) ||
		!validGlobalPartnershipInquiryBusinessType(request.BusinessType) ||
		utf8.RuneCountInString(request.Name) == 0 || utf8.RuneCountInString(request.Name) > 100 ||
		utf8.RuneCountInString(request.Organization) > 200 ||
		utf8.RuneCountInString(request.WhatsApp) > 100 || strings.ContainsAny(request.WhatsApp, "\r\n") ||
		utf8.RuneCountInString(request.WeChat) > 100 || strings.ContainsAny(request.WeChat, "\r\n") ||
		utf8.RuneCountInString(request.Message) == 0 || utf8.RuneCountInString(request.Message) > 5000 ||
		utf8.RuneCountInString(request.Locale) > 20 ||
		!validGlobalPartnershipInquiryEmail(request.Email) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Please check the required inquiry details."})
		return
	}
	if h == nil || h.service == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Partnership inquiry service is unavailable."})
		return
	}
	inquiry, _, err := h.service.SubmitGlobalPartnershipInquiry(c.Request.Context(), service.GlobalPartnershipInquiryInput{
		IdempotencyKey:  request.IdempotencyKey,
		PartnershipType: request.PartnershipType,
		BusinessType:    request.BusinessType,
		Organization:    request.Organization,
		ContactName:     request.Name,
		ContactEmail:    request.Email,
		WhatsApp:        request.WhatsApp,
		WeChat:          request.WeChat,
		Message:         request.Message,
		Locale:          request.Locale,
	})
	if errors.Is(err, service.ErrGlobalPartnershipInquiryIdempotencyConflict) {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": "This inquiry key was already used with different details."})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Unable to save the partnership inquiry."})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success":      true,
		"inquiry_id":   inquiry.ID,
		"email_queued": true,
	})
}

func validGlobalPartnershipInquiryType(value string) bool {
	switch value {
	case "oem-odm", "dealer-builder", "teams-ambassadors":
		return true
	default:
		return false
	}
}

func validGlobalPartnershipInquiryBusinessType(value string) bool {
	switch value {
	case "brand", "bike_shop", "wheel_builder", "team", "rider", "other":
		return true
	default:
		return false
	}
}

func validGlobalPartnershipInquiryEmail(value string) bool {
	if value == "" || len(value) > 254 || strings.ContainsAny(value, "\r\n") {
		return false
	}
	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value
}
