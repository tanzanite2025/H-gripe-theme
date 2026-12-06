package ticket

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"commerce-platform/internal/domain/user"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

const publicGlobalPartnershipInquiryMaxRequestBytes = 12 << 10

type publicGlobalPartnershipInquiryRequest struct {
	ClientMessageID string `json:"client_message_id"`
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

func (h *Handler) SendPublicGlobalPartnershipInquiryToCustomerServiceChatAndAgentEmail(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, publicGlobalPartnershipInquiryMaxRequestBytes)
	var request publicGlobalPartnershipInquiryRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid partnership enquiry."})
		return
	}

	request.ClientMessageID = strings.TrimSpace(request.ClientMessageID)
	request.PartnershipType = strings.TrimSpace(request.PartnershipType)
	request.BusinessType = strings.TrimSpace(request.BusinessType)
	request.Organization = strings.TrimSpace(request.Organization)
	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.TrimSpace(request.Email)
	request.WhatsApp = strings.TrimSpace(request.WhatsApp)
	request.WeChat = strings.TrimSpace(request.WeChat)
	request.Message = strings.TrimSpace(request.Message)
	request.Locale = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(request.Locale), "_", "-"))
	if !isValidPublicCustomerServiceClientMessageID(request.ClientMessageID) ||
		!isValidGlobalPartnershipInquiryType(request.PartnershipType) ||
		!isValidGlobalPartnershipInquiryBusinessType(request.BusinessType) ||
		utf8.RuneCountInString(request.Name) == 0 || utf8.RuneCountInString(request.Name) > 100 ||
		utf8.RuneCountInString(request.Organization) > 200 ||
		utf8.RuneCountInString(request.WhatsApp) > 100 || strings.ContainsAny(request.WhatsApp, "\r\n") ||
		utf8.RuneCountInString(request.WeChat) > 100 || strings.ContainsAny(request.WeChat, "\r\n") ||
		utf8.RuneCountInString(request.Message) == 0 || utf8.RuneCountInString(request.Message) > 5000 ||
		!isValidGlobalPartnershipInquiryEmail(request.Email) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Please check the required enquiry details."})
		return
	}

	owner := h.publicCustomerOwner(c)
	conversation, err := h.ticketService.GetOrCreatePublicCustomerServiceConversation(owner, 0)
	if err != nil {
		writePublicCustomerServiceError(c, err)
		return
	}
	messageContent := formatPublicGlobalPartnershipInquiryChatMessage(request)
	conversation, persistedMessage, wasReplay, err := h.ticketService.AddPublicCustomerServiceMessageWithIdempotencyKey(
		publicConversationID(conversation),
		owner,
		request.ClientMessageID,
		messageContent,
		conversation.AssignedTo,
		"text",
		"",
		"",
	)
	if err != nil {
		if errors.Is(err, service.ErrCustomerServiceMessageIdempotencyConflict) {
			c.JSON(http.StatusConflict, gin.H{"success": false, "message": "This enquiry was already submitted with different details."})
			return
		}
		writePublicCustomerServiceError(c, err)
		return
	}
	if persistedMessage == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Unable to save the partnership enquiry."})
		return
	}

	conversationID := publicConversationID(conversation)
	if !wasReplay {
		h.touchCustomerServiceVisitorProfile(c, owner, request.Email, "public_partnership_inquiry", request.Locale)
		h.publishPublicCustomerServiceMessageCreated(
			conversation,
			persistedMessage.ID,
			persistedMessage.CreatedAt,
			publicCustomerServiceRealtimeActor(owner),
		)
	}

	emailSent := false
	if !wasReplay {
		emailSent = h.sendPublicGlobalPartnershipInquiryEmail(request, conversationID)
	}
	response := publicCustomerServiceMessageResponse(*persistedMessage, conversationID, request.Name, h.mediaService, h.conversationAttachmentAccess)
	c.JSON(http.StatusOK, gin.H{
		"success":         true,
		"conversation_id": conversationID,
		"email_sent":      emailSent,
		"data":            response,
	})
}

func (h *Handler) sendPublicGlobalPartnershipInquiryEmail(request publicGlobalPartnershipInquiryRequest, conversationID string) bool {
	if h.partnershipInquiryEmail == nil || h.ticketService == nil {
		return false
	}
	profiles, err := h.ticketService.ListCustomerServiceAgentProfiles(100)
	if err != nil {
		log.Printf("global partnership enquiry could not load customer-service email recipients: conversation=%s error=%v", conversationID, err)
		return false
	}
	recipients := publicGlobalPartnershipInquirySupportEmailRecipients(profiles)
	if len(recipients) == 0 {
		log.Printf("global partnership enquiry has no configured customer-service email recipients: conversation=%s", conversationID)
		return false
	}
	if err := h.partnershipInquiryEmail.SendEmail(
		recipients,
		publicGlobalPartnershipInquiryEmailSubject(request.PartnershipType),
		formatPublicGlobalPartnershipInquiryEmailBody(request, conversationID),
	); err != nil {
		log.Printf("global partnership enquiry email notification failed: conversation=%s error=%v", conversationID, err)
		return false
	}
	return true
}

func isValidGlobalPartnershipInquiryType(value string) bool {
	switch value {
	case "oem-odm", "dealer-builder", "teams-ambassadors":
		return true
	default:
		return false
	}
}

