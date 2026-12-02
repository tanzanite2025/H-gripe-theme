package axleinterfacecatalog

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var standardCodePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,79}$`)

type Position string

const (
	PositionFront Position = "front"
	PositionRear  Position = "rear"
)

type AxleType string

const (
	AxleTypeQuickRelease AxleType = "quick_release"
	AxleTypeThruAxle     AxleType = "thru_axle"
	AxleTypeBoltOn       AxleType = "bolt_on"
	AxleTypeOther        AxleType = "other"
)

type LifecycleStatus string

const (
	LifecycleStatusDraft     LifecycleStatus = "draft"
	LifecycleStatusActive    LifecycleStatus = "active"
	LifecycleStatusRetired   LifecycleStatus = "retired"
	LifecycleStatusWithdrawn LifecycleStatus = "withdrawn"
)

type SourceType string

const (
	SourceTypeManufacturerDocument    SourceType = "manufacturer_document"
	SourceTypeFormalStandard          SourceType = "formal_standard"
	SourceTypeManufacturerProductPage SourceType = "manufacturer_product_page"
	SourceTypeOther                   SourceType = "other"
)

type SourceReviewStatus string

const (
	SourceReviewStatusSubmitted SourceReviewStatus = "submitted"
	SourceReviewStatusVerified  SourceReviewStatus = "verified"
	SourceReviewStatusRejected  SourceReviewStatus = "rejected"
	SourceReviewStatusWithdrawn SourceReviewStatus = "withdrawn"
)

var requiredVerifiedFields = []string{
	"position",
	"axle_type",
	"hub_over_locknut_dimension_mm",
	"dropout_interface_diameter_mm",
}

var supportedVerifiedFields = map[string]struct{}{
	"position":                      {},
	"axle_type":                     {},
	"hub_over_locknut_dimension_mm": {},
	"dropout_interface_diameter_mm": {},
	"interface_variant":             {},
}

type BicycleAxleInterfaceStandard struct {
	ID                         uint                         `gorm:"primaryKey" json:"id"`
	StandardCode               string                       `gorm:"size:80;not null;uniqueIndex" json:"standard_code"`
	DisplayName                string                       `gorm:"size:160;not null" json:"display_name"`
	Position                   Position                     `gorm:"size:16;not null;index" json:"position"`
	AxleType                   AxleType                     `gorm:"size:32;not null" json:"axle_type"`
	HubOverLocknutDimensionMM  int                          `gorm:"not null" json:"hub_over_locknut_dimension_mm"`
	DropoutInterfaceDiameterMM *float64                     `gorm:"type:numeric(8,3)" json:"dropout_interface_diameter_mm"`
	InterfaceVariant           string                       `gorm:"size:120;not null" json:"interface_variant"`
	LifecycleStatus            LifecycleStatus              `gorm:"size:16;not null;index" json:"lifecycle_status"`
	Notes                      string                       `gorm:"type:text;not null" json:"notes"`
	SortOrder                  int                          `gorm:"not null;index" json:"sort_order"`
	CreatedAt                  time.Time                    `json:"created_at"`
	UpdatedAt                  time.Time                    `json:"updated_at"`
	Sources                    []BicycleAxleInterfaceSource `gorm:"foreignKey:StandardID" json:"sources,omitempty"`
	StatusEvents               []StandardStatusEvent        `gorm:"foreignKey:StandardID" json:"status_events,omitempty"`
}

func (BicycleAxleInterfaceStandard) TableName() string {
	return "bicycle_axle_interface_standards"
}

type BicycleAxleInterfaceSource struct {
	ID                 uint               `gorm:"primaryKey" json:"id"`
	StandardID         uint               `gorm:"not null;index" json:"standard_id"`
	SourceType         SourceType         `gorm:"size:32;not null" json:"source_type"`
	PublisherName      string             `gorm:"size:180;not null" json:"publisher_name"`
	DocumentTitle      string             `gorm:"size:240;not null" json:"document_title"`
	SourceURL          string             `gorm:"type:text;not null" json:"source_url"`
	DocumentIdentifier string             `gorm:"size:160;not null" json:"document_identifier"`
	PageReference      string             `gorm:"size:80;not null" json:"page_reference"`
	PublishedAt        *time.Time         `gorm:"type:date" json:"published_at"`
	SourceVersion      string             `gorm:"size:120;not null" json:"source_version"`
	ReviewedFields     []string           `gorm:"serializer:json;type:jsonb;not null" json:"reviewed_fields"`
	ReviewStatus       SourceReviewStatus `gorm:"size:16;not null;index" json:"review_status"`
	VerifiedAt         *time.Time         `json:"verified_at"`
	VerifiedByUserID   *uint              `json:"verified_by_user_id"`
	ReviewNotes        string             `gorm:"type:text;not null" json:"review_notes"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
}

