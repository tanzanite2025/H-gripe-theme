package admin

import (
	"commerce-platform/internal/api/middleware"
	"commerce-platform/internal/domain/auth"

	"github.com/gin-gonic/gin"
)

func registerCustomerDownloadDocumentRoutes(authenticated *gin.RouterGroup, handler *CustomerDownloadDocumentHandler) {
	if handler == nil {
		return
	}
	group := authenticated.Group("/content/customer-downloads")
	group.Use(middleware.RequirePermission(auth.PermContentView))
	group.GET("", handler.List)
	group.POST("/upload", middleware.RequirePermission(auth.PermContentCreate), handler.Upload)
	group.POST("", middleware.RequirePermission(auth.PermContentCreate), handler.Create)
	group.PATCH("/:id", middleware.RequirePermission(auth.PermContentEdit), handler.Update)
}
