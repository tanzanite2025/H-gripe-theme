package service

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"commerce-platform/internal/domain/outbox"
	"commerce-platform/internal/domain/partnership"
	"commerce-platform/internal/pkg/email"
	"commerce-platform/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type recordingGlobalPartnershipInquiryEmailSender struct {
	recipients []string
	subject    string
	body       string
	calls      int
	err        error
}

func (sender *recordingGlobalPartnershipInquiryEmailSender) SendEmail(recipients []string, subject, body string) error {
	sender.calls++
	sender.recipients = append([]string(nil), recipients...)
	sender.subject = subject
	sender.body = body
	return sender.err
}

func (*recordingGlobalPartnershipInquiryEmailSender) SendHTMLEmail([]string, string, string, interface{}) error {
	return nil
}

func (*recordingGlobalPartnershipInquiryEmailSender) SendPasswordReset(string, interface{}) error {
	return nil
}

func (*recordingGlobalPartnershipInquiryEmailSender) SendWelcomeEmail(string, interface{}) error {
	return nil
}

var _ email.EmailService = (*recordingGlobalPartnershipInquiryEmailSender)(nil)

func TestGlobalPartnershipInquiryEmailOutboxRetriesAgainstPersistedInquiryRecord(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:global_partnership_inquiry_email_retry?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&partnership.GlobalPartnershipInquiry{}, &outbox.Event{}))
	t.Cleanup(func() {
		connection, connectionErr := db.DB()
		if connectionErr == nil {
			_ = connection.Close()
		}
	})

	inquiryRepository := repository.NewGlobalPartnershipInquiryRepository(db)
	inquiryService := NewGlobalPartnershipInquiryService(inquiryRepository)
	inquiry, created, err := inquiryService.SubmitGlobalPartnershipInquiry(t.Context(), GlobalPartnershipInquiryInput{
		IdempotencyKey:  "partnership-request-delivery-retry",
		PartnershipType: "dealer-builder",
		BusinessType:    "bike_shop",
		Organization:    "Northstar Cycling",
		ContactName:     "Jamie Lee",
		ContactEmail:    "jamie@example.test",
		WhatsApp:        "+1 555 000 2468",
		WeChat:          "jamie_wheels",
		Message:         "Please share wholesale details for our shop.",
		Locale:          "en",
	})
	require.NoError(t, err)
	require.True(t, created)

	emailSender := &recordingGlobalPartnershipInquiryEmailSender{err: errors.New("smtp unavailable")}
	emailHandler := NewGlobalPartnershipInquiryEmailOutboxHandler(inquiryRepository, emailSender, []string{"partnerships@example.test"})
	worker := NewOutboxService(repository.NewOutboxRepository(db))
	worker.RegisterHandler(partnership.EventTypeGlobalPartnershipInquiryEmailDeliveryRequested, emailHandler.Handle)
	firstDispatch, err := worker.ProcessPending(t.Context(), time.Now().UTC().Add(time.Second), 10)
	require.NoError(t, err)
	assert.Equal(t, 1, firstDispatch.Failed)
	assert.Contains(t, emailSender.body, "Northstar Cycling")
	assert.Contains(t, emailSender.body, "jamie@example.test")
	assert.Contains(t, emailSender.body, "Please share wholesale details for our shop.")

	event, err := repository.NewOutboxRepository(db).FindEventByKey("global-partnership-inquiry-email:" + fmt.Sprint(inquiry.ID))
	require.NoError(t, err)
	assert.Equal(t, outbox.EventStatusFailed, event.Status)
	assert.Equal(t, 1, event.Attempts)
	failedList, failedTotal, err := inquiryService.ListGlobalPartnershipInquirySummariesAndEmailDeliveryStatuses(t.Context(), 1, 30)
	require.NoError(t, err)
	require.EqualValues(t, 1, failedTotal)
	require.Len(t, failedList, 1)
	assert.Equal(t, outbox.EventStatusFailed, failedList[0].Email.Status)
	assert.Equal(t, 1, failedList[0].Email.Attempts)

	emailSender.err = nil
	secondDispatch, err := worker.ProcessPending(t.Context(), event.AvailableAt.Add(time.Second), 10)
	require.NoError(t, err)
	assert.Equal(t, 1, secondDispatch.Processed)
	assert.Equal(t, 2, emailSender.calls)
	assert.Equal(t, []string{"partnerships@example.test"}, emailSender.recipients)

	deliveryStatus, err := inquiryService.GetGlobalPartnershipInquiryEmailDeliveryStatus(t.Context(), inquiry.ID)
	require.NoError(t, err)
	assert.Equal(t, outbox.EventStatusProcessed, deliveryStatus.Status)
	assert.Equal(t, 2, deliveryStatus.Attempts)
	processedList, processedTotal, err := inquiryService.ListGlobalPartnershipInquirySummariesAndEmailDeliveryStatuses(t.Context(), 1, 30)
	require.NoError(t, err)
	require.EqualValues(t, 1, processedTotal)
	require.Len(t, processedList, 1)
	assert.Equal(t, outbox.EventStatusProcessed, processedList[0].Email.Status)
	assert.Equal(t, 2, processedList[0].Email.Attempts)
}
