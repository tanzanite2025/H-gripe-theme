package repository

import (
	"strings"

	"commerce-platform/internal/domain/customerdownload"

	"gorm.io/gorm"
)

type CustomerDownloadDocumentListFilter struct {
	Locale   string
	Category string
	Search   string
	Page     int
	PageSize int
}

type CustomerDownloadDocumentRepository struct {
	db *gorm.DB
}

func NewCustomerDownloadDocumentRepository(db *gorm.DB) *CustomerDownloadDocumentRepository {
	return &CustomerDownloadDocumentRepository{db: db}
}

func (r *CustomerDownloadDocumentRepository) ListPublic(filter CustomerDownloadDocumentListFilter) ([]customerdownload.CustomerDownloadDocumentWithMedia, int64, error) {
	query := r.baseQuery().Where(
		"customer_download_documents.status = ? AND media_assets.media_type = ? AND media_assets.upload_purpose = ? AND media_assets.status = ? AND media_assets.visibility = ? AND media_assets.deleted_at IS NULL",
		"active", "document", "customer_download_document", "active", "public",
	)
	query = applyCustomerDownloadDocumentFilters(query, filter)
	return listCustomerDownloadDocuments(query, filter)
}

func (r *CustomerDownloadDocumentRepository) ListAdmin(filter CustomerDownloadDocumentListFilter) ([]customerdownload.CustomerDownloadDocumentWithMedia, int64, error) {
	query := r.baseQuery().Where("media_assets.media_type = ? AND media_assets.upload_purpose = ? AND media_assets.deleted_at IS NULL", "document", "customer_download_document")
	query = applyCustomerDownloadDocumentFilters(query, filter)
	return listCustomerDownloadDocuments(query, filter)
}

func (r *CustomerDownloadDocumentRepository) FindByID(id uint) (*customerdownload.CustomerDownloadDocumentWithMedia, error) {
	var record customerdownload.CustomerDownloadDocumentWithMedia
	err := r.baseQuery().Where("customer_download_documents.id = ?", id).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *CustomerDownloadDocumentRepository) FindByMediaAssetID(mediaAssetID uint) (*customerdownload.CustomerDownloadDocumentWithMedia, error) {
	var record customerdownload.CustomerDownloadDocumentWithMedia
	err := r.baseQuery().Where("customer_download_documents.media_asset_id = ?", mediaAssetID).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *CustomerDownloadDocumentRepository) Create(record *customerdownload.CustomerDownloadDocument) error {
	return r.db.Create(record).Error
}

func (r *CustomerDownloadDocumentRepository) Update(record *customerdownload.CustomerDownloadDocument) error {
	return r.db.Model(&customerdownload.CustomerDownloadDocument{}).
		Where("id = ?", record.ID).
		Updates(map[string]interface{}{
			"title": record.Title, "description": record.Description, "category": record.Category,
			"locale": record.Locale, "version": record.Version, "sort_order": record.SortOrder,
			"status": record.Status,
		}).Error
}

func (r *CustomerDownloadDocumentRepository) baseQuery() *gorm.DB {
	return r.db.Table("customer_download_documents").
		Select("customer_download_documents.*, media_assets.filename, media_assets.original_filename, media_assets.size AS file_size, media_assets.status AS media_status, media_assets.visibility, media_assets.media_type, media_assets.updated_at AS updated_file_at").
		Joins("JOIN media_assets ON media_assets.id = customer_download_documents.media_asset_id")
}

func applyCustomerDownloadDocumentFilters(query *gorm.DB, filter CustomerDownloadDocumentListFilter) *gorm.DB {
	if locale := strings.TrimSpace(filter.Locale); locale != "" {
		query = query.Where("customer_download_documents.locale = ?", locale)
	}
	if category := strings.TrimSpace(filter.Category); category != "" {
		query = query.Where("customer_download_documents.category = ?", category)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(customer_download_documents.title) LIKE ? OR LOWER(customer_download_documents.description) LIKE ? OR LOWER(media_assets.filename) LIKE ?", like, like, like)
	}
	return query
}

func listCustomerDownloadDocuments(query *gorm.DB, filter CustomerDownloadDocumentListFilter) ([]customerdownload.CustomerDownloadDocumentWithMedia, int64, error) {
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	var records []customerdownload.CustomerDownloadDocumentWithMedia
	err := query.Order("customer_download_documents.sort_order ASC, customer_download_documents.updated_at DESC, customer_download_documents.id DESC").
		Limit(pageSize).Offset((page - 1) * pageSize).Find(&records).Error
	return records, total, err
}
