package upload

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/webp"
)

const (
	CodeEmptyFile              = "empty_file"
	CodeFileTooLarge           = "file_too_large"
	CodeInvalidType            = "invalid_type"
	CodeInvalidDimensions      = "invalid_dimensions"
	CodeTooManyFiles           = "too_many_files"
	SiteLogoImageContentType   = "image/webp"
	SiteLogoImageDimension     = 512
	imageHeaderInspectionBytes = 1 << 20
	webPHeaderInspectionBytes  = 64
)

type ValidationError struct {
	Code    string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type FileRule struct {
	MaxSize             int64
	AllowedExtensions   []string
	AllowedContentTypes []string
	ExactWidth          int
	ExactHeight         int
	AspectRatioWidth    int
	AspectRatioHeight   int
	MaxWidth            int
	MaxHeight           int
	MaxPixels           int64
}

type FilesRule struct {
	FileRule
	MaxFiles     int
	MaxTotalSize int64
}

var (
	ShowcaseImageRule = FilesRule{
		FileRule: FileRule{
			MaxSize:             5 << 20,
			AllowedExtensions:   []string{".webp"},
			AllowedContentTypes: []string{"image/webp"},
			MaxWidth:            6000,
			MaxHeight:           6000,
			MaxPixels:           16_000_000,
		},
		MaxFiles:     10,
		MaxTotalSize: 50 << 20,
	}
	SuggestionImageRule = FileRule{
		MaxSize:             5 << 20,
		AllowedExtensions:   []string{".jpg", ".jpeg", ".png", ".webp", ".gif"},
		AllowedContentTypes: []string{"image/jpeg", "image/png", "image/webp", "image/gif"},
		MaxWidth:            6000,
		MaxHeight:           6000,
		MaxPixels:           16_000_000,
	}
	FAQAnswerImageRule = FileRule{
		MaxSize:             3 << 20,
		AllowedExtensions:   []string{".webp"},
		AllowedContentTypes: []string{"image/webp"},
		ExactWidth:          800,
		ExactHeight:         800,
		MaxWidth:            800,
		MaxHeight:           800,
		MaxPixels:           800 * 800,
	}
	WarrantyImageRule = FilesRule{
		FileRule: FileRule{
			MaxSize:             8 << 20,
			AllowedExtensions:   []string{".jpg", ".jpeg", ".png", ".webp", ".gif"},
			AllowedContentTypes: []string{"image/jpeg", "image/png", "image/webp", "image/gif"},
			MaxWidth:            8000,
			MaxHeight:           8000,
			MaxPixels:           24_000_000,
		},
		MaxFiles:     10,
		MaxTotalSize: 80 << 20,
	}
	WarrantyVideoRule = FileRule{
		MaxSize:             50 << 20,
		AllowedExtensions:   []string{".mp4", ".mov", ".webm"},
		AllowedContentTypes: []string{"video/mp4", "video/quicktime", "video/webm"},
	}
	// OrderEvidencePODDocumentRule accepts only carrier-issued PDF files. It is
	// intentionally separate from the image evidence rule so a PDF cannot be
	// attached to unrelated fulfillment evidence items.
	OrderEvidencePODDocumentRule = FileRule{
		MaxSize:             10 << 20,
		AllowedExtensions:   []string{".pdf"},
		AllowedContentTypes: []string{"application/pdf"},
	}
	CustomerDownloadDocumentRule = FileRule{
		MaxSize:             25 << 20,
		AllowedExtensions:   []string{".pdf"},
		AllowedContentTypes: []string{"application/pdf"},
	}
	ProductImageRule = FileRule{
		MaxSize:             12 << 20,
		AllowedExtensions:   []string{".jpg", ".jpeg", ".png", ".webp"},
		AllowedContentTypes: []string{"image/jpeg", "image/png", "image/webp"},
		MaxWidth:            8000,
		MaxHeight:           8000,
		MaxPixels:           24_000_000,
	}
	ProductDescriptionImageRule = FileRule{
		MaxSize:             12 << 20,
		AllowedExtensions:   []string{".jpg", ".jpeg", ".png", ".webp"},
		AllowedContentTypes: []string{"image/jpeg", "image/png", "image/webp"},
		MaxWidth:            8000,
		MaxHeight:           8000,
		MaxPixels:           24_000_000,
	}
	ProductVariantSwatchRule = FileRule{
		MaxSize:             2 << 20,
		AllowedExtensions:   []string{".jpg", ".jpeg", ".png", ".webp"},
		AllowedContentTypes: []string{"image/jpeg", "image/png", "image/webp"},
		MaxWidth:            2048,
		MaxHeight:           2048,
		MaxPixels:           4_194_304,
	}
	FaviconImageRule = FileRule{
		MaxSize:             1 << 20,
		AllowedExtensions:   []string{".jpg", ".jpeg", ".png", ".webp"},
		AllowedContentTypes: []string{"image/jpeg", "image/png", "image/webp"},
		MaxWidth:            1024,
		MaxHeight:           1024,
		MaxPixels:           1_048_576,
	}
	CustomerServiceAvatarRule = FileRule{
		MaxSize:             2 << 20,
		AllowedExtensions:   []string{".jpg", ".jpeg", ".png", ".webp"},
		AllowedContentTypes: []string{"image/jpeg", "image/png", "image/webp"},
		MaxWidth:            2048,
		MaxHeight:           2048,
		MaxPixels:           4_194_304,
	}
	SiteLogoImageRule = FileRule{
		MaxSize:             1 << 20,
		AllowedExtensions:   []string{".webp"},
		AllowedContentTypes: []string{SiteLogoImageContentType},
		ExactWidth:          SiteLogoImageDimension,
		ExactHeight:         SiteLogoImageDimension,
		MaxWidth:            SiteLogoImageDimension,
		MaxHeight:           SiteLogoImageDimension,
		AspectRatioWidth:    1,
		AspectRatioHeight:   1,
		MaxPixels:           SiteLogoImageDimension * SiteLogoImageDimension,
	}
	ProductVideoRule = FileRule{
		MaxSize:             80 << 20,
		AllowedExtensions:   []string{".mp4", ".mov", ".webm"},
		AllowedContentTypes: []string{"video/mp4", "video/quicktime", "video/webm"},
	}
)

func ValidateFile(file *multipart.FileHeader, rule FileRule) error {
	if file == nil || file.Size <= 0 {
		return validationError(CodeEmptyFile, "empty_file: uploaded file is empty")
	}
	if rule.MaxSize > 0 && file.Size > rule.MaxSize {
		return validationError(CodeFileTooLarge, "file_too_large: %s exceeds %s", file.Filename, formatBytes(rule.MaxSize))
	}
	if !extensionAllowed(file.Filename, rule.AllowedExtensions) {
		return validationError(CodeInvalidType, "invalid_type: %s has an unsupported file extension", file.Filename)
	}

	contentType, err := DetectContentType(file)
	if err != nil {
		return err
	}
	if !contentTypeAllowed(contentType, rule.AllowedContentTypes) {
		return validationError(CodeInvalidType, "invalid_type: %s content type %s is not allowed", file.Filename, contentType)
	}
	return validateImageDimensions(file, rule, contentType)
}

func ValidateWebPDimensions(file *multipart.FileHeader, expectedWidth, expectedHeight int) error {
	if file == nil {
		return validationError(CodeEmptyFile, "empty_file: uploaded file is empty")
	}
	width, height, err := webPDimensions(file)
	if err != nil {
		return validationError(CodeInvalidType, "invalid_type: unable to read WebP dimensions")
	}
	if width != expectedWidth || height != expectedHeight {
		return validationError(CodeInvalidType, "invalid_type: FAQ image must be exactly %dx%d pixels (received %dx%d)", expectedWidth, expectedHeight, width, height)
	}
	return nil
}

// ReadImageDimensions returns the pixel dimensions for an uploaded image.
func ReadImageDimensions(file *multipart.FileHeader) (int, int, error) {
	if file == nil {
		return 0, 0, validationError(CodeEmptyFile, "empty_file: uploaded file is empty")
	}

	contentType, err := DetectContentType(file)
	if err != nil {
		return 0, 0, err
	}
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(contentType)), "image/") {
		return 0, 0, validationError(CodeInvalidType, "invalid_type: uploaded file is not an image")
	}

	return imageDimensions(file, contentType)
}

