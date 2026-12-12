package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	"commerce-platform/internal/domain/partnership"
	"commerce-platform/internal/repository"
)

var ErrGlobalPartnershipInquiryIdempotencyConflict = repository.ErrGlobalPartnershipInquiryIdempotencyConflict

type GlobalPartnershipInquiryInput struct {
	IdempotencyKey  string
	PartnershipType string
	BusinessType    string
	Organization    string
	ContactName     string
	ContactEmail    string
	WhatsApp        string
	WeChat          string
	Message         string
	Locale          string
}

type GlobalPartnershipInquiryService struct {
	repository *repository.GlobalPartnershipInquiryRepository
}

func NewGlobalPartnershipInquiryService(repo *repository.GlobalPartnershipInquiryRepository) *GlobalPartnershipInquiryService {
	return &GlobalPartnershipInquiryService{repository: repo}
}

func (s *GlobalPartnershipInquiryService) SubmitGlobalPartnershipInquiry(ctx context.Context, input GlobalPartnershipInquiryInput) (*partnership.GlobalPartnershipInquiry, bool, error) {
	if s == nil || s.repository == nil {
		return nil, false, errors.New("global partnership inquiry service is unavailable")
	}
	input.IdempotencyKey = strings.TrimSpace(input.IdempotencyKey)
	input.PartnershipType = strings.TrimSpace(input.PartnershipType)
	input.BusinessType = strings.TrimSpace(input.BusinessType)
	input.Organization = strings.TrimSpace(input.Organization)
	input.ContactName = strings.TrimSpace(input.ContactName)
	input.ContactEmail = strings.TrimSpace(input.ContactEmail)
	input.WhatsApp = strings.TrimSpace(input.WhatsApp)
	input.WeChat = strings.TrimSpace(input.WeChat)
	input.Message = strings.TrimSpace(input.Message)
	input.Locale = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(input.Locale), "_", "-"))
	if input.Locale == "" {
		input.Locale = "en"
	}

	requestPayload, err := json.Marshal(struct {
		PartnershipType string `json:"partnership_type"`
		BusinessType    string `json:"business_type"`
		Organization    string `json:"organization"`
		ContactName     string `json:"name"`
		ContactEmail    string `json:"email"`
		WhatsApp        string `json:"whatsapp"`
		WeChat          string `json:"wechat"`
		Message         string `json:"message"`
		Locale          string `json:"locale"`
	}{
		PartnershipType: input.PartnershipType,
		BusinessType:    input.BusinessType,
		Organization:    input.Organization,
		ContactName:     input.ContactName,
		ContactEmail:    input.ContactEmail,
		WhatsApp:        input.WhatsApp,
		WeChat:          input.WeChat,
		Message:         input.Message,
		Locale:          input.Locale,
	})
	if err != nil {
		return nil, false, err
	}
	payloadHash := sha256.Sum256(requestPayload)
	inquiry := &partnership.GlobalPartnershipInquiry{
		IdempotencyKey:  input.IdempotencyKey,
		PayloadHash:     hex.EncodeToString(payloadHash[:]),
		PartnershipType: input.PartnershipType,
		BusinessType:    input.BusinessType,
		Organization:    input.Organization,
		ContactName:     input.ContactName,
		ContactEmail:    input.ContactEmail,
		WhatsApp:        input.WhatsApp,
		WeChat:          input.WeChat,
		Message:         input.Message,
		Locale:          input.Locale,
	}
	created, err := s.repository.CreateGlobalPartnershipInquiryWithEmailDeliveryEvent(ctx, inquiry)
	if err != nil {
		return nil, false, err
	}
	return inquiry, created, nil
}

func (s *GlobalPartnershipInquiryService) GetGlobalPartnershipInquiry(ctx context.Context, id uint) (*partnership.GlobalPartnershipInquiry, error) {
	if s == nil || s.repository == nil {
		return nil, errors.New("global partnership inquiry service is unavailable")
	}
	return s.repository.FindGlobalPartnershipInquiryByID(ctx, id)
}

func (s *GlobalPartnershipInquiryService) GetGlobalPartnershipInquiryEmailDeliveryStatus(ctx context.Context, id uint) (partnership.GlobalPartnershipInquiryEmailDeliveryStatus, error) {
	if s == nil || s.repository == nil {
		return partnership.GlobalPartnershipInquiryEmailDeliveryStatus{}, errors.New("global partnership inquiry service is unavailable")
	}
	return s.repository.FindGlobalPartnershipInquiryEmailDeliveryStatus(ctx, id)
}

func (s *GlobalPartnershipInquiryService) ListGlobalPartnershipInquirySummariesAndEmailDeliveryStatuses(ctx context.Context, page, pageSize int) ([]partnership.GlobalPartnershipInquiryListItem, int64, error) {
	if s == nil || s.repository == nil {
		return nil, 0, errors.New("global partnership inquiry service is unavailable")
	}
	return s.repository.ListGlobalPartnershipInquirySummariesAndEmailDeliveryStatuses(ctx, page, pageSize)
}
