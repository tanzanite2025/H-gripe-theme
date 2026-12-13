package ticket

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"commerce-platform/internal/api/restrictedmediaresponse"
	ticketdomain "commerce-platform/internal/domain/ticket"
	"commerce-platform/internal/pkg/locales"
	"commerce-platform/internal/pkg/upload"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

const publicCustomerServiceAttachmentMaxRequestBytes = 6 << 20

func (h *Handler) EnsurePublicCustomerServiceConversation(c *gin.Context) {
	restrictedmediaresponse.SetConversationAttachmentPrivateResponseHeaders(c)
	var req struct {
		AgentID string `json:"agent_id"`
		Locale  string `json:"locale"`
	}
	if c.Request != nil && c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "[CRITICAL] " + err.Error()})
			return
		}
	}

	agentID := parseCustomerServiceAgentID(req.AgentID)
	owner := h.publicCustomerOwner(c)
	t, err := h.ticketService.GetOrCreatePublicCustomerServiceConversation(
		owner,
		agentID,
	)
	if err != nil {
		writePublicCustomerServiceError(c, err)
		return
	}

	conversationID := publicConversationID(t)
	h.touchCustomerServiceVisitorProfile(c, owner, "", "public_chat", req.Locale)
	responseData := gin.H{
		"conversation_id": conversationID,
		"lastAgentId":     zeroToNil(t.AssignedTo),
	}

	_, _, autoReplyMessage, autoReplyErr := h.ticketService.GetWelcomeMessage(
		conversationID,
		owner,
		agentID,
		publicCustomerServiceLocale(c, req.Locale),
	)
	if autoReplyErr != nil {
		log.Printf("customer-service welcome auto reply failed: conversation=%s error=%v", conversationID, autoReplyErr)
	} else if autoReplyMessage != nil {
		autoReplyPayload := publicCustomerServiceMessageResponse(*autoReplyMessage, conversationID, "", h.mediaService, h.conversationAttachmentAccess)
		h.publishPublicCustomerServiceMessageCreated(
			t,
			autoReplyMessage.ID,
			autoReplyMessage.CreatedAt,
			service.CustomerServiceRealtimeActor{Kind: "system"},
		)
		responseData["auto_reply"] = gin.H{
			"message": autoReplyPayload,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":         true,
		"hasConversation": true,
		"conversation_id": conversationID,
		"lastAgentId":     zeroToNil(t.AssignedTo),
		"data":            responseData,
	})
}

func (h *Handler) HasPublicCustomerServiceConversation(c *gin.Context) {
	owner := h.existingPublicCustomerOwner(c)
	hasConversation, conversationID, lastAgentID, err := h.ticketService.HasPublicCustomerServiceConversation(owner)
	if err != nil {
		writePublicCustomerServiceError(c, err)
		return
	}
	if hasConversation && h.refreshExistingCustomerServiceVisitorProfile(c, owner) {
		if conversation, lookupErr := h.ticketService.GetPublicCustomerServiceConversation(conversationID, owner); lookupErr == nil {
			h.publishPublicCustomerServiceEventToAudience(
				service.CustomerServiceEventContextUpdated,
				conversation,
				publicCustomerServiceRealtimeActor(owner),
				service.CustomerServiceRealtimeAudienceBackoffice,
				gin.H{"source": "visitor_timezone"},
			)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"hasConversation": hasConversation,
		"conversation_id": conversationID,
		"lastAgentId":     zeroToNil(lastAgentID),
	})
}

func (h *Handler) GetPublicCustomerServiceUnreadSummary(c *gin.Context) {
	summary, err := h.ticketService.GetPublicCustomerServiceUnreadSummaryForOwner(h.existingPublicCustomerOwner(c))
	if err != nil {
		writePublicCustomerServiceError(c, err)
		return
	}
	writePublicCustomerServiceUnreadSummary(c, summary)
}

