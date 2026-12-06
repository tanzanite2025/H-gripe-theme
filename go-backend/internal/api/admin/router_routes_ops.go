package admin

import (
	"commerce-platform/internal/api/middleware"
	"commerce-platform/internal/domain/auth"

	"github.com/gin-gonic/gin"
)

func registerOperationsRoutes(
	authenticated *gin.RouterGroup,
	adminAccountHandler *AdminAccountHandler,
	opsOverviewHandler *OpsOverviewHandler,
	opsNetworkSummaryHandler *OpsNetworkSummaryHandler,
	outboxReconciliationHandler *OutboxReconciliationHandler,
	opsLiveDomainConfigurationHandler *OpsLiveDomainConfigurationHandler,
	opsConnectorHandler *OpsConnectorHandler,
	opsLiveProductionVPSConfigurationHandler *OpsLiveProductionVPSConfigurationHandler,
	opsProjectBindingHandler *OpsProjectBindingHandler,
	auditHandler *AuditHandler,
) {
	// 运维中心提供生产域名与 VPS 实际配置的只读查询。
	opsGroup := authenticated.Group("/ops")
	opsGroup.Use(middleware.RequirePermission(auth.PermOpsView))
	{
		opsGroup.GET("/overview", opsOverviewHandler.Get)
		opsGroup.POST("/local-backups/session", middleware.RequirePermission(auth.PermOpsBackupView), issueLocalComputerBackupMaintenanceSession)
		opsGroup.GET("/network/summary", opsNetworkSummaryHandler.Get)
		opsGroup.GET("/outbox/unknown", outboxReconciliationHandler.ListUnknown)
		opsGroup.POST("/outbox/unknown/:id/resume", middleware.RequirePermission(auth.PermSystemManage), outboxReconciliationHandler.Resume)
		opsGroup.POST("/outbox/unknown/:id/mark-processed", middleware.RequirePermission(auth.PermSystemManage), outboxReconciliationHandler.MarkProcessed)
		opsGroup.GET("/outbox/failures", outboxReconciliationHandler.ListFailures)
		opsGroup.GET("/outbox/failures/:id", outboxReconciliationHandler.GetFailure)
		opsGroup.POST("/outbox/failures/:id/retry", middleware.RequirePermission(auth.PermSystemManage), outboxReconciliationHandler.RetryFailure)
		opsGroup.POST("/outbox/failures/:id/ignore", middleware.RequirePermission(auth.PermSystemManage), outboxReconciliationHandler.IgnoreFailure)
		opsGroup.GET("/admin-accounts", middleware.AdminOnly(), adminAccountHandler.List)
		opsGroup.POST("/admin-accounts/ensure", middleware.AdminOnly(), adminAccountHandler.Ensure)
		domainsGroup := opsGroup.Group("/domains")
		domainsGroup.Use(middleware.RequirePermission(auth.PermOpsDomainView))
		{
			domainsGroup.GET("/live", opsLiveDomainConfigurationHandler.List)
		}

		connectorsGroup := opsGroup.Group("/connectors")
		connectorsGroup.Use(middleware.RequirePermission(auth.PermOpsConnectorView))
		{
			connectorsGroup.GET("", opsConnectorHandler.List)
			connectorsGroup.GET("/:id", opsConnectorHandler.Get)
			connectorsGroup.POST("", middleware.RequirePermission(auth.PermOpsConnectorEdit), opsConnectorHandler.Create)
			connectorsGroup.PUT("/:id", middleware.RequirePermission(auth.PermOpsConnectorEdit), opsConnectorHandler.Update)
			connectorsGroup.PATCH("/:id/enabled", middleware.RequirePermission(auth.PermOpsConnectorEdit), opsConnectorHandler.UpdateStatus)
			connectorsGroup.POST("/:id/test", middleware.RequirePermission(auth.PermOpsConnectorEdit), opsConnectorHandler.Test)
			connectorsGroup.POST("/oauth/start", middleware.RequirePermission(auth.PermOpsConnectorEdit), opsConnectorHandler.StartOAuth)
		}

		vpsGroup := opsGroup.Group("/vps")
		vpsGroup.Use(middleware.RequirePermission(auth.PermOpsVPSView))
		{
			vpsGroup.GET("/live", opsLiveProductionVPSConfigurationHandler.List)
		}

		projectsGroup := opsGroup.Group("/projects")
		projectsGroup.Use(middleware.RequirePermission(auth.PermOpsProjectView))
		{
			projectsGroup.GET("", opsProjectBindingHandler.List)
			projectsGroup.GET("/:id", opsProjectBindingHandler.Get)
			projectsGroup.POST("/:id/sync", middleware.RequirePermission(auth.PermOpsProjectSync), opsProjectBindingHandler.Sync)
			projectsGroup.POST("", middleware.RequirePermission(auth.PermOpsProjectEdit), opsProjectBindingHandler.Create)
			projectsGroup.PUT("/:id", middleware.RequirePermission(auth.PermOpsProjectEdit), opsProjectBindingHandler.Update)
			projectsGroup.PATCH("/:id/enabled", middleware.RequirePermission(auth.PermOpsProjectEdit), opsProjectBindingHandler.UpdateStatus)
		}
	}

	// 审计日志（需要日志查看权限）
	logsGroup := authenticated.Group("/logs")
	logsGroup.Use(middleware.RequirePermission(auth.PermLogsView))
	{
		logsGroup.GET("", auditHandler.ListAuditLogs)
		logsGroup.GET("/stats", auditHandler.GetAuditStats)
		logsGroup.GET("/recent", auditHandler.GetRecentActivities)
		logsGroup.GET("/search", auditHandler.SearchAuditLogs)
		logsGroup.GET("/:id", auditHandler.GetAuditLog)
		logsGroup.GET("/user/:user_id", auditHandler.GetUserAuditLogs)
		logsGroup.POST("/cleanup", middleware.AdminOnly(), auditHandler.DeleteOldLogs)
	}
}
