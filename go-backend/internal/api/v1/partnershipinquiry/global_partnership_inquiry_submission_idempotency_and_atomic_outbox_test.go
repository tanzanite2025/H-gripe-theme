package partnershipinquiry

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"commerce-platform/internal/domain/outbox"
	"commerce-platform/internal/domain/partnership"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func createGlobalPartnershipInquirySubmissionHTTPTestEnvironment(t *testing.T) (*gorm.DB, *gin.Engine) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open("file:global_partnership_inquiry_submission?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&partnership.GlobalPartnershipInquiry{}, &outbox.Event{}))
	inquiryService := service.NewGlobalPartnershipInquiryService(repository.NewGlobalPartnershipInquiryRepository(db))
	router := gin.New()
	router.POST("/partnership-inquiries", NewGlobalPartnershipInquiryHandler(inquiryService).SubmitGlobalPartnershipInquiry)
	t.Cleanup(func() {
		connection, connectionErr := db.DB()
		if connectionErr == nil {
			_ = connection.Close()
		}
	})
	return db, router
}

func validGlobalPartnershipInquirySubmissionBody(idempotencyKey string) map[string]string {
	return map[string]string{
		"idempotency_key":  idempotencyKey,
		"partnership_type": "oem-odm",
		"business_type":    "brand",
		"organization":     "Northstar Cycling",
		"name":             "Alex Chen",
		"email":            "alex@example.test",
		"whatsapp":         "+1 555 012 3456",
		"wechat":           "alexchen_wheels",
		"message":          "We are planning a private-label carbon rim project.",
		"locale":           "en",
	}
}

func submitGlobalPartnershipInquiryTestRequest(t *testing.T, router http.Handler, body map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	requestBody, err := json.Marshal(body)
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodPost, "/partnership-inquiries", bytes.NewReader(requestBody))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestGlobalPartnershipInquirySubmissionPersistsItsOwnRecordAndOneEmailEvent(t *testing.T) {
	db, router := createGlobalPartnershipInquirySubmissionHTTPTestEnvironment(t)
	requestBody := validGlobalPartnershipInquirySubmissionBody("partnership-request-001")
	firstResponse := submitGlobalPartnershipInquiryTestRequest(t, router, requestBody)
	require.Equal(t, http.StatusOK, firstResponse.Code, firstResponse.Body.String())
	var firstResult struct {
		Success     bool `json:"success"`
		InquiryID   uint `json:"inquiry_id"`
		EmailQueued bool `json:"email_queued"`
	}
	require.NoError(t, json.Unmarshal(firstResponse.Body.Bytes(), &firstResult))
	assert.True(t, firstResult.Success)
	assert.True(t, firstResult.EmailQueued)
	assert.NotZero(t, firstResult.InquiryID)

	replayResponse := submitGlobalPartnershipInquiryTestRequest(t, router, requestBody)
	require.Equal(t, http.StatusOK, replayResponse.Code, replayResponse.Body.String())
	var replayResult struct {
		InquiryID uint `json:"inquiry_id"`
	}
	require.NoError(t, json.Unmarshal(replayResponse.Body.Bytes(), &replayResult))
	assert.Equal(t, firstResult.InquiryID, replayResult.InquiryID)

	conflictingRequestBody := validGlobalPartnershipInquirySubmissionBody("partnership-request-001")
	conflictingRequestBody["message"] = "These are different details using the same idempotency key."
	conflictResponse := submitGlobalPartnershipInquiryTestRequest(t, router, conflictingRequestBody)
	assert.Equal(t, http.StatusConflict, conflictResponse.Code, conflictResponse.Body.String())

	var inquiryCount int64
	var deliveryEventCount int64
	require.NoError(t, db.Model(&partnership.GlobalPartnershipInquiry{}).Count(&inquiryCount).Error)
	require.NoError(t, db.Model(&outbox.Event{}).Where("event_type = ?", partnership.EventTypeGlobalPartnershipInquiryEmailDeliveryRequested).Count(&deliveryEventCount).Error)
	assert.EqualValues(t, 1, inquiryCount)
	assert.EqualValues(t, 1, deliveryEventCount)
}

func TestGlobalPartnershipInquiryRecordRollsBackWhenEmailEventCannotBePersisted(t *testing.T) {
	db, router := createGlobalPartnershipInquirySubmissionHTTPTestEnvironment(t)
	require.NoError(t, db.Exec(`
		CREATE TRIGGER reject_global_partnership_inquiry_email_event
		BEFORE INSERT ON outbox_events
		WHEN NEW.event_type = 'global_partnership_inquiry.email_delivery_requested'
		BEGIN
			SELECT RAISE(ABORT, 'simulated outbox persistence failure');
		END
	`).Error)

	response := submitGlobalPartnershipInquiryTestRequest(t, router, validGlobalPartnershipInquirySubmissionBody("partnership-request-002"))
	assert.Equal(t, http.StatusInternalServerError, response.Code, response.Body.String())
	var inquiryCount int64
	var deliveryEventCount int64
	require.NoError(t, db.Model(&partnership.GlobalPartnershipInquiry{}).Count(&inquiryCount).Error)
	require.NoError(t, db.Model(&outbox.Event{}).Where("event_type = ?", partnership.EventTypeGlobalPartnershipInquiryEmailDeliveryRequested).Count(&deliveryEventCount).Error)
	assert.Zero(t, inquiryCount)
	assert.Zero(t, deliveryEventCount)
}