func (h *Handler) MarkPublicCustomerServiceMessagesRead(c *gin.Context) {
	var request struct {
		LastReadMessageID string `json:"last_read_message_id" binding:"required"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "[CRITICAL] invalid customer-service read cursor"})
		return
	}
	cursorText := strings.TrimSpace(request.LastReadMessageID)
	cursorValue, parseErr := strconv.ParseUint(cursorText, 10, strconv.IntSize)
	if cursorText == "" || cursorText != request.LastReadMessageID || parseErr != nil || strconv.FormatUint(cursorValue, 10) != cursorText {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "[CRITICAL] invalid customer-service read cursor"})
		return
	}

	summary, mutation, err := h.ticketService.MarkPublicCustomerServiceMessagesRead(
		c.Param("conversation_id"),
		h.existingPublicCustomerOwner(c),
		uint(cursorValue),
	)
	if err != nil {
		writePublicCustomerServiceError(c, err)
		return
	}
	h.publishPublicCustomerServiceRealtimeMutation(mutation)
	writePublicCustomerServiceUnreadSummary(c, summary)
}

func writePublicCustomerServiceUnreadSummary(c *gin.Context, summary service.CustomerServiceUnreadSummary) {
	c.JSON(http.StatusOK, gin.H{
		"success":                       true,
		"conversation_id":               summary.ConversationID,
		"customer_last_read_message_id": strconv.FormatUint(uint64(summary.LastReadMessageID), 10),
		"customer_unread_count":         summary.UnreadCount,
	})
}

func (h *Handler) publishPublicCustomerServiceRealtimeMutation(mutation *service.CustomerServiceRealtimeMutation) {
	if h.customerServiceEvents == nil || mutation == nil {
		return
	}
	for _, event := range mutation.RealtimeEvents() {
		h.customerServiceEvents.Publish(event)
	}
}

func (h *Handler) SendPublicCustomerServiceMessage(c *gin.Context) {
	restrictedmediaresponse.SetConversationAttachmentPrivateResponseHeaders(c)
	var req struct {
		ConversationID   string                                                             `json:"conversation_id"`
		ClientMessageID  string                                                             `json:"client_message_id"`
		Message          string                                                             `json:"message" binding:"required"`
		SenderType       string                                                             `json:"sender_type"`
		SenderName       string                                                             `json:"sender_name" binding:"required"`
		SenderEmail      string                                                             `json:"sender_email"`
		AgentID          string                                                             `json:"agent_id"`
		Locale           string                                                             `json:"locale"`
		MessageType      string                                                             `json:"message_type"`
		Metadata         json.RawMessage                                                    `json:"metadata"`
		AttachmentURL    string                                                             `json:"attachment_url"`
		Attachments      []string                                                           `json:"attachments"`
		MediaAttachments []ticketdomain.CustomerServiceMessageMediaAttachmentBindingRequest `json:"media_attachments"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, ticketMessageJSONMaxBytes)
	if err := c.ShouldBindJSON(&req); err != nil {
		respondPublicCustomerServiceJSONBindError(c, err)
		return
	}

	conversationID := strings.TrimSpace(req.ConversationID)
	clientMessageID := strings.TrimSpace(req.ClientMessageID)
	if clientMessageID != "" && !isValidPublicCustomerServiceClientMessageID(clientMessageID) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "[CRITICAL] invalid client_message_id"})
		return
	}
	message := strings.TrimSpace(req.Message)
	senderName := strings.TrimSpace(req.SenderName)
	if message == "" || senderName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "[CRITICAL] missing required parameters"})
		return
	}

	owner := h.publicCustomerOwner(c)
	messageType := normalizeTicketMessageType(req.MessageType)
	metadata, err := marshalTicketMessageMetadata(req.Metadata)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "[CRITICAL] invalid message metadata"})
		return
	}
	attachmentInputs := mergeTicketAttachmentInputs(req.AttachmentURL, req.Attachments)
	mediaBindings, err := h.conversationAttachmentAccess.PrepareCustomerServiceMediaAttachmentBindingRequests(attachmentInputs, req.MediaAttachments, conversationID, 0, publicCustomerServiceMessageAttachmentLimit(c))
	if err != nil {
		respondPublicCustomerServiceAttachmentError(c, err)
		return
	}
	var attachmentValues []string
	if len(mediaBindings) == 0 {
		attachmentValues, err = h.sanitizeTicketMessageAttachments(attachmentInputs, publicCustomerServiceMessageAttachmentLimit(c))
	}
	if err != nil {
		respondPublicCustomerServiceAttachmentError(c, err)
		return
	}
	attachments := marshalTicketMessageAttachments(attachmentValues...)

	emailCaptured := strings.TrimSpace(req.SenderEmail) != ""

	t, msg, wasReplay, err := h.ticketService.AddPublicCustomerServiceMessageWithIdempotencyKey(
		conversationID,
		owner,
		clientMessageID,
		message,
		parseCustomerServiceAgentID(req.AgentID),
		messageType,
		metadata,
		attachments,
		mediaBindings...,
	)
	if err != nil {
		if errors.Is(err, service.ErrCustomerServiceMessageIdempotencyConflict) {
			c.JSON(http.StatusConflict, gin.H{"success": false, "message": "[CRITICAL] client_message_id was reused with different message content"})
			return
		}
		if errors.Is(err, repository.ErrCustomerServiceAttachmentBindingUnavailable) {
			respondPublicCustomerServiceAttachmentError(c, err)
			return
		}
		writePublicCustomerServiceError(c, err)
		return
	}
	if msg == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "[CRITICAL] AddPublicCustomerServiceMessage returned nil message"})
		return
	}

	conversationID = publicConversationID(t)
	response := publicCustomerServiceMessageResponse(*msg, conversationID, senderName, h.mediaService, h.conversationAttachmentAccess)
	if wasReplay {
		c.JSON(http.StatusOK, gin.H{
			"success":         true,
			"message_id":      msg.ID,
			"conversation_id": conversationID,
			"data":            response,
		})
		return
	}
	h.touchCustomerServiceVisitorProfile(c, owner, req.SenderEmail, "public_chat", req.Locale)
	h.publishPublicCustomerServiceMessageCreated(
		t,
		msg.ID,
		msg.CreatedAt,
		publicCustomerServiceRealtimeActor(owner),
	)
	if emailCaptured {
		h.publishPublicCustomerServiceEventToAudience(
			service.CustomerServiceEventContextUpdated,
			t,
			publicCustomerServiceRealtimeActor(owner),
			service.CustomerServiceRealtimeAudienceBackoffice,
			gin.H{"source": "public_chat_email"},
		)
	}

	// The backend owns keyword matching after the customer message is
	// persisted. The legacy public endpoint remains idempotent for older
	// clients during rollout.
	_, ruleID, autoReplyMessage, autoReplyErr := h.ticketService.MatchKeywordMessage(
		conversationID,
		message,
		owner,
		parseCustomerServiceAgentID(req.AgentID),
		publicCustomerServiceLocale(c, req.Locale),
	)
	if autoReplyErr != nil {
		log.Printf("customer-service auto reply failed: conversation=%s error=%v", conversationID, autoReplyErr)
	} else if autoReplyMessage != nil {
		autoReplyPayload := publicCustomerServiceMessageResponse(*autoReplyMessage, conversationID, "", h.mediaService, h.conversationAttachmentAccess)
		h.publishPublicCustomerServiceMessageCreated(
			t,
			autoReplyMessage.ID,
			autoReplyMessage.CreatedAt,
			service.CustomerServiceRealtimeActor{Kind: "system"},
		)
		response["auto_reply"] = gin.H{
			"rule_id": ruleID,
			"message": autoReplyPayload,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":         true,
		"message_id":      msg.ID,
		"conversation_id": conversationID,
		"data":            response,
	})
}