func validateImageDimensions(file *multipart.FileHeader, rule FileRule, contentType string) error {
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(contentType)), "image/") {
		return nil
	}

	width, height, err := imageDimensions(file, contentType)
	if err != nil {
		return validationError(CodeInvalidType, "invalid_type: unable to read image dimensions")
	}
	if width <= 0 || height <= 0 {
		return validationError(CodeInvalidType, "invalid_type: image dimensions are invalid")
	}
	if rule.ExactWidth > 0 && rule.ExactHeight > 0 && (width != rule.ExactWidth || height != rule.ExactHeight) {
		return validationError(
			CodeInvalidDimensions,
			"invalid_dimensions: %s must be exactly %dx%d pixels (received %dx%d)",
			file.Filename,
			rule.ExactWidth,
			rule.ExactHeight,
			width,
			height,
		)
	}
	if rule.AspectRatioWidth > 0 && rule.AspectRatioHeight > 0 &&
		int64(width)*int64(rule.AspectRatioHeight) != int64(height)*int64(rule.AspectRatioWidth) {
		return validationError(
			CodeInvalidDimensions,
			"invalid_dimensions: %s must keep a %d:%d aspect ratio (received %dx%d)",
			file.Filename,
			rule.AspectRatioWidth,
			rule.AspectRatioHeight,
			width,
			height,
		)
	}
	if rule.MaxWidth > 0 && width > rule.MaxWidth {
		return validationError(CodeInvalidDimensions, "invalid_dimensions: %s width exceeds %d pixels", file.Filename, rule.MaxWidth)
	}
	if rule.MaxHeight > 0 && height > rule.MaxHeight {
		return validationError(CodeInvalidDimensions, "invalid_dimensions: %s height exceeds %d pixels", file.Filename, rule.MaxHeight)
	}
	if rule.MaxPixels > 0 && int64(width)*int64(height) > rule.MaxPixels {
		return validationError(CodeInvalidDimensions, "invalid_dimensions: %s exceeds %d total pixels", file.Filename, rule.MaxPixels)
	}
	if err := validateImageContent(file, contentType, width, height); err != nil {
		return err
	}
	return nil
}

