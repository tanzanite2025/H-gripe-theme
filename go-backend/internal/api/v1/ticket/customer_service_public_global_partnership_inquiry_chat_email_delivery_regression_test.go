package ticket

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"commerce-platform/internal/domain/outbox"
	"commerce-platform/internal/domain/ticket"
	"commerce-platform/internal/domain/user"
	"commerce-platform/internal/pkg/email"
	"commerce-platform/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordingPublicGlobalPartnershipInquiryEmailService struct {
	recipients []string
	subject    string
	body       string
	err        error
}

func (sender *recordingPublicGlobalPartnershipInquiryEmailService) SendEmail(recipients []string, subject, body string) error {
	sender.recipients = append([]string(nil), recipients...)
	sender.subject = subject
	sender.body = body
	return sender.err
}

func (*recordingPublicGlobalPartnershipInquiryEmailService) SendHTMLEmail([]string, string, string, interface{}) error {
	return nil
}

func (*recordingPublicGlobalPartnershipInquiryEmailService) SendPasswordReset(string, interface{}) error {
	return nil
}

func (*recordingPublicGlobalPartnershipInquiryEmailService) SendWelcomeEmail(string, interface{}) error {
	return nil
}

var _ email.EmailService = (*recordingPublicGlobalPartnershipInquiryEmailService)(nil)

func TestPublicGlobalPartnershipInquiryRequiresReplyEmailBeforeCreatingChatMessageOrSendingEmail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, handler := newPublicCustomerServiceHandlerTestEnv(t)
	emailSender := &recordingPublicGlobalPartnershipInquiryEmailService{}
	handler.partnershipInquiryEmail = emailSender
	router := gin.New()
	router.POST("/partnership-inquiries", handler.SendPublicGlobalPartnershipInquiryToCustomerServiceChatAndAgentEmail)
	requestBody, err := json.Marshal(publicGlobalPartnershipInquiryRequest{
		ClientMessageID: "partner-submit-without-email",
		PartnershipType: "oem-odm",
		BusinessType:    "brand",
		Name:            "Alex Chen",
		Message:         "We are planning a private-label carbon rim project.",
		Locale:          "en",
	})
	require.NoError(t, err)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/partnership-inquiries", bytes.NewReader(requestBody))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusBadRequest, recorder.Code, recorder.Body.String())
	assert.Empty(t, emailSender.subject)
	var messageCount int64
	require.NoError(t, db.Model(&ticket.TicketMessage{}).Count(&messageCount).Error)
	assert.Zero(t, messageCount)
}