func isValidPublicCustomerServiceClientMessageID(value string) bool {
	if len(value) == 0 || len(value) > 64 {
		return false
	}
	for _, character := range value {
		if (character >= 'a' && character <= 'z') ||
			(character >= 'A' && character <= 'Z') ||
			(character >= '0' && character <= '9') ||
			character == '-' || character == '_' {
			continue
		}
		return false
	}
	return true
}

func (h *Handler) UploadPublicCustomerServiceAttachment(c *gin.Context) {
	if h.mediaService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "customer-service attachment storage is unavailable"})
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, publicCustomerServiceAttachmentMaxRequestBytes)
	if err := c.Request.ParseMultipartForm(2 << 20); err != nil {
		status := http.StatusBadRequest
		code := "invalid_upload"
		if strings.Contains(strings.ToLower(err.Error()), "too large") {
			status = http.StatusRequestEntityTooLarge
			code = upload.CodeFileTooLarge
		}
		c.JSON(status, gin.H{"success": false, "message": err.Error(), "code": code})
		return
	}
	if c.Request.MultipartForm != nil {
		defer func() { _ = c.Request.MultipartForm.RemoveAll() }()
	}

	conversationID := strings.TrimSpace(c.PostForm("conversation_id"))
	if conversationID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "[CRITICAL] conversation_id is required"})
		return
	}

	owner := h.existingPublicCustomerOwner(c)

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "file is required"})
		return
	}

	source := strings.ToLower(strings.TrimSpace(c.PostForm("source")))
	if source != "camera" {
		source = "library"
	}

	asset, err := h.conversationAttachmentUploads.UploadVerifiedCustomerServiceConversationAttachment(c.Request.Context(), conversationID, owner, file)
	if err != nil {
		if errors.Is(err, service.ErrCustomerServiceConversationAccessDenied) || errors.Is(err, service.ErrCustomerServiceOwnerRequired) {
			writePublicCustomerServiceError(c, err)
			return
		}
		if errors.Is(err, service.ErrMediaVisitorSessionStorageQuotaExceeded) || errors.Is(err, service.ErrMediaAccountStorageQuotaExceeded) {
			code := "account_storage_quota_exceeded"
			if errors.Is(err, service.ErrMediaVisitorSessionStorageQuotaExceeded) {
				code = "visitor_session_storage_quota_exceeded"
			}
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"success": false, "message": err.Error(), "code": code})
			return
		}
		if errors.Is(err, service.ErrMediaUploadIdentityRequired) {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": err.Error(), "code": "upload_identity_required"})
			return
		}
		var validationError *upload.ValidationError
		if errors.As(err, &validationError) {
			c.JSON(upload.HTTPStatus(err), gin.H{"success": false, "message": err.Error(), "code": upload.ErrorCode(err)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "failed to upload customer-service attachment"})
		return
	}

	accessURL := h.mediaService.CanonicalPublicMediaURL(asset.URL)
	if asset.PendingCustomerServiceUploadSessionID != "" {
		accessURL = h.conversationAttachmentAccess.PublicCustomerServicePendingUploadPreviewURL(conversationID, asset.PendingCustomerServiceUploadSessionID)
	}
	restrictedmediaresponse.SetConversationAttachmentPrivateResponseHeaders(c)
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"asset": gin.H{
			"id":                asset.ID,
			"url":               accessURL,
			"upload_session_id": asset.PendingCustomerServiceUploadSessionID,
			"original_filename": asset.OriginalFilename,
			"mime_type":         asset.MimeType,
			"size":              asset.Size,
			"source":            source,
		},
	})
}