func imageDimensions(file *multipart.FileHeader, contentType string) (int, int, error) {
	if contentType == "image/webp" {
		return webPDimensions(file)
	}

	src, err := file.Open()
	if err != nil {
		return 0, 0, fmt.Errorf("open image: %w", err)
	}
	defer func() { _ = src.Close() }()

	config, _, err := image.DecodeConfig(io.LimitReader(src, imageHeaderInspectionBytes))
	if err != nil {
		return 0, 0, err
	}
	return config.Width, config.Height, nil
}

func validateImageContent(file *multipart.FileHeader, contentType string, expectedWidth, expectedHeight int) error {
	if contentType == "image/webp" {
		animated, err := webPIsAnimated(file)
		if err != nil {
			return validationError(CodeInvalidType, "invalid_type: unable to inspect WebP animation")
		}
		if animated {
			return validationError(CodeInvalidType, "invalid_type: animated WebP is not supported for generated media")
		}
	}

	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("open image for content validation: %w", err)
	}
	defer func() { _ = src.Close() }()

	decoded, decodedType, err := image.Decode(src)
	if err != nil {
		return validationError(CodeInvalidType, "invalid_type: %s image content is invalid", file.Filename)
	}
	if !imageFormatMatchesContentType(decodedType, contentType) {
		return validationError(CodeInvalidType, "invalid_type: %s image content does not match its declared type", file.Filename)
	}
	bounds := decoded.Bounds()
	if bounds.Dx() != expectedWidth || bounds.Dy() != expectedHeight {
		return validationError(
			CodeInvalidDimensions,
			"invalid_dimensions: %s image dimensions changed during decoding (received %dx%d)",
			file.Filename,
			bounds.Dx(),
			bounds.Dy(),
		)
	}
	return nil
}

func webPIsAnimated(file *multipart.FileHeader) (bool, error) {
	src, err := file.Open()
	if err != nil {
		return false, err
	}
	defer func() { _ = src.Close() }()

	data, err := io.ReadAll(io.LimitReader(src, webPHeaderInspectionBytes))
	if err != nil {
		return false, err
	}
	if len(data) < 21 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return false, fmt.Errorf("invalid WebP container")
	}
	if string(data[12:16]) != "VP8X" {
		return false, nil
	}
	return data[20]&0x02 != 0, nil
}

func imageFormatMatchesContentType(format, contentType string) bool {
	switch strings.ToLower(strings.TrimSpace(contentType)) {
	case "image/gif":
		return strings.EqualFold(format, "gif")
	case "image/jpeg":
		return strings.EqualFold(format, "jpeg")
	case "image/png":
		return strings.EqualFold(format, "png")
	case "image/webp":
		return strings.EqualFold(format, "webp")
	default:
		return false
	}
}

func webPDimensions(file *multipart.FileHeader) (int, int, error) {
	src, err := file.Open()
	if err != nil {
		return 0, 0, fmt.Errorf("open WebP image: %w", err)
	}
	defer func() { _ = src.Close() }()

	data, err := io.ReadAll(io.LimitReader(src, webPHeaderInspectionBytes))
	if err != nil {
		return 0, 0, fmt.Errorf("read WebP image header: %w", err)
	}
	return parseWebPDimensions(data)
}