func isValidGlobalPartnershipInquiryBusinessType(value string) bool {
	switch value {
	case "brand", "bike_shop", "wheel_builder", "team", "rider", "other":
		return true
	default:
		return false
	}
}

func isValidGlobalPartnershipInquiryEmail(value string) bool {
	if len(value) == 0 || len(value) > 254 || strings.ContainsAny(value, "\r\n") {
		return false
	}
	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value
}

func publicGlobalPartnershipInquirySupportEmailRecipients(profiles []user.AgentProfile) []string {
	recipients := make([]string, 0, len(profiles))
	seen := make(map[string]struct{}, len(profiles))
	for _, profile := range profiles {
		address := strings.TrimSpace(profile.PublicEmail())
		if !isValidGlobalPartnershipInquiryEmail(address) {
			continue
		}
		key := strings.ToLower(address)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		recipients = append(recipients, address)
	}
	return recipients
}

func formatPublicGlobalPartnershipInquiryChatMessage(request publicGlobalPartnershipInquiryRequest) string {
	labels := publicGlobalPartnershipInquiryFieldLabels(request.Locale)
	lines := []string{
		labels.title,
		fmt.Sprintf("%s: %s", labels.partnershipType, publicGlobalPartnershipInquiryTypeLabel(request.PartnershipType, request.Locale)),
		fmt.Sprintf("%s: %s", labels.businessType, publicGlobalPartnershipInquiryBusinessTypeLabel(request.BusinessType, request.Locale)),
		fmt.Sprintf("%s: %s", labels.organization, emptyPublicInquiryValue(request.Organization, labels.notProvided)),
		fmt.Sprintf("%s: %s", labels.name, request.Name),
		fmt.Sprintf("%s: %s", labels.email, request.Email),
	}
	if request.WhatsApp != "" {
		lines = append(lines, fmt.Sprintf("%s: %s", labels.whatsapp, request.WhatsApp))
	}
	if request.WeChat != "" {
		lines = append(lines, fmt.Sprintf("%s: %s", labels.wechat, request.WeChat))
	}
	lines = append(lines, labels.message, request.Message)
	return strings.Join(lines, "\n")
}

func formatPublicGlobalPartnershipInquiryEmailBody(request publicGlobalPartnershipInquiryRequest, conversationID string) string {
	return formatPublicGlobalPartnershipInquiryChatMessage(request) + "\n\nConversation ID: " + conversationID
}

func publicGlobalPartnershipInquiryEmailSubject(partnershipType string) string {
	subjects := map[string]string{
		"oem-odm":           "OEM / ODM partnership enquiry",
		"dealer-builder":    "Dealer / wheel builder wholesale enquiry",
		"teams-ambassadors": "Team / cycling ambassador partnership enquiry",
	}
	return "Global partnership: " + subjects[partnershipType]
}

type publicGlobalPartnershipInquiryFieldLabelSet struct {
	title           string
	partnershipType string
	businessType    string
	organization    string
	name            string
	email           string
	whatsapp        string
	wechat          string
	message         string
	notProvided     string
}

func publicGlobalPartnershipInquiryFieldLabels(locale string) publicGlobalPartnershipInquiryFieldLabelSet {
	if strings.HasPrefix(strings.ToLower(locale), "zh") {
		return publicGlobalPartnershipInquiryFieldLabelSet{
			title:           "全球合作伙伴咨询",
			partnershipType: "合作方向",
			businessType:    "您的身份",
			organization:    "公司或组织",
			name:            "联系人",
			email:           "联系邮箱",
			whatsapp:        "WhatsApp",
			wechat:          "微信号 / 手机号",
			message:         "合作意向",
			notProvided:     "未填写",
		}
	}
	return publicGlobalPartnershipInquiryFieldLabelSet{
		title:           "Global partnership enquiry",
		partnershipType: "Partnership type",
		businessType:    "Business type",
		organization:    "Company or organization",
		name:            "Contact name",
		email:           "Contact email",
		whatsapp:        "WhatsApp",
		wechat:          "WeChat ID / phone",
		message:         "Project details",
		notProvided:     "Not provided",
	}
}

func publicGlobalPartnershipInquiryTypeLabel(value, locale string) string {
	labels := map[string][2]string{
		"oem-odm":           {"OEM / ODM 品牌代工", "OEM / ODM brand manufacturing"},
		"dealer-builder":    {"车店 / 编轮技师批发", "Bike shop / wheel builder wholesale"},
		"teams-ambassadors": {"车队 / 骑行大使合作", "Team / cycling ambassador partnership"},
	}
	return localizedPublicGlobalPartnershipInquiryLabel(labels[value], locale)
}

func publicGlobalPartnershipInquiryBusinessTypeLabel(value, locale string) string {
	labels := map[string][2]string{
		"brand":         {"自行车品牌", "Bicycle brand"},
		"bike_shop":     {"车店 / 经销商", "Bike shop / dealer"},
		"wheel_builder": {"独立编轮技师", "Independent wheel builder"},
		"team":          {"车队 / 俱乐部", "Team / cycling club"},
		"rider":         {"个人车手", "Individual rider"},
		"other":         {"其他", "Other"},
	}
	return localizedPublicGlobalPartnershipInquiryLabel(labels[value], locale)
}

func localizedPublicGlobalPartnershipInquiryLabel(label [2]string, locale string) string {
	if strings.HasPrefix(strings.ToLower(locale), "zh") {
		return label[0]
	}
	return label[1]
}

func emptyPublicInquiryValue(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
