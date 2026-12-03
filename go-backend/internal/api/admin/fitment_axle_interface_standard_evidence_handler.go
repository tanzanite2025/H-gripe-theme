package admin

import (
	"errors"
	"net/http"
	"time"

	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type FitmentAxleInterfaceStandardEvidenceHandler struct {
	service *service.FitmentAxleInterfaceStandardEvidenceService
}

type fitmentSourceEvidenceRequest struct {
	SourceType         fitmentcatalogdomain.EvidenceSourceType `json:"source_type"`
	PublisherName      string                                  `json:"publisher_name"`
	DocumentTitle      string                                  `json:"document_title"`
	SourceURL          string                                  `json:"source_url"`
	DocumentIdentifier string                                  `json:"document_identifier"`
	PageReference      string                                  `json:"page_reference"`
	PublishedAt        *time.Time                              `json:"published_at"`
	SourceVersion      string                                  `json:"source_version"`
	ApplicabilityScope string                                  `json:"applicability_scope"`
}

type fitmentEvidenceReviewRequest struct {
	ReviewStatus   fitmentcatalogdomain.EvidenceReviewStatus `json:"review_status"`
	ReviewedFields []string                                  `json:"reviewed_fields"`
	ReviewNotes    string                                    `json:"review_notes"`
}

func NewFitmentAxleInterfaceStandardEvidenceHandler(evidenceService *service.FitmentAxleInterfaceStandardEvidenceService) *FitmentAxleInterfaceStandardEvidenceHandler {
	return &FitmentAxleInterfaceStandardEvidenceHandler{service: evidenceService}
}

func (h *FitmentAxleInterfaceStandardEvidenceHandler) ListFrameEvidence(c *gin.Context) {
	entryID, ok := parseFitmentCatalogID(c, "frame fitment entry ID")
	if !ok {
		return
	}
	bundles, err := h.service.ListFrameEvidence(entryID)
	if err != nil {
		respondFitmentEvidenceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"relations": bundles})
}

func (h *FitmentAxleInterfaceStandardEvidenceHandler) CreateFrameEvidence(c *gin.Context) {
	entryID, ok := parseFitmentCatalogID(c, "frame fitment entry ID")
	if !ok {
		return
	}
	relationID, ok := parseFitmentCatalogPathID(c, "relation_id", "frame axle relationship ID")
	if !ok {
		return
	}
	var request fitmentSourceEvidenceRequest
	if err := bindFitmentJSON(c, &request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	source, err := h.service.CreateFrameEvidence(entryID, relationID, c.GetUint("user_id"), fitmentSourceEvidenceInput(request))
	if err != nil {
		respondFitmentEvidenceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"evidence": source})
}

func (h *FitmentAxleInterfaceStandardEvidenceHandler) ReviewFrameEvidence(c *gin.Context) {
	entryID, ok := parseFitmentCatalogID(c, "frame fitment entry ID")
	if !ok {
		return
	}
	evidenceID, ok := parseFitmentCatalogPathID(c, "evidence_id", "frame source evidence ID")
	if !ok {
		return
	}
	var request fitmentEvidenceReviewRequest
	if err := bindFitmentJSON(c, &request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	source, err := h.service.ReviewFrameEvidence(entryID, evidenceID, c.GetUint("user_id"), service.FitmentEvidenceReviewInput{
		ReviewStatus:   request.ReviewStatus,
		ReviewedFields: request.ReviewedFields,
		ReviewNotes:    request.ReviewNotes,
	})
	if err != nil {
		respondFitmentEvidenceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"evidence": source})
}

func (h *FitmentAxleInterfaceStandardEvidenceHandler) ListForkEvidence(c *gin.Context) {
	entryID, ok := parseFitmentCatalogID(c, "fork fitment entry ID")
	if !ok {
		return
	}
	bundles, err := h.service.ListForkEvidence(entryID)
	if err != nil {
		respondFitmentEvidenceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"relations": bundles})
}

func (h *FitmentAxleInterfaceStandardEvidenceHandler) CreateForkEvidence(c *gin.Context) {
	entryID, ok := parseFitmentCatalogID(c, "fork fitment entry ID")
	if !ok {
		return
	}
	relationID, ok := parseFitmentCatalogPathID(c, "relation_id", "fork axle relationship ID")
	if !ok {
		return
	}
	var request fitmentSourceEvidenceRequest
	if err := bindFitmentJSON(c, &request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	source, err := h.service.CreateForkEvidence(entryID, relationID, c.GetUint("user_id"), fitmentSourceEvidenceInput(request))
	if err != nil {
		respondFitmentEvidenceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"evidence": source})
}

func (h *FitmentAxleInterfaceStandardEvidenceHandler) ReviewForkEvidence(c *gin.Context) {
	entryID, ok := parseFitmentCatalogID(c, "fork fitment entry ID")
	if !ok {
		return
	}
	evidenceID, ok := parseFitmentCatalogPathID(c, "evidence_id", "fork source evidence ID")
	if !ok {
		return
	}
	var request fitmentEvidenceReviewRequest
	if err := bindFitmentJSON(c, &request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	source, err := h.service.ReviewForkEvidence(entryID, evidenceID, c.GetUint("user_id"), service.FitmentEvidenceReviewInput{
		ReviewStatus:   request.ReviewStatus,
		ReviewedFields: request.ReviewedFields,
		ReviewNotes:    request.ReviewNotes,
	})
	if err != nil {
		respondFitmentEvidenceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"evidence": source})
}

func fitmentSourceEvidenceInput(request fitmentSourceEvidenceRequest) service.FitmentSourceEvidenceInput {
	return service.FitmentSourceEvidenceInput{
		SourceType:         request.SourceType,
		PublisherName:      request.PublisherName,
		DocumentTitle:      request.DocumentTitle,
		SourceURL:          request.SourceURL,
		DocumentIdentifier: request.DocumentIdentifier,
		PageReference:      request.PageReference,
		PublishedAt:        request.PublishedAt,
		SourceVersion:      request.SourceVersion,
		ApplicabilityScope: request.ApplicabilityScope,
	}
}

func respondFitmentEvidenceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrFitmentEvidenceNotFound), errors.Is(err, service.ErrFrameFitmentEntryNotFound), errors.Is(err, service.ErrForkFitmentEntryNotFound), errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "fitment source evidence or relationship not found"})
	case errors.Is(err, service.ErrFitmentEvidenceInvalid), errors.Is(err, service.ErrFrameFitmentEntryInvalid), errors.Is(err, service.ErrForkFitmentEntryInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to manage fitment source evidence"})
	}
}
