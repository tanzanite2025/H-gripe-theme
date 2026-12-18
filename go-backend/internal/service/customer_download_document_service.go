package service

import (
	"errors"
	"strings"

	"commerce-platform/internal/domain/customerdownload"
	"commerce-platform/internal/repository"

	"gorm.io/gorm"
)

const CustomerDownloadDocumentUploadPurpose = "customer_download_document"

var (
	ErrCustomerDownloadDocumentNotFound = errors.New("customer download document not found")
	ErrCustomerDownloadDocumentInvalid  = errors.New("invalid customer download document")
	ErrCustomerDownloadDocumentConflict = errors.New("customer download document already exists for this media asset")
)

type CustomerDownloadDocumentListInput struct {
	Locale   string
	Category string
	Search   string
	Page     int
	PageSize int
}

type CustomerDownloadDocumentCreateInput struct {
	MediaAssetID uint
	Title        string
	Description  string
	Category     string
	Locale       string
	Version      string
	SortOrder    int
	Status       string
}

type CustomerDownloadDocumentUpdateInput struct {
	Title       string
	Description string
	Category    string
	Locale      string
	Version     string
	SortOrder   int
	Status      string
}

type CustomerDownloadDocumentService struct {
	repo      *repository.CustomerDownloadDocumentRepository
	mediaRepo *repository.MediaRepository
}

func NewCustomerDownloadDocumentService(repo *repository.CustomerDownloadDocumentRepository, mediaRepo *repository.MediaRepository) *CustomerDownloadDocumentService {
	return &CustomerDownloadDocumentService{repo: repo, mediaRepo: mediaRepo}
}

func (s *CustomerDownloadDocumentService) ListPublic(input CustomerDownloadDocumentListInput) ([]customerdownload.CustomerDownloadDocumentWithMedia, int64, error) {
	return s.repo.ListPublic(customerDownloadDocumentFilter(input))
}

func (s *CustomerDownloadDocumentService) ListAdmin(input CustomerDownloadDocumentListInput) ([]customerdownload.CustomerDownloadDocumentWithMedia, int64, error) {
	return s.repo.ListAdmin(customerDownloadDocumentFilter(input))
}

func (s *CustomerDownloadDocumentService) Get(id uint) (*customerdownload.CustomerDownloadDocumentWithMedia, error) {
	record, err := s.repo.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCustomerDownloadDocumentNotFound
	}
	return record, err
}

func (s *CustomerDownloadDocumentService) Create(input CustomerDownloadDocumentCreateInput) (*customerdownload.CustomerDownloadDocument, error) {
	if err := validateCustomerDownloadDocumentInput(input.MediaAssetID, input.Title, input.Category, input.Locale); err != nil {
		return nil, err
	}
	if s.mediaRepo == nil {
		return nil, ErrCustomerDownloadDocumentInvalid
	}
	asset, err := s.mediaRepo.FindAssetByID(input.MediaAssetID)
	if err != nil || asset.MediaType != "document" || asset.UploadPurpose != CustomerDownloadDocumentUploadPurpose {
		return nil, ErrCustomerDownloadDocumentInvalid
	}
	if _, err := s.repo.FindByMediaAssetID(input.MediaAssetID); err == nil {
		return nil, ErrCustomerDownloadDocumentConflict
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	record := &customerdownload.CustomerDownloadDocument{
		MediaAssetID: input.MediaAssetID, Title: strings.TrimSpace(input.Title), Description: strings.TrimSpace(input.Description),
		Category: strings.TrimSpace(input.Category), Locale: strings.TrimSpace(input.Locale), Version: strings.TrimSpace(input.Version), SortOrder: input.SortOrder, Status: normalizeCustomerDownloadDocumentStatus(input.Status),
	}
	if err := s.repo.Create(record); err != nil {
		return nil, err
	}
	return record, nil
}

func (s *CustomerDownloadDocumentService) Update(id uint, input CustomerDownloadDocumentUpdateInput) (*customerdownload.CustomerDownloadDocument, error) {
	if err := validateCustomerDownloadDocumentInput(1, input.Title, input.Category, input.Locale); err != nil {
		return nil, err
	}
	record, err := s.repo.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCustomerDownloadDocumentNotFound
	}
	if err != nil {
		return nil, err
	}
	record.Title = strings.TrimSpace(input.Title)
	record.Description = strings.TrimSpace(input.Description)
	record.Category = strings.TrimSpace(input.Category)
	record.Locale = strings.TrimSpace(input.Locale)
	record.Version = strings.TrimSpace(input.Version)
	record.SortOrder = input.SortOrder
	record.Status = normalizeCustomerDownloadDocumentStatus(input.Status)
	if err := s.repo.Update(&record.CustomerDownloadDocument); err != nil {
		return nil, err
	}
	return &record.CustomerDownloadDocument, nil
}

func customerDownloadDocumentFilter(input CustomerDownloadDocumentListInput) repository.CustomerDownloadDocumentListFilter {
	return repository.CustomerDownloadDocumentListFilter{Locale: input.Locale, Category: input.Category, Search: input.Search, Page: input.Page, PageSize: input.PageSize}
}

func validateCustomerDownloadDocumentInput(mediaAssetID uint, title, category, locale string) error {
	if mediaAssetID == 0 && title == "" {
		return ErrCustomerDownloadDocumentInvalid
	}
	if strings.TrimSpace(title) == "" || strings.TrimSpace(category) == "" || strings.TrimSpace(locale) == "" {
		return ErrCustomerDownloadDocumentInvalid
	}
	return nil
}

func normalizeCustomerDownloadDocumentStatus(value string) string {
	if strings.TrimSpace(value) == "archived" {
		return "archived"
	}
	return "active"
}