func TestPublicGlobalPartnershipInquiryIsSavedToChatAndNotifiesDeduplicatedActiveSupportEmails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, handler := newPublicCustomerServiceHandlerTestEnv(t)
	require.NoError(t, db.AutoMigrate(&outbox.Event{}))
	handler.ticketService.ConfigureCustomerServiceRealtimeOutbox(repository.NewOutboxRepository(db))
	supportUser := seedPublicCustomerServiceSupportUser(t, db)
	firstAgentUserID := supportUser.ID
	firstAgentProfile := user.AgentProfile{
		AgentID: "partnership-sales-primary",
		UserID:  &firstAgentUserID,
		Name:    "Partnership Sales",
		Email:   "Partnerships@example.test",
		Status:  "active",
	}
	require.NoError(t, db.Create(&firstAgentProfile).Error)

	secondSupportUser := user.User{
		Email:    "sales-backup@example.test",
		Username: "sales-backup",
		Password: "test-password",
		Role:     "support",
		Status:   "active",
	}
	require.NoError(t, db.Create(&secondSupportUser).Error)
	secondAgentUserID := secondSupportUser.ID
	secondAgentProfile := user.AgentProfile{
		AgentID: "partnership-sales-backup",
		UserID:  &secondAgentUserID,
		Name:    "Partnership Sales Backup",
		Email:   "partnerships@example.test",
		Status:  "active",
	}
	require.NoError(t, db.Create(&secondAgentProfile).Error)

	emailSender := &recordingPublicGlobalPartnershipInquiryEmailService{}
	handler.partnershipInquiryEmail = emailSender
	router := gin.New()
	router.POST("/partnership-inquiries", handler.SendPublicGlobalPartnershipInquiryToCustomerServiceChatAndAgentEmail)
	requestBody, err := json.Marshal(publicGlobalPartnershipInquiryRequest{
		ClientMessageID: "partner-submit-regression-1",
		PartnershipType: "oem-odm",
		BusinessType:    "brand",
		Organization:    "Northstar Cycling",
		Name:            "Alex Chen",
		Email:           "alex@example.test",
		WhatsApp:        "+1 555 012 3456",
		WeChat:          "alexchen_wheels",
		Message:         "We are planning a private-label carbon rim project.",
		Locale:          "en",
	})
	require.NoError(t, err)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/partnership-inquiries", bytes.NewReader(requestBody))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var response struct {
		Success        bool   `json:"success"`
		ConversationID string `json:"conversation_id"`
		EmailSent      bool   `json:"email_sent"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	assert.True(t, response.Success)
	assert.True(t, response.EmailSent)
	assert.NotEmpty(t, response.ConversationID)
	assert.Equal(t, []string{"Partnerships@example.test"}, emailSender.recipients)
	assert.Contains(t, emailSender.subject, "OEM / ODM")
	assert.Contains(t, emailSender.body, "Northstar Cycling")
	assert.Contains(t, emailSender.body, "alex@example.test")
	assert.Contains(t, emailSender.body, "+1 555 012 3456")
	assert.Contains(t, emailSender.body, "alexchen_wheels")
	assert.Contains(t, emailSender.body, response.ConversationID)

	var messages []ticket.TicketMessage
	require.NoError(t, db.Find(&messages).Error)
	require.Len(t, messages, 1)
	assert.Contains(t, messages[0].Content, "Northstar Cycling")
	assert.Contains(t, messages[0].Content, "alexchen_wheels")
	assert.Contains(t, messages[0].Content, "We are planning a private-label carbon rim project.")
}

func TestPublicGlobalPartnershipInquiryKeepsChatSubmissionWhenEmailDeliveryFails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, handler := newPublicCustomerServiceHandlerTestEnv(t)
	require.NoError(t, db.AutoMigrate(&outbox.Event{}))
	handler.ticketService.ConfigureCustomerServiceRealtimeOutbox(repository.NewOutboxRepository(db))
	supportUser := seedPublicCustomerServiceSupportUser(t, db)
	agentUserID := supportUser.ID
	require.NoError(t, db.Create(&user.AgentProfile{
		AgentID: "partnership-sales-mail-failure",
		UserID:  &agentUserID,
		Name:    "Partnership Sales",
		Email:   "partnerships@example.test",
		Status:  "active",
	}).Error)

	emailSender := &recordingPublicGlobalPartnershipInquiryEmailService{err: errors.New("smtp unavailable")}
	handler.partnershipInquiryEmail = emailSender
	router := gin.New()
	router.POST("/partnership-inquiries", handler.SendPublicGlobalPartnershipInquiryToCustomerServiceChatAndAgentEmail)
	requestBody, err := json.Marshal(publicGlobalPartnershipInquiryRequest{
		ClientMessageID: "partner-submit-regression-mail-failure",
		PartnershipType: "dealer-builder",
		BusinessType:    "bike_shop",
		Name:            "Jamie Lee",
		Email:           "jamie@example.test",
		Message:         "Please share wholesale details for our shop.",
		Locale:          "en",
	})
	require.NoError(t, err)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/partnership-inquiries", bytes.NewReader(requestBody))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var response struct {
		Success   bool `json:"success"`
		EmailSent bool `json:"email_sent"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	assert.True(t, response.Success)
	assert.False(t, response.EmailSent)
	assert.Contains(t, emailSender.subject, "wholesale")

	var messages []ticket.TicketMessage
	require.NoError(t, db.Find(&messages).Error)
	require.Len(t, messages, 1)
	assert.True(t, strings.Contains(messages[0].Content, "Please share wholesale details"))
}
