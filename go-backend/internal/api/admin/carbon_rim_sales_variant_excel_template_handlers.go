package admin

import (
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

const carbonRimSalesVariantExcelUploadMaximumBytes = 10 * 1024 * 1024

func (h *ProductHandler) DownloadCarbonRimSalesVariantExcelTemplate(c *gin.Context) {
	template, err := service.BuildCarbonRimSalesVariantExcelTemplate()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "车圈 SKU Excel 模板生成失败"})
		return
	}

	c.Header("Content-Disposition", `attachment; filename="carbon-rim-sales-sku-template.xlsx"`)
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", template)
}

func (h *ProductHandler) PreviewCarbonRimSalesVariantExcelImport(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, carbonRimSalesVariantExcelUploadMaximumBytes+(1<<20))
	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Excel 上传请求超过 11 MB"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择车圈 SKU Excel 文件"})
		return
	}
	if strings.ToLower(filepath.Ext(fileHeader.Filename)) != ".xlsx" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "只支持 .xlsx 格式的车圈 SKU 模板"})
		return
	}
	if fileHeader.Size <= 0 || fileHeader.Size > carbonRimSalesVariantExcelUploadMaximumBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Excel 文件必须大于 0 且不超过 10 MB"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无法读取 Excel 文件"})
		return
	}
	defer func() { _ = file.Close() }()

	preview, err := service.PreviewCarbonRimSalesVariantExcelImport(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"preview": preview})
}