func (BicycleAxleInterfaceSource) TableName() string {
	return "bicycle_axle_interface_standard_sources"
}

type StandardStatusEvent struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	StandardID      uint            `gorm:"not null;index" json:"standard_id"`
	PreviousStatus  LifecycleStatus `gorm:"size:16;not null" json:"previous_status"`
	NewStatus       LifecycleStatus `gorm:"size:16;not null" json:"new_status"`
	ChangedByUserID *uint           `json:"changed_by_user_id"`
	Reason          string          `gorm:"type:text;not null" json:"reason"`
	CreatedAt       time.Time       `json:"created_at"`
}

func (StandardStatusEvent) TableName() string {
	return "bicycle_axle_interface_standard_status_events"
}

func (standard *BicycleAxleInterfaceStandard) Normalize() {
	if standard == nil {
		return
	}
	standard.StandardCode = strings.ToLower(strings.TrimSpace(standard.StandardCode))
	standard.DisplayName = strings.TrimSpace(standard.DisplayName)
	standard.InterfaceVariant = strings.TrimSpace(standard.InterfaceVariant)
	standard.Notes = strings.TrimSpace(standard.Notes)
}

func (standard *BicycleAxleInterfaceStandard) Validate() error {
	if standard == nil {
		return fmt.Errorf("axle interface standard is required")
	}
	standard.Normalize()
	if !standardCodePattern.MatchString(standard.StandardCode) {
		return fmt.Errorf("standard_code must be 2-80 lowercase letters, numbers, underscores or hyphens")
	}
	if standard.DisplayName == "" || len(standard.DisplayName) > 160 {
		return fmt.Errorf("display_name is required and must not exceed 160 bytes")
	}
	if standard.Position != PositionFront && standard.Position != PositionRear {
		return fmt.Errorf("position must be front or rear")
	}
	if !isSupportedAxleType(standard.AxleType) {
		return fmt.Errorf("unsupported axle_type %q", standard.AxleType)
	}
	if standard.HubOverLocknutDimensionMM < 1 || standard.HubOverLocknutDimensionMM > 250 {
		return fmt.Errorf("hub_over_locknut_dimension_mm must be between 1 and 250")
	}
	if standard.DropoutInterfaceDiameterMM != nil &&
		(math.IsNaN(*standard.DropoutInterfaceDiameterMM) ||
			math.IsInf(*standard.DropoutInterfaceDiameterMM, 0) ||
			*standard.DropoutInterfaceDiameterMM < 1 ||
			*standard.DropoutInterfaceDiameterMM > 60) {
		return fmt.Errorf("dropout_interface_diameter_mm must be between 1 and 60")
	}
	if len(standard.InterfaceVariant) > 120 {
		return fmt.Errorf("interface_variant must not exceed 120 bytes")
	}
	if standard.SortOrder < 0 {
		return fmt.Errorf("sort_order must be non-negative")
	}
	switch standard.LifecycleStatus {
	case LifecycleStatusDraft, LifecycleStatusActive, LifecycleStatusRetired, LifecycleStatusWithdrawn:
	default:
		return fmt.Errorf("unsupported lifecycle_status %q", standard.LifecycleStatus)
	}
	return nil
}

func (source *BicycleAxleInterfaceSource) Normalize() {
	if source == nil {
		return
	}
	source.PublisherName = strings.TrimSpace(source.PublisherName)
	source.DocumentTitle = strings.TrimSpace(source.DocumentTitle)
	source.SourceURL = strings.TrimSpace(source.SourceURL)
	source.DocumentIdentifier = strings.TrimSpace(source.DocumentIdentifier)
	source.PageReference = strings.TrimSpace(source.PageReference)
	source.SourceVersion = strings.TrimSpace(source.SourceVersion)
	source.ReviewNotes = strings.TrimSpace(source.ReviewNotes)
	for index := range source.ReviewedFields {
		source.ReviewedFields[index] = strings.TrimSpace(source.ReviewedFields[index])
	}
}

