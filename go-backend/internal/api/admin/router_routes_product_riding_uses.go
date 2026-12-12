package admin

import (
	"commerce-platform/internal/api/middleware"
	"commerce-platform/internal/domain/auth"

	"github.com/gin-gonic/gin"
)

func registerProductRidingUseCatalogRoutes(authenticated *gin.RouterGroup, handler *ProductRidingUseCatalogHandler) {
	group := authenticated.Group("/product-riding-uses")
	group.Use(middleware.RequirePermission(auth.PermProductView))
	{
		group.GET("", handler.List)
		group.POST("", middleware.RequirePermission(auth.PermProductCreate), handler.Create)
		group.PUT("/:id", middleware.RequirePermission(auth.PermProductEdit), handler.Update)
	}
}
