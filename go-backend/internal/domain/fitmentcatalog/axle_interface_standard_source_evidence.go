package fitmentcatalog

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

type EvidenceSourceType string

const (
	EvidenceSourceManufacturerDocument    EvidenceSourceType = "manufacturer_document"
	EvidenceSourceFormalStandard          EvidenceSourceType = "formal_standard"
	EvidenceSourceManufacturerProductPage EvidenceSourceType = "manufacturer_product_page"
	EvidenceSourceOther                   EvidenceSourceType = "other"
)

type EvidenceReviewStatus string

const (
	EvidenceReviewSubmitted EvidenceReviewStatus = "submitted"
	EvidenceReviewVerified  EvidenceReviewStatus = "verified"
	EvidenceReviewRejected  EvidenceReviewStatus = "rejected"
	EvidenceReviewWithdrawn EvidenceReviewStatus = "withdrawn"
)

const (
	EvidenceReviewedBrandModelIdentity = "brand_model_identity"
	EvidenceReviewedModelYearScope     = "model_year_scope"
	EvidenceReviewedMarketScope        = "market_scope"
	EvidenceReviewedAxleStandard       = "axle_interface_standard"
	EvidenceReviewedWheelSize          = "wheel_size"
)

var RequiredEvidenceReviewedFields = []string{
	EvidenceReviewedBrandModelIdentity,
	EvidenceReviewedModelYearScope,
	EvidenceReviewedMarketScope,
	EvidenceReviewedAxleStandard,
}

type FitmentClaimSnapshot struct {
	BrandName      string   `json:"brand_name"`
	ModelName      string   `json:"model_name"`
	SeriesName     string   `json:"series_name"`
	GenerationName string   `json:"generation_name"`
	YearMode       YearMode `json:"year_mode"`
	YearFrom       *int     `json:"year_from"`
	YearTo         *int     `json:"year_to"`
	MarketCode     string   `json:"market_code"`
	WheelSize      string   `json:"wheel_size,omitempty"`
	StandardCode   string   `json:"standard_code"`
}

func NewFrameFitmentClaimSnapshot(entry *FrameFitmentEntry, standardCode string) FitmentClaimSnapshot {
	if entry == nil {
		return FitmentClaimSnapshot{}
	}
	return FitmentClaimSnapshot{
		BrandName:      entry.BrandName,
		ModelName:      entry.ModelName,
		SeriesName:     entry.SeriesName,
		GenerationName: entry.GenerationName,
		YearMode:       entry.YearMode,
		YearFrom:       entry.YearFrom,
		YearTo:         entry.YearTo,
		MarketCode:     entry.MarketCode,
		WheelSize:      entry.WheelSize,
		StandardCode:   standardCode,
	}
}

func NewForkFitmentClaimSnapshot(entry *ForkFitmentEntry, standardCode string) FitmentClaimSnapshot {
	if entry == nil {
		return FitmentClaimSnapshot{}
	}
	return FitmentClaimSnapshot{
		BrandName:      entry.BrandName,
		ModelName:      entry.ModelName,
		SeriesName:     entry.SeriesName,
		GenerationName: entry.GenerationName,
		YearMode:       entry.YearMode,
		YearFrom:       entry.YearFrom,
		YearTo:         entry.YearTo,
		MarketCode:     entry.MarketCode,
		WheelSize:      entry.WheelSize,
		StandardCode:   standardCode,
	}
}

type AxleInterfaceStandardEvidenceFields struct {
	ID                    uint                        `gorm:"primaryKey" json:"id"`
	SourceType            EvidenceSourceType          `gorm:"size:32;not null" json:"source_type"`
	PublisherName         string                      `gorm:"size:180;not null" json:"publisher_name"`
	DocumentTitle         string                      `gorm:"size:240;not null" json:"document_title"`
	SourceURL             string                      `gorm:"type:text;not null" json:"source_url"`
	DocumentIdentifier    string                      `gorm:"size:160;not null" json:"document_identifier"`
	PageReference         string                      `gorm:"size:80;not null" json:"page_reference"`
	PublishedAt           *time.Time                  `gorm:"type:date" json:"published_at"`
	SourceVersion         string                      `gorm:"size:120;not null" json:"source_version"`
	ApplicabilityScope    string                      `gorm:"type:text;not null" json:"applicability_scope"`
	ApplicabilitySnapshot FitmentClaimSnapshot        `gorm:"serializer:json;type:jsonb;not null" json:"applicability_snapshot"`
	ReviewStatus          EvidenceReviewStatus        `gorm:"size:16;not null;index" json:"review_status"`
	SubmittedByUserID     *uint                       `json:"submitted_by_user_id"`
	VerifiedAt            *time.Time                  `json:"verified_at"`
	VerifiedByUserID      *uint                       `json:"verified_by_user_id"`
	CreatedAt             time.Time                   `json:"created_at"`
	UpdatedAt             time.Time                   `json:"updated_at"`
	ReviewEvents          []EvidenceReviewEventFields `gorm:"-" json:"review_events"`
}

type FrameAxleInterfaceStandardEvidence struct {
	AxleInterfaceStandardEvidenceFields `gorm:"embedded"`
	RelationID                          uint `gorm:"not null;index" json:"relation_id"`
}

func (FrameAxleInterfaceStandardEvidence) TableName() string {
	return "fitment_frame_axle_interface_standard_evidence"
}

type ForkAxleInterfaceStandardEvidence struct {
	AxleInterfaceStandardEvidenceFields `gorm:"embedded"`
	RelationID                          uint `gorm:"not null;index" json:"relation_id"`
}

