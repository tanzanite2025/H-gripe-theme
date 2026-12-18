package downloads

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"commerce-platform/internal/pkg/pagination"
	"commerce-platform/internal/pkg/response"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	documentService *service.CustomerDownloadDocumentService
	mediaService    *service.MediaService
}

func NewHandler(documentService *service.CustomerDownloadDocumentService, mediaService *service.MediaService) *Handler {
	return &Handler{documentService: documentService, mediaService: mediaService}
}

type publicDownloadItem struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Category    string `json:"category"`
	Locale      string `json:"locale"`
	Version     string `json:"version,omitempty"`
	Filename    string `json:"filename"`
	Size        int64  `json:"size"`
	UpdatedAt   string `json:"updated_at"`
	FileURL     string `json:"file_url"`
}

func (h *Handler) List(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if h == nil || h.documentService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "customer downloads are unavailable"})
		return
	}
	params := pagination.ParsePagination(c)
	documents, total, err := h.documentService.ListPublic(service.CustomerDownloadDocumentListInput{
		Page: params.Page, PageSize: params.PageSize, Locale: c.Query("locale"), Category: c.Query("category"), Search: c.Query("query"),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "customer downloads are unavailable"})
		return
	}

	items := make([]publicDownloadItem, 0, len(documents))
	for _, document := range documents {
		items = append(items, publicDownloadItem{
			ID: document.ID, Title: document.Title, Description: document.Description, Category: document.Category, Locale: document.Locale, Version: document.Version,
			Filename: document.Filename, Size: document.FileSize, UpdatedAt: document.UpdatedFileAt.UTC().Format("2006-01-02T15:04:05Z"), FileURL: fmt.Sprintf("/api/v1/resources/downloads/%d/file", document.ID),
		})
	}
	response.Paged(c, gin.H{"downloads": items}, params.Page, params.PageSize, total)
}

func (h *Handler) ServeFile(c *gin.Context) {
	if h == nil || h.documentService == nil || h.mediaService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "customer download is unavailable"})
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid customer download id"})
		return
	}
	document, err := h.documentService.Get(uint(id))
	if err != nil || document.Status != "active" || document.MediaType != "document" || document.MediaStatus != "active" || document.Visibility != "public" {
		c.JSON(http.StatusNotFound, gin.H{"error": "customer download not found"})
		return
	}
	file, err := h.mediaService.OpenAssetFile(c.Request.Context(), document.MediaAssetID)
	if err != nil || file == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "customer download file is unavailable"})
		return
	}
	currentDocument, currentErr := h.documentService.Get(uint(id))
	if currentErr != nil || currentDocument.Status != "active" || currentDocument.MediaType != "document" || currentDocument.MediaStatus != "active" || currentDocument.Visibility != "public" {
		if file.ReadCloser != nil {
			_ = file.ReadCloser.Close()
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "customer download is no longer available"})
		return
	}
	if strings.TrimSpace(file.RedirectURL) != "" {
		c.Redirect(http.StatusTemporaryRedirect, file.RedirectURL)
		return
	}
	if file.ReadCloser == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "customer download file is unavailable"})
		return
	}
	defer func() { _ = file.ReadCloser.Close() }()
	filename := file.Filename
	if strings.TrimSpace(filename) == "" {
		filename = document.Filename
	}
	// Document records can be archived or replaced while the URL remains the
	// same. Avoid serving a cached file after its publication state changes.
	c.Header("Cache-Control", "no-store")
	disposition := "inline"
	if c.Query("download") == "1" {
		disposition = "attachment"
	}
	c.Header("Content-Disposition", fmt.Sprintf("%s; filename=%s", disposition, strconv.Quote(filename)))
	c.Header("X-Content-Type-Options", "nosniff")
	c.DataFromReader(http.StatusOK, file.Size, "application/pdf", file.ReadCloser, nil)
}
