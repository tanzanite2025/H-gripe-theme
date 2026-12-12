package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"commerce-platform/internal/domain/outbox"
	"commerce-platform/internal/domain/partnership"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrGlobalPartnershipInquiryIdempotencyConflict = errors.New("global partnership inquiry idempotency key was reused with different details")

type GlobalPartnershipInquiryRepository struct {
	db *gorm.DB
}

func NewGlobalPartnershipInquiryRepository(db *gorm.DB) *GlobalPartnershipInquiryRepository {
	return &GlobalPartnershipInquiryRepository{db: db}
}

func (r *GlobalPartnershipInquiryRepository) CreateGlobalPartnershipInquiryWithEmailDeliveryEvent(
	ctx context.Context,
	inquiry *partnership.GlobalPartnershipInquiry,
) (bool, error) {
	if r == nil || r.db == nil || inquiry == nil {
		return false, errors.New("global partnership inquiry repository and record are required")
	}
	created := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		createResult := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "idempotency_key"}},
			DoNothing: true,
		}).Create(inquiry)
		if createResult.Error != nil {
			return createResult.Error
		}
		if createResult.RowsAffected == 0 {
			var existing partnership.GlobalPartnershipInquiry
			if err := tx.Where("idempotency_key = ?", inquiry.IdempotencyKey).First(&existing).Error; err != nil {
				return err
			}
			if existing.PayloadHash != inquiry.PayloadHash {
				return ErrGlobalPartnershipInquiryIdempotencyConflict
			}
			*inquiry = existing
			return nil
		}

		requestedAt := time.Now().UTC()
		payload := partnership.GlobalPartnershipInquiryEmailDeliveryPayload{
			InquiryID:   inquiry.ID,
			RequestedAt: requestedAt,
		}
		payloadJSON, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("encode global partnership inquiry delivery event: %w", err)
		}
		event := outbox.Event{
			EventKey:      globalPartnershipInquiryEmailEventKey(inquiry.ID),
			EventType:     partnership.EventTypeGlobalPartnershipInquiryEmailDeliveryRequested,
			AggregateType: partnership.AggregateTypeGlobalPartnershipInquiry,
			AggregateID:   strconv.FormatUint(uint64(inquiry.ID), 10),
			Payload:       payloadJSON,
			AvailableAt:   requestedAt,
		}
		if err := tx.Create(&event).Error; err != nil {
			return fmt.Errorf("save global partnership inquiry email delivery event: %w", err)
		}
		created = true
		return nil
	})
	return created, err
}

func (r *GlobalPartnershipInquiryRepository) FindGlobalPartnershipInquiryByID(ctx context.Context, id uint) (*partnership.GlobalPartnershipInquiry, error) {
	var inquiry partnership.GlobalPartnershipInquiry
	if err := r.db.WithContext(ctx).First(&inquiry, id).Error; err != nil {
		return nil, err
	}
	return &inquiry, nil
}

func (r *GlobalPartnershipInquiryRepository) FindGlobalPartnershipInquiryEmailDeliveryStatus(ctx context.Context, id uint) (partnership.GlobalPartnershipInquiryEmailDeliveryStatus, error) {
	var status partnership.GlobalPartnershipInquiryEmailDeliveryStatus
	err := r.db.WithContext(ctx).Table("outbox_events").
		Select("status AS status, attempts AS attempts, COALESCE(last_error, '') AS last_error").
		Where("event_type = ? AND aggregate_type = ? AND aggregate_id = ?", partnership.EventTypeGlobalPartnershipInquiryEmailDeliveryRequested, partnership.AggregateTypeGlobalPartnershipInquiry, strconv.FormatUint(uint64(id), 10)).
		Order("id DESC").Take(&status).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return partnership.GlobalPartnershipInquiryEmailDeliveryStatus{Status: outbox.EventStatusPending}, nil
	}
	return status, err
}

func (r *GlobalPartnershipInquiryRepository) ListGlobalPartnershipInquirySummariesAndEmailDeliveryStatuses(ctx context.Context, page, pageSize int) ([]partnership.GlobalPartnershipInquiryListItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 30
	}
	query := r.db.WithContext(ctx).Table("global_partnership_inquiries AS inquiry").
		Select(`
			inquiry.id,
			inquiry.partnership_type,
			inquiry.business_type,
			inquiry.organization,
			inquiry.contact_name,
			inquiry.contact_email,
			inquiry.created_at,
			COALESCE(delivery.status, 'pending') AS email_delivery_status,
			COALESCE(delivery.attempts, 0) AS email_delivery_attempts,
			COALESCE(delivery.last_error, '') AS email_delivery_error
		`).
		Joins(`
			LEFT JOIN outbox_events AS delivery
			ON delivery.event_type = ?
			AND delivery.aggregate_type = ?
			AND delivery.aggregate_id = CAST(inquiry.id AS TEXT)
		`, partnership.EventTypeGlobalPartnershipInquiryEmailDeliveryRequested, partnership.AggregateTypeGlobalPartnershipInquiry)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var records []struct {
		partnership.GlobalPartnershipInquirySummary
		EmailDeliveryStatus   string `gorm:"column:email_delivery_status"`
		EmailDeliveryAttempts int    `gorm:"column:email_delivery_attempts"`
		EmailDeliveryError    string `gorm:"column:email_delivery_error"`
	}
	if err := query.Order("inquiry.created_at DESC, inquiry.id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Scan(&records).Error; err != nil {
		return nil, 0, err
	}
	items := make([]partnership.GlobalPartnershipInquiryListItem, 0, len(records))
	for _, record := range records {
		items = append(items, partnership.GlobalPartnershipInquiryListItem{
			Inquiry: record.GlobalPartnershipInquirySummary,
			Email: partnership.GlobalPartnershipInquiryEmailDeliveryStatus{
				Status:    record.EmailDeliveryStatus,
				Attempts:  record.EmailDeliveryAttempts,
				LastError: strings.TrimSpace(record.EmailDeliveryError),
			},
		})
	}
	return items, total, nil
}

func globalPartnershipInquiryEmailEventKey(inquiryID uint) string {
	return "global-partnership-inquiry-email:" + strconv.FormatUint(uint64(inquiryID), 10)
}
