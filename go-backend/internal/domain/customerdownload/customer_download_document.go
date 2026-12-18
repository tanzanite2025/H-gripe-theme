package customerdownload

import "time"

// CustomerDownloadDocument is the customer-facing metadata record for one
// public PDF. The file itself remains owned by the media asset domain.
type CustomerDownloadDocument struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	MediaAssetID uint      `gorm:"not null;uniqueIndex" json:"media_asset_id"`
	Title        string    `gorm:"not null" json:"title"`
	Description  string    `gorm:"type:text;not null;default:''" json:"description"`
	Category     string    `gorm:"not null;default:'general'" json:"category"`
	Locale       string    `gorm:"not null;default:'en'" json:"locale"`
	Version      string    `gorm:"not null;default:''" json:"version"`
	SortOrder    int       `gorm:"not null;default:0" json:"sort_order"`
	Status       string    `gorm:"not null;default:'active'" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (CustomerDownloadDocument) TableName() string {
	return "customer_download_documents"
}

// CustomerDownloadDocumentWithMedia contains the independent metadata and the
// minimum file facts needed by public and admin responses.
type CustomerDownloadDocumentWithMedia struct {
	CustomerDownloadDocument
	Filename         string    `json:"filename"`
	OriginalFilename string    `json:"original_filename"`
	FileSize         int64     `json:"size"`
	MediaStatus      string    `json:"media_status"`
	Visibility       string    `json:"visibility"`
	MediaType        string    `json:"media_type"`
	UpdatedFileAt    time.Time `json:"updated_file_at"`
}