func (h *Handler) GetWelcomeMessage(c *gin.Context) {
	conversationID := strings.TrimSpace(c.Query("conversation_id"))
	agentID := parseCustomerServiceAgentID(c.Query("agent_id"))
	owner := h.publicCustomerOwner(c)

	if conversationID == "" {
		t, err := h.ticketService.GetOrCreatePublicCustomerServiceConversation(owner, agentID)
		if err != nil {
			writePublicCustomerServiceError(c, err)
			return
		}
		conversationID = publicConversationID(t)
	}

	reply, alreadySent, msg, err := h.ticketService.GetWelcomeMessage(conversationID, owner, agentID, publicCustomerServiceLocale(c))
	if err != nil {
		writePublicCustomerServiceError(c, err)
		return
	}
	if msg != nil {
		if conversation, err := h.ticketService.GetPublicCustomerServiceConversation(conversationID, owner); err == nil {
			h.publishPublicCustomerServiceMessageCreated(
				conversation,
				msg.ID,
				msg.CreatedAt,
				service.CustomerServiceRealtimeActor{Kind: "system"},
			)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":         true,
		"conversation_id": conversationID,
		"data": gin.H{
			"message":      reply,
			"already_sent": alreadySent,
		},
	})
}

func (h *Handler) MatchKeywordMessage(c *gin.Context) {
	var req struct {
		Message        string `json:"message" binding:"required"`
		ConversationID string `json:"conversation_id" binding:"required"`
		AgentID        string `json:"agent_id"`
		Locale         string `json:"locale"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "[CRITICAL] " + err.Error()})
		return
	}
	req.ConversationID = strings.TrimSpace(req.ConversationID)
	if req.ConversationID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "[CRITICAL] conversation_id is required"})
		return
	}

	owner := h.existingPublicCustomerOwner(c)
	reply, ruleID, msg, err := h.ticketService.MatchKeywordMessage(
		req.ConversationID,
		req.Message,
		owner,
		parseCustomerServiceAgentID(req.AgentID),
		publicCustomerServiceLocale(c, req.Locale),
	)
	if err != nil {
		writePublicCustomerServiceError(c, err)
		return
	}
	if msg != nil {
		if conversation, err := h.ticketService.GetPublicCustomerServiceConversation(req.ConversationID, owner); err == nil {
			h.publishPublicCustomerServiceMessageCreated(
				conversation,
				msg.ID,
				msg.CreatedAt,
				service.CustomerServiceRealtimeActor{Kind: "system"},
			)
		}
	}

	if reply == "" {
		c.JSON(http.StatusOK, gin.H{
			"success":         true,
			"conversation_id": req.ConversationID,
			"data": gin.H{
				"reply": "",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":         true,
		"conversation_id": req.ConversationID,
		"data": gin.H{
			"reply":   reply,
			"rule_id": ruleID,
		},
	})
}

func publicCustomerServiceLocale(c *gin.Context, explicit ...string) string {
	if len(explicit) > 0 && strings.TrimSpace(explicit[0]) != "" {
		return locales.ResolveSupported(explicit[0])
	}

	if value := strings.TrimSpace(c.Query("locale")); value != "" {
		return locales.ResolveSupported(value)
	}
	if value, err := c.Cookie("locale"); err == nil && strings.TrimSpace(value) != "" {
		if resolved := locales.ResolveSupported(value); resolved != "" {
			return resolved
		}
	}

	header := strings.TrimSpace(c.GetHeader("Accept-Language"))
	if header == "" {
		return ""
	}

	for _, part := range strings.Split(header, ",") {
		value := strings.TrimSpace(strings.SplitN(part, ";", 2)[0])
		if resolved := locales.ResolveSupported(value); resolved != "" {
			return resolved
		}
	}
	return ""
}

func (h *Handler) GetPublicCustomerServiceMessages(c *gin.Context) {
	restrictedmediaresponse.SetConversationAttachmentPrivateResponseHeaders(c)
	conversationID := strings.TrimSpace(c.Param("conversation_id"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if offset < 0 {
		offset = 0
	}
	if conversationID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "[CRITICAL] missing conversation id"})
		return
	}

	owner := h.existingPublicCustomerOwner(c)
	before, after, cursorMode, err := parsePublicCustomerServiceMessageCursors(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "[CRITICAL] invalid customer-service message cursor"})
		return
	}
	if cursorMode && c.Query("offset") != "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "[CRITICAL] cursor pagination cannot be combined with offset"})
		return
	}

	var messages []ticketdomain.TicketMessage
	var total int64
	var hasOlder, hasNewer bool
	var hasMore bool
	if cursorMode {
		page, pageErr := h.ticketService.GetPublicCustomerServiceMessagesByCursor(conversationID, owner, limit, before, after)
		if pageErr != nil {
			writePublicCustomerServiceError(c, pageErr)
			return
		}
		messages = page.Messages
		total = page.Total
		hasMore = page.HasMore
		hasOlder = page.HasOlder
		hasNewer = page.HasNewer
	} else {
		messages, total, err = h.ticketService.GetPublicCustomerServiceMessagesPage(conversationID, owner, limit, offset)
		if err != nil {
			writePublicCustomerServiceError(c, err)
			return
		}
		hasOlder = offset > 0
		hasNewer = int64(offset)+int64(len(messages)) < total
		hasMore = hasNewer
	}
	if messages == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "[CRITICAL] GetPublicCustomerServiceMessages returned nil"})
		return
	}
	readSummary, err := h.ticketService.GetPublicCustomerServiceUnreadSummaryForConversation(conversationID, owner)
	if err != nil {
		writePublicCustomerServiceError(c, err)
		return
	}
	if h.refreshExistingCustomerServiceVisitorProfile(c, owner) {
		if conversation, lookupErr := h.ticketService.GetPublicCustomerServiceConversation(conversationID, owner); lookupErr == nil {
			h.publishPublicCustomerServiceEventToAudience(
				service.CustomerServiceEventContextUpdated,
				conversation,
				publicCustomerServiceRealtimeActor(owner),
				service.CustomerServiceRealtimeAudienceBackoffice,
				gin.H{"source": "visitor_timezone"},
			)
		}
	}

	items := make([]gin.H, 0, len(messages))
	for _, item := range messages {
		items = append(items, publicCustomerServiceMessageResponseWithReadCursor(
			item,
			conversationID,
			"",
			readSummary.LastReadMessageID,
			h.mediaService,
			h.conversationAttachmentAccess,
		))
	}
	oldestCursor, newestCursor := publicCustomerServiceMessageResponseCursors(messages)

	c.JSON(http.StatusOK, gin.H{
		"success":                       true,
		"data":                          items,
		"total":                         total,
		"has_more":                      hasMore,
		"has_older":                     hasOlder,
		"has_newer":                     hasNewer,
		"next_before":                   oldestCursor,
		"next_after":                    newestCursor,
		"customer_last_read_message_id": strconv.FormatUint(uint64(readSummary.LastReadMessageID), 10),
		"customer_unread_count":         readSummary.UnreadCount,
	})
}

func parsePublicCustomerServiceMessageCursors(c *gin.Context) (*service.CustomerServiceMessageCursor, *service.CustomerServiceMessageCursor, bool, error) {
	query := c.Request.URL.Query()
	hasBefore := query.Has("before_created_at") || query.Has("before_id")
	hasAfter := query.Has("after_created_at") || query.Has("after_id")
	latestRequested := query.Has("latest")
	if latestRequested && query.Get("latest") != "true" {
		return nil, nil, false, errors.New("latest must be true when supplied")
	}
	if !hasBefore && !hasAfter {
		return nil, nil, latestRequested, nil
	}
	if hasBefore == hasAfter || latestRequested {
		return nil, nil, true, errors.New("exactly one message cursor direction is required")
	}

	parseCursor := func(createdAtKey, idKey string) (*service.CustomerServiceMessageCursor, error) {
		createdAtValue := strings.TrimSpace(c.Query(createdAtKey))
		idValue := strings.TrimSpace(c.Query(idKey))
		if createdAtValue == "" || idValue == "" {
			return nil, errors.New("both cursor timestamp and id are required")
		}
		createdAt, err := time.Parse(time.RFC3339Nano, createdAtValue)
		if err != nil {
			return nil, err
		}
		id, err := strconv.ParseUint(idValue, 10, strconv.IntSize)
		if err != nil || id == 0 {
			return nil, errors.New("cursor id must be a positive integer")
		}
		return &service.CustomerServiceMessageCursor{CreatedAt: createdAt, ID: uint(id)}, nil
	}

	if hasBefore {
		before, err := parseCursor("before_created_at", "before_id")
		return before, nil, true, err
	}
	after, err := parseCursor("after_created_at", "after_id")
	return nil, after, true, err
}

func publicCustomerServiceMessageResponseCursors(messages []ticketdomain.TicketMessage) (gin.H, gin.H) {
	if len(messages) == 0 {
		return nil, nil
	}
	oldest := messages[0]
	newest := messages[len(messages)-1]
	return gin.H{"created_at": oldest.CreatedAt, "id": strconv.FormatUint(uint64(oldest.ID), 10)},
		gin.H{"created_at": newest.CreatedAt, "id": strconv.FormatUint(uint64(newest.ID), 10)}
}