func ValidateFiles(files []*multipart.FileHeader, rule FilesRule) error {
	if rule.MaxFiles > 0 && len(files) > rule.MaxFiles {
		return validationError(CodeTooManyFiles, "too_many_files: maximum %d files allowed", rule.MaxFiles)
	}

	var totalSize int64
	for _, file := range files {
		if file != nil {
			totalSize += file.Size
		}
		if rule.MaxTotalSize > 0 && totalSize > rule.MaxTotalSize {
			return validationError(CodeFileTooLarge, "file_too_large: total upload size exceeds %s", formatBytes(rule.MaxTotalSize))
		}
		if err := ValidateFile(file, rule.FileRule); err != nil {
			return err
		}
	}
	return nil
}

func ErrorCode(err error) string {
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		return validationErr.Code
	}
	return "invalid_upload"
}

func HTTPStatus(err error) int {
	switch ErrorCode(err) {
	case CodeFileTooLarge:
		return http.StatusRequestEntityTooLarge
	case CodeInvalidDimensions:
		return http.StatusUnprocessableEntity
	case CodeInvalidType:
		return http.StatusUnsupportedMediaType
	default:
		return http.StatusBadRequest
	}
}

// DetectContentType returns the server-sniffed MIME type for an uploaded file.
// It inspects the first 512 bytes and supplements net/http sniffing for video
// formats that are otherwise returned as application/octet-stream.
func DetectContentType(file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to inspect uploaded file: %w", err)
	}
	defer func() { _ = src.Close() }()

	header := make([]byte, 512)
	n, err := io.ReadFull(src, header)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("failed to inspect uploaded file: %w", err)
	}
	return DetectContentTypeFromHeaderIncludingVideoFormats(header[:n]), nil
}

// DetectContentTypeFromHeaderIncludingVideoFormats applies the same MIME rules to uploaded and stored bytes.
// Callers supply at most the first 512 bytes.
func DetectContentTypeFromHeaderIncludingVideoFormats(header []byte) string {
	contentType := http.DetectContentType(header)
	if contentType == "application/octet-stream" {
		if videoContentType := sniffVideoContentType(header); videoContentType != "" {
			return videoContentType
		}
	}
	return contentType
}

func sniffVideoContentType(header []byte) string {
	if len(header) >= 12 && bytes.Equal(header[4:8], []byte("ftyp")) {
		brand := strings.TrimSpace(string(header[8:12]))
		if brand == "qt" {
			return "video/quicktime"
		}
		return "video/mp4"
	}

	if len(header) >= 4 && bytes.Equal(header[:4], []byte{0x1a, 0x45, 0xdf, 0xa3}) {
		if bytes.Contains(bytes.ToLower(header), []byte("webm")) {
			return "video/webm"
		}
	}
	return ""
}

func parseWebPDimensions(data []byte) (int, int, error) {
	if len(data) < 16 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return 0, 0, fmt.Errorf("invalid WebP container")
	}

	chunkType := string(data[12:16])
	switch chunkType {
	case "VP8X":
		if len(data) < 30 {
			return 0, 0, fmt.Errorf("truncated VP8X chunk")
		}
		width := 1 + (int(data[24]) | int(data[25])<<8 | int(data[26])<<16)
		height := 1 + (int(data[27]) | int(data[28])<<8 | int(data[29])<<16)
		return width, height, nil
	case "VP8L":
		if len(data) < 25 || data[20] != 0x2f {
			return 0, 0, fmt.Errorf("invalid VP8L header")
		}
		bits := uint32(data[21]) | uint32(data[22])<<8 | uint32(data[23])<<16 | uint32(data[24])<<24
		width := 1 + int(bits&0x3fff)
		height := 1 + int((bits>>14)&0x3fff)
		return width, height, nil
	case "VP8 ":
		if len(data) < 30 {
			return 0, 0, fmt.Errorf("truncated VP8 chunk")
		}
		for index := 20; index+6 < len(data) && index < 64; index++ {
			if data[index] == 0x9d && data[index+1] == 0x01 && data[index+2] == 0x2a {
				width := int(data[index+3]) | int(data[index+4])<<8
				height := int(data[index+5]) | int(data[index+6])<<8
				return width & 0x3fff, height & 0x3fff, nil
			}
		}
	}
	return 0, 0, fmt.Errorf("unsupported WebP chunk")
}

func extensionAllowed(filename string, allowed []string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	for _, item := range allowed {
		if ext == strings.ToLower(item) {
			return true
		}
	}
	return false
}

func contentTypeAllowed(contentType string, allowed []string) bool {
	contentType = strings.ToLower(strings.TrimSpace(contentType))
	for _, item := range allowed {
		if contentType == strings.ToLower(item) {
			return true
		}
	}
	return false
}

func validationError(code string, format string, args ...interface{}) error {
	return &ValidationError{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
	}
}

func formatBytes(size int64) string {
	if size%(1<<20) == 0 {
		return fmt.Sprintf("%dMB", size/(1<<20))
	}
	return fmt.Sprintf("%d bytes", size)
}