func (ForkAxleInterfaceStandardEvidence) TableName() string {
	return "fitment_fork_axle_interface_standard_evidence"
}

type EvidenceReviewEventFields struct {
	ID             uint                 `gorm:"primaryKey" json:"id"`
	PreviousStatus EvidenceReviewStatus `gorm:"size:16;not null" json:"previous_status"`
	NewStatus      EvidenceReviewStatus `gorm:"size:16;not null" json:"new_status"`
	ReviewerUserID uint                 `gorm:"not null" json:"reviewer_user_id"`
	ReviewedFields []string             `gorm:"serializer:json;type:jsonb;not null" json:"reviewed_fields"`
	ReviewNotes    string               `gorm:"type:text;not null" json:"review_notes"`
	CreatedAt      time.Time            `json:"created_at"`
}

type FrameAxleInterfaceStandardEvidenceReviewEvent struct {
	EvidenceReviewEventFields `gorm:"embedded"`
	EvidenceID                uint `gorm:"not null;index" json:"evidence_id"`
}

func (FrameAxleInterfaceStandardEvidenceReviewEvent) TableName() string {
	return "fitment_frame_axle_interface_standard_evidence_review_events"
}

type ForkAxleInterfaceStandardEvidenceReviewEvent struct {
	EvidenceReviewEventFields `gorm:"embedded"`
	EvidenceID                uint `gorm:"not null;index" json:"evidence_id"`
}

func (ForkAxleInterfaceStandardEvidenceReviewEvent) TableName() string {
	return "fitment_fork_axle_interface_standard_evidence_review_events"
}

func (evidence *AxleInterfaceStandardEvidenceFields) Normalize() {
	if evidence == nil {
		return
	}
	evidence.PublisherName = strings.TrimSpace(evidence.PublisherName)
	evidence.DocumentTitle = strings.TrimSpace(evidence.DocumentTitle)
	evidence.SourceURL = strings.TrimSpace(evidence.SourceURL)
	evidence.DocumentIdentifier = strings.TrimSpace(evidence.DocumentIdentifier)
	evidence.PageReference = strings.TrimSpace(evidence.PageReference)
	evidence.SourceVersion = strings.TrimSpace(evidence.SourceVersion)
	evidence.ApplicabilityScope = strings.TrimSpace(evidence.ApplicabilityScope)
}

func (evidence *AxleInterfaceStandardEvidenceFields) ValidateForSubmission() error {
	if evidence == nil {
		return fmt.Errorf("source evidence is required")
	}
	evidence.Normalize()
	switch evidence.SourceType {
	case EvidenceSourceManufacturerDocument, EvidenceSourceFormalStandard, EvidenceSourceManufacturerProductPage, EvidenceSourceOther:
	default:
		return fmt.Errorf("unsupported source_type %q", evidence.SourceType)
	}
	if evidence.PublisherName == "" || len(evidence.PublisherName) > 180 {
		return fmt.Errorf("publisher_name is required and must not exceed 180 characters")
	}
	if evidence.DocumentTitle == "" || len(evidence.DocumentTitle) > 240 {
		return fmt.Errorf("document_title is required and must not exceed 240 characters")
	}
	if evidence.SourceURL == "" && evidence.DocumentIdentifier == "" {
		return fmt.Errorf("source_url or document_identifier is required")
	}
	if evidence.SourceURL != "" {
		parsed, err := url.ParseRequestURI(evidence.SourceURL)
		if err != nil || parsed.Scheme != "https" && parsed.Scheme != "http" || parsed.Host == "" {
			return fmt.Errorf("source_url must be an absolute HTTP or HTTPS URL")
		}
	}
	if len(evidence.DocumentIdentifier) > 160 || len(evidence.PageReference) > 80 || len(evidence.SourceVersion) > 120 {
		return fmt.Errorf("source identifier, page reference, or version is too long")
	}
	if evidence.ApplicabilityScope == "" {
		return fmt.Errorf("applicability_scope is required")
	}
	return nil
}

func (evidence *AxleInterfaceStandardEvidenceFields) ValidateVerification(reviewedFields []string) error {
	if err := evidence.ValidateForSubmission(); err != nil {
		return err
	}
	if evidence.SourceType != EvidenceSourceManufacturerDocument && evidence.SourceType != EvidenceSourceManufacturerProductPage {
		return fmt.Errorf("only manufacturer documents or manufacturer product pages can verify a model fitment claim")
	}
	seen := make(map[string]struct{}, len(reviewedFields))
	for _, field := range reviewedFields {
		switch field {
		case EvidenceReviewedBrandModelIdentity, EvidenceReviewedModelYearScope, EvidenceReviewedMarketScope, EvidenceReviewedAxleStandard:
		case EvidenceReviewedWheelSize:
		default:
			return fmt.Errorf("unsupported reviewed field %q", field)
		}
		seen[field] = struct{}{}
	}
	for _, field := range RequiredEvidenceReviewedFieldsForClaim(evidence.ApplicabilitySnapshot) {
		if _, ok := seen[field]; !ok {
			return fmt.Errorf("reviewed_fields must include %q", field)
		}
	}
	return nil
}

func RequiredEvidenceReviewedFieldsForClaim(snapshot FitmentClaimSnapshot) []string {
	fields := append([]string(nil), RequiredEvidenceReviewedFields...)
	if snapshot.WheelSize != "" {
		fields = append(fields, EvidenceReviewedWheelSize)
	}
	return fields
}
