package admin

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"commerce-platform/internal/domain/media"
	"commerce-platform/internal/pkg/pagination"
	"commerce-platform/internal/pkg/response"
	"commerce-platform/internal/pkg/upload"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type CustomerDownloadDocumentHandler struct {
	service      *service.CustomerDownloadDocumentService
	mediaService *service.MediaService
}

func NewCustomerDownloadDocumentHandler(documentService *service.CustomerDownloadDocumentService, mediaService *service.MediaService) *CustomerDownloadDocumentHandler {
	return &CustomerDownloadDocumentHandler{service: documentService, mediaService: mediaService}
}

func (h *CustomerDownloadDocumentHandler) Upload(c *gin.Context) {
	if h == nil || h.service == nil || h.mediaService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "customer download documents are unavailable"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 27<<20)
	if err := c.Request.ParseMultipartForm(4 << 20); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid PDF upload"})
		return
	}
	if c.Request.MultipartForm != nil {
		defer func() { _ = c.Request.MultipartForm.RemoveAll() }()
	}
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}
	if err := upload.ValidateFile(file, upload.CustomerDownloadDocumentRule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	title := strings.TrimSpace(c.PostForm("title"))
	if title == "" {
		title = strings.TrimSuffix(file.Filename, ".pdf")
	}
	documentDescription := strings.TrimSpace(c.PostForm("description"))
	category := strings.TrimSpace(c.PostForm("category"))
	if category == "" {
		category = "general"
	}
	locale := strings.TrimSpace(c.PostForm("locale"))
	if locale == "" {
		locale = "en"
	}
	asset, err := h.mediaService.UploadAsset(c.Request.Context(), service.MediaUploadInput{
		UploadOrigin:        media.MediaUploadOriginAdministratorContent,
		UploadPurpose:       service.CustomerDownloadDocumentUploadPurpose,
		File:                file,
		MediaType:           "document",
		Alt:                 title,
		Caption:             documentDescription,
		UploadActorIdentity: media.MediaUploadActorIdentity{ActorType: media.MediaUploadActorAdministrator, AccountID: currentUserID(c)},
	})
	if err != nil {
		respondMediaError(c, err)
		return
	}
	document, err := h.service.Create(service.CustomerDownloadDocumentCreateInput{
		MediaAssetID: asset.ID, Title: title, Description: documentDescription, Category: category, Locale: locale,
		Version: strings.TrimSpace(c.PostForm("version")), SortOrder: parseCustomerDownloadSortOrder(c.PostForm("sort_order")), Status: "active",
	})
	if err != nil {
		_ = h.mediaService.DeleteAsset(c.Request.Context(), asset.ID, service.MediaAssetDeleteConfirmation(asset.ID))
		respondCustomerDownloadDocumentError(c, err)
		return
	}
	response.Created(c, gin.H{"document": document})
}

type customerDownloadDocumentRequest struct {
	MediaAssetID uint   `json:"media_asset_id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Category     string `json:"category"`
	Locale       string `json:"locale"`
	Version      string `json:"version"`
	SortOrder    int    `json:"sort_order"`
	Status       string `json:"status"`
}

func (h *CustomerDownloadDocumentHandler) List(c *gin.Context) {
	params := pagination.ParsePagination(c)
	documents, total, err := h.service.ListAdmin(service.CustomerDownloadDocumentListInput{
		Page: params.Page, PageSize: params.PageSize, Locale: c.Query("locale"), Category: c.Query("category"), Search: c.Query("query"),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "customer download documents are unavailable"})
		return
	}
	response.Paged(c, gin.H{"documents": documents}, params.Page, params.PageSize, total)
}

func (h *CustomerDownloadDocumentHandler) Create(c *gin.Context) {
	var request customerDownloadDocumentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	document, err := h.service.Create(service.CustomerDownloadDocumentCreateInput{
		MediaAssetID: request.MediaAssetID, Title: request.Title, Description: request.Description, Category: request.Category, Locale: request.Locale, Version: request.Version, SortOrder: request.SortOrder, Status: request.Status,
	})
	if err != nil {
		respondCustomerDownloadDocumentError(c, err)
		return
	}
	response.Created(c, gin.H{"document": document})
}

func (h *CustomerDownloadDocumentHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid customer download document id"})
		return
	}
	var request customerDownloadDocumentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	document, err := h.service.Update(uint(id), service.CustomerDownloadDocumentUpdateInput{
		Title: request.Title, Description: request.Description, Category: request.Category, Locale: request.Locale, Version: request.Version, SortOrder: request.SortOrder, Status: request.Status,
	})
	if err != nil {
		respondCustomerDownloadDocumentError(c, err)
		return
	}
	response.Success(c, gin.H{"document": document})
}

func respondCustomerDownloadDocumentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrCustomerDownloadDocumentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrCustomerDownloadDocumentConflict):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrCustomerDownloadDocumentInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "customer download document operation failed"})
	}
}

func parseCustomerDownloadSortOrder(value string) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed < 0 {
		return 0
	}
	return parsed
}