func (source *BicycleAxleInterfaceSource) Validate() error {
	if source == nil {
		return fmt.Errorf("source evidence is required")
	}
	source.Normalize()
	if !isSupportedSourceType(source.SourceType) {
		return fmt.Errorf("unsupported source_type %q", source.SourceType)
	}
	if source.PublisherName == "" || len(source.PublisherName) > 180 {
		return fmt.Errorf("publisher_name is required and must not exceed 180 bytes")
	}
	if source.DocumentTitle == "" || len(source.DocumentTitle) > 240 {
		return fmt.Errorf("document_title is required and must not exceed 240 bytes")
	}
	if source.SourceURL == "" && source.DocumentIdentifier == "" {
		return fmt.Errorf("source_url or document_identifier is required")
	}
	if source.SourceURL != "" {
		parsedURL, err := url.ParseRequestURI(source.SourceURL)
		if err != nil || (parsedURL.Scheme != "https" && parsedURL.Scheme != "http") || parsedURL.Host == "" {
			return fmt.Errorf("source_url must be an absolute HTTP or HTTPS URL")
		}
	}
	if len(source.DocumentIdentifier) > 160 || len(source.PageReference) > 80 || len(source.SourceVersion) > 120 {
		return fmt.Errorf("source document reference fields exceed their maximum length")
	}
	if !isSupportedSourceReviewStatus(source.ReviewStatus) {
		return fmt.Errorf("unsupported review_status %q", source.ReviewStatus)
	}
	if !isUniqueNonEmptyValues(source.ReviewedFields) {
		return fmt.Errorf("reviewed_fields must contain unique non-empty values")
	}
	for _, field := range source.ReviewedFields {
		if _, supported := supportedVerifiedFields[field]; !supported {
			return fmt.Errorf("reviewed_fields contains unsupported field %q", field)
		}
	}
	if source.ReviewStatus == SourceReviewStatusVerified {
		if source.VerifiedAt == nil || source.VerifiedByUserID == nil || !source.CoversAllInterfaceFields() {
			return fmt.Errorf("verified sources require a reviewer, verification time, and all interface fields")
		}
	} else if source.VerifiedAt != nil || source.VerifiedByUserID != nil {
		return fmt.Errorf("unverified sources cannot contain verification identity or time")
	}
	return nil
}

func (source *BicycleAxleInterfaceSource) CoversAllInterfaceFields() bool {
	if source == nil {
		return false
	}
	fields := make(map[string]struct{}, len(source.ReviewedFields))
	for _, field := range source.ReviewedFields {
		fields[field] = struct{}{}
	}
	for _, requiredField := range requiredVerifiedFields {
		if _, exists := fields[requiredField]; !exists {
			return false
		}
	}
	return true
}

func (source *BicycleAxleInterfaceSource) ReviewedField(fieldName string) bool {
	if source == nil {
		return false
	}
	for _, reviewedField := range source.ReviewedFields {
		if reviewedField == fieldName {
			return true
		}
	}
	return false
}

func isSupportedAxleType(axleType AxleType) bool {
	switch axleType {
	case AxleTypeQuickRelease, AxleTypeThruAxle, AxleTypeBoltOn, AxleTypeOther:
		return true
	default:
		return false
	}
}

func isSupportedSourceType(sourceType SourceType) bool {
	switch sourceType {
	case SourceTypeManufacturerDocument, SourceTypeFormalStandard, SourceTypeManufacturerProductPage, SourceTypeOther:
		return true
	default:
		return false
	}
}

func isSupportedSourceReviewStatus(status SourceReviewStatus) bool {
	switch status {
	case SourceReviewStatusSubmitted, SourceReviewStatusVerified, SourceReviewStatusRejected, SourceReviewStatusWithdrawn:
		return true
	default:
		return false
	}
}

func isUniqueNonEmptyValues(values []string) bool {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if value == "" {
			return false
		}
		if _, exists := seen[value]; exists {
			return false
		}
		seen[value] = struct{}{}
	}
	return true
}
