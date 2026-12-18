package admin

import (
	"os"
	"strings"
	"time"

	seoapi "commerce-platform/internal/api/admin/seo"
	urlapi "commerce-platform/internal/api/admin/urlmanagement"
	workbenchfeedapi "commerce-platform/internal/api/admin/workbenchfeed"
	"commerce-platform/internal/api/middleware"
	"commerce-platform/internal/api/realtime"
	"commerce-platform/internal/app"
	"commerce-platform/internal/domain/auth"
	"commerce-platform/internal/pkg/config"
	"commerce-platform/internal/pkg/securecookie"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

// RegisterAdminRoutes 注册管理后台路由
func RegisterAdminRoutes(r *gin.Engine, deps *app.Dependencies, cfg *config.Config) {
	// 初始化 repositories
	services := deps.Services
	authService := services.Auth
	ugcShowcaseService := services.UGCShowcase
	warrantyService := services.Warranty
	userService := services.User
	postService := services.Post
	productService := services.Product
	productSupplierCostRecordService := services.ProductSupplierCostRecord
	frameFitmentEntryService := services.FrameFitmentEntry
	forkFitmentEntryService := services.ForkFitmentEntry
	productProfitabilityService := services.ProductProfitability
	orderService := services.Order
	afterSalesService := services.AfterSales
	paymentService := services.Payment
	marketingService := services.Marketing
	dashboardService := services.Dashboard

	// 初始化 handlers
	cookieOptions := securecookie.Options{
		Secure:   cfg.Cookie.SecureEnabled(cfg.Server),
		SameSite: cfg.Cookie.SameSiteMode(),
		Domain:   cfg.Cookie.Domain,
		Path:     "/api/admin",
		CSRFPath: "/",
		Names:    securecookie.AdminCookieNames(),
	}
	authHandler := NewAuthHandler(authService, cookieOptions)
	adminAccountHandler := NewAdminAccountHandler(services.AdminAccountMaintenance)
	dashboardHandler := NewDashboardHandler(dashboardService, services.DashboardBusinessFollowUpRead)
	userHandler := NewUserHandler(userService)
	customerHandler := NewCustomerHandler(userService)
	productHandler := NewProductHandler(productService)
	productSupplierCostRecordHandler := NewProductSupplierCostRecordHandler(productSupplierCostRecordService)
	frameFitmentEntryHandler := NewFrameFitmentEntryHandler(frameFitmentEntryService)
	forkFitmentEntryHandler := NewForkFitmentEntryHandler(forkFitmentEntryService)
	fitmentAxleInterfaceStandardEvidenceService := service.NewFitmentAxleInterfaceStandardEvidenceService(
		frameFitmentEntryService,
		forkFitmentEntryService,
		deps.Repositories.FitmentFrameAxleInterfaceStandard,
		deps.Repositories.FitmentForkAxleInterfaceStandard,
		deps.Repositories.FitmentAxleInterfaceStandardEvidence,
	)
	fitmentAxleInterfaceStandardEvidenceHandler := NewFitmentAxleInterfaceStandardEvidenceHandler(fitmentAxleInterfaceStandardEvidenceService)
	bicycleAxleInterfaceStandardHandler := NewBicycleAxleInterfaceStandardHandler(services.BicycleAxleInterfaceStandard)
	productProfitabilityHandler := NewProductProfitabilityHandler(productProfitabilityService)
	productCategoryHandler := NewProductCategoryHandler(services.ProductCategory)
	productBrandHandler := NewProductBrandHandler(services.ProductBrand)
	productInformationTemplateHandler := NewProductInformationTemplateHandler(services.ProductInformationTemplate)
	productRidingUseCatalogHandler := NewProductRidingUseCatalogHandler(services.ProductRidingUse)
	customsClassificationHandler := NewCustomsClassificationHandler(services.CustomsClassification)
	spokeCatalogHandler := NewSpokeCatalogHandler(services.Spoke)
	quickBuyHandler := NewQuickBuyHandler(services.QuickBuy)
	selectionAssistantHandler := NewSelectionAssistantHandler(services.SelectionAssistant)
	selectionConfigurationKeyHandler := NewSelectionConfigurationKeyHandler(services.SelectionConfigurationKey)
	wheelsetFitQuestionnaireHandler := NewWheelsetFitQuestionnaireHandler(services.WheelsetFitQuestionnaire, services.Product)
	mediaHandler := NewMediaHandler(services.Media)
	mediaHandler.ConfigureAuditService(services.Audit)
	mediaImageDimensionsHandler := NewMediaImageDimensionsHandler(service.NewMediaImageDimensionEngine(services.Media))
	fontPreflightHandler := NewFontPreflightHandler(fontPreflightStorefrontOrigin(cfg), nil)
	contentLinkPreflightHandler := NewContentLinkPreflightHandler(services.PreflightContentLinks)
	orderHandler := NewOrderHandler(orderService)
	orderHandler.ConfigureAuditService(services.Audit)
	orderEvidenceHandler := NewOrderEvidenceHandler(services.OrderEvidenceAdmin)
	orderEvidenceHandler.ConfigureAttachmentService(services.OrderEvidenceAttachment)
	orderEvidenceHandler.ConfigureExportService(services.OrderEvidenceExport)
	orderEvidenceHandler.ConfigureAuditService(services.Audit)
	productQualityRequirementHandler := NewProductQualityRequirementHandler(services.ProductQualityRequirement)
	afterSalesHandler := NewAfterSalesHandler(afterSalesService)
	paymentHandler := NewPaymentHandler(paymentService, services.AdminSettings, services.PayPalDisputeInvoiceSellerProfile)
	paymentHandler.ConfigurePublicBaseURL(cfg.Server.BaseURL)
	paymentHandler.ConfigureAuditService(services.Audit)
	paymentRefundExecutionHandler := NewPaymentRefundExecutionHandler(paymentService)
	paymentRefundExecutionHandler.ConfigureAuditService(services.Audit)
	paymentRiskMonitoringHandler := NewPaymentRiskMonitoringHandler(services.PaymentRiskMonitoring)
	paymentRiskMonitoringHandler.ConfigureRiskConfiguration(
		cfg,
		services.PaymentThreeDS,
		services.PaymentProtection,
		deps.PaymentGatewayCircuitBreaker,
	)
	paymentRiskMonitoringHandler.ConfigureGatewayRuntimeReader(paymentHandler.RuntimeReadiness)
	paymentRiskMonitoringHandler.ConfigureAuditService(services.Audit)
	paymentProtectionHandler := NewPaymentProtectionHandler(services.PaymentProtection)
	paymentProtectionHandler.ConfigureAuditService(services.Audit)
	paymentRefundRecommendationHandler := NewPaymentRefundRecommendationHandler(services.PaymentRefundReview)
	paymentRefundRecommendationHandler.ConfigureAuditService(services.Audit)
	contentHandler := NewContentHandler(postService)
	customerDownloadDocumentHandler := NewCustomerDownloadDocumentHandler(services.CustomerDownloadDocument, services.Media)
	blogCategoryHandler := NewBlogCategoryHandler(services.BlogCategory)
	faqHandler := NewFAQHandler(services.FAQ, services.StorefrontRouteCatalog)
	galleryHandler := NewGalleryHandler(services.Gallery)
	subscriptionHandler := NewSubscriptionHandler(services.Subscription)
	ticketHandler := NewTicketHandler(services.Ticket, services.CustomerServiceContext, services.CustomerServiceAnalytics, services.CustomerServiceEvents, services.Media)
	ticketHandler.ConfigureCustomerServiceRetention(services.CustomerServiceRetention)
	ticketHandler.ConfigureAllowedOrigins(cfg.CORS.AllowedOrigins)
	ticketHandler.ConfigureCustomerServiceWebSocketLimiter(realtime.NewCustomerServiceWebSocketLimiter(
		deps.RedisClient,
		cfg.CustomerServiceRealtime.WebSocketMaxConnectionsPerIP,
		time.Duration(cfg.CustomerServiceRealtime.WebSocketConnectionLeaseSeconds)*time.Second,
	))
	autoReplyHandler := NewAutoReplyHandler(services.Ticket, services.FAQ)
	visitorProfileHandler := NewVisitorProfileHandler(services.VisitorProfile)
	visitorProfileHandler.ConfigureAuditService(services.Audit)
	visitorRiskHandler := NewVisitorRiskHandler(services.VisitorRisk)
	visitorRiskHandler.ConfigureAuditService(services.Audit)
	globalIPBlockHandler := NewGlobalIPBlockHandler(services.GlobalIPBlock)
	globalIPBlockHandler.ConfigureAuditService(services.Audit)
	marketingHandler := NewMarketingHandler(marketingService, services.LoyaltyProgram)
	settingsHandler := NewSettingsHandler(services.AdminSettings)
	emailProviderHandler := NewEmailProviderHandler(services.EmailProviders)
	notificationTemplateHandler := NewNotificationTemplateHandler(services.TransactionalNotificationTemplates)
	emailDeliveryRecordHandler := NewEmailDeliveryRecordHandler(services.EmailDeliveryRecords)
	refundCancellationPolicyHandler := NewRefundCancellationPolicyHandler(services.RefundCancellationPolicy)
	siteLogoHandler := NewSiteLogoHandler(services.SiteLogo)
	siteFaviconHandler := NewSiteFaviconHandler(services.SiteFavicon, services.AdminSettings)
	homeVisualTileHandler := NewHomeVisualTileHandler(services.HomeVisualTiles)
	websiteProfileHandler := NewWebsiteProfileHandler(services.WebsiteProfile)
	websiteNameHandler := NewWebsiteNameHandler(services.WebsiteName)
	seoHomeHandler := seoapi.NewHomeHandler(services.SEO)
	seoArticlesHandler := seoapi.NewArticlesHandler(services.SEOResources)
	seoProductsHandler := seoapi.NewProductsHandler(services.SEOResources)
	seoCategoriesHandler := seoapi.NewCategoriesHandler(services.SEOResources)
	urlRoutesHandler := urlapi.NewRoutesHandler(services.StorefrontRouteCatalog)
	urlSearchProfilesHandler := urlapi.NewSearchProfilesHandler(services.StorefrontURLSearchProfiles)
	urlRedirectsHandler := urlapi.NewRedirectsHandler(services.StorefrontRedirectRules)
	urlIssuesHandler := urlapi.NewIssuesHandler(services.StorefrontURLIssues, services.StorefrontRouteCatalog)
	seoHomeHandler.ConfigureAuditService(services.Audit)
	seoArticlesHandler.ConfigureAuditService(services.Audit)
	seoProductsHandler.ConfigureAuditService(services.Audit)
	seoCategoriesHandler.ConfigureAuditService(services.Audit)
	if services.GoogleIndexing != nil {
		services.GoogleIndexing.ConfigureRedisClient(deps.RedisClient)
	}
	seoProductsHandler.ConfigureGoogleIndexingService(services.GoogleIndexing)
	urlIssuesHandler.ConfigureAuditService(services.Audit)
	analyticsHandler := NewAnalyticsHandler(services.Analytics)
	commercialCrawlerHandler := NewCommercialCrawlerProtectionHandler(orderService)
	currencyPolicyHandler := NewCurrencyPolicyHandler(services.CurrencyPolicy)
	currencyPolicyHandler.ConfigureAuditService(services.Audit)
	currencyPolicyHandler.ConfigureProductService(services.Product)
	exchangeRateHandler := NewExchangeRateHandler(services.ExchangeRate)
	exchangeRateHandler.ConfigureAuditService(services.Audit)
	taxRateSourceSnapshotHandler := NewTaxRateSourceSnapshotHandler(services.TaxRateSourceSnapshot)
	taxRateSourceSnapshotHandler.ConfigureAuditService(services.Audit)
	taxRateRuleHandler := NewTaxRateRuleHandler(services.TaxRate)
	taxRateRuleHandler.ConfigureAuditService(services.Audit)
	storefrontMarketHandler := NewStorefrontMarketHandler(services.StorefrontMarket)
	storefrontMarketHandler.ConfigureAuditService(services.Audit)
	googleMerchantHandler := NewGoogleMerchantHandler(services.GoogleMerchant, cfg.GoogleMerchant.PostConnectURL)
	socialOAuthHandler := NewSocialOAuthHandler(services.SocialOAuth, cfg.SocialOAuth.PostConnectURL)
	publicChatAgentHandler := NewPublicChatAgentHandler(services.AdminPublicChat)
	customerServiceAvatarHandler := NewCustomerServiceAvatarHandler(services.CustomerServiceAvatar)
	auditHandler := NewAuditHandler(services.Audit)
	ugcShowcaseHandler := NewUGCShowcaseHandler(ugcShowcaseService)
	ugcShowcaseHandler.ConfigureAuditService(services.Audit)
	warrantyHandler := NewWarrantyHandler(warrantyService)
	shipmentRecordHandler := NewShipmentRecordHandler(services.ShipmentRecord, deps.Storage)
	shippingHandler := NewShippingHandler(services.Shipping)
	fpxHandler := NewFpxHandler(services.Shipping)
	yanwenCollectionHandler := NewYanwenCollectionHandler(services.YanwenPublishedCollection)
	fpxAPIHandler := NewFpxAPIHandler(services.FpxAPI)
	yanwenOverviewHandler := NewYanwenOverviewHandler(services.YanwenOperationsOverview)
	yanwenAPIConfigHandler := NewYanwenAPIConfigHandler(services.YanwenGatewayConfiguration)
	yanwenCatalogHandler := NewYanwenCatalogHandler(services.YanwenOfficialCatalog)
	yanwenWaybillHandler := NewYanwenWaybillHandler(services.YanwenWaybillOperations)
	yanwenTrackingHandler := NewYanwenTrackingHandler(services.YanwenTrackingOperations)
	yanwenTrackingAlertHandler := NewYanwenTrackingAlertHandler(services.YanwenTrackingAlerts)
	yanwenKoreaPersonalCustomsClearanceCodeHandler := NewYanwenKoreaPersonalCustomsClearanceCodeHandler(services.YanwenKoreaPCCCVerification)
	yanwenUnitedStatesAddressVerificationHandler := NewYanwenUnitedStatesAddressVerificationHandler(services.YanwenUSAddressVerification)
	liveDomainConfigurationReader := service.NewLiveDomainConfigurationReader(
		services.OpsConnector,
		service.NewReadOnlyServerCaddyRouteReaderFromEnvironment(),
	)
	opsLiveDomainConfigurationHandler := NewOpsLiveDomainConfigurationHandler(liveDomainConfigurationReader)
	opsConnectorHandler := NewOpsConnectorHandler(services.OpsConnector)
	opsConnectorHandler.ConfigureAuditService(services.Audit)
	opsConnectorHandler.ConfigureOAuthService(services.OpsConnectorOAuth)
	serviceCenterHandler := NewServiceCenterHandler(
		services.OpsConnector,
		services.OpsDomainBinding,
		opsConnectorHandler,
	)
	serviceCenterHandler.ConfigureOpsOverviewService(services.OpsOverview)
	serviceCenterHandler.ConfigureOpsNetworkSummaryService(services.OpsNetworkSummary)
	serviceCenterHandler.ConfigureGitHubRepositoryBindingService(services.OpsGitHubRepositoryBinding)
	serviceCenterHandler.ConfigureCloudflareCacheRulesService(
		service.NewCloudflareCacheRulesService(services.OpsConnector),
	)
	serviceCenterHandler.ConfigureLiveDomainConfigurationReader(liveDomainConfigurationReader)
	serviceCenterHandler.ConfigureAuditService(services.Audit)
	siteQualityHandler := NewSiteQualityHandler(services.LighthouseRunner, services.SiteQualityEngine)
	siteQualityHandler.ConfigureAuditService(services.Audit)
	opsLiveProductionVPSConfigurationHandler := NewOpsLiveProductionVPSConfigurationHandler(
		service.NewLiveProductionVPSConfigurationReader(services.OpsConnector),
	)
	opsProjectBindingHandler := NewOpsProjectBindingHandler(services.OpsProjectBinding)
	opsProjectBindingHandler.ConfigureAuditService(services.Audit)
	opsProjectBindingHandler.ConfigureSyncService(services.OpsHostingerSync)
	opsOverviewHandler := NewOpsOverviewHandler(services.OpsOverview)
	opsNetworkSummaryHandler := NewOpsNetworkSummaryHandler(services.OpsNetworkSummary)
	outboxReconciliationHandler := NewOutboxReconciliationHandler(services.Outbox)
	outboxReconciliationHandler.ConfigureAuditService(services.Audit)
	reviewModerationHandler := NewReviewModerationHandler(services.ReviewModeration)
	reviewModerationHandler.ConfigureAuditService(services.Audit)
	pageFeedbackHandler := NewPageFeedbackHandler(services.Feedback)
	pageFeedbackHandler.ConfigureAuditService(services.Audit)
	pageFeedbackHandler.ConfigureRedisClient(deps.RedisClient)
	workbenchFeedHandler := workbenchfeedapi.NewHandler(services.WorkbenchFeed)
	globalPartnershipInquiryAdminHandler := NewGlobalPartnershipInquiryAdminHandler(services.GlobalPartnershipInquiry)

	// 管理后台 API 路由组
	admin := r.Group("/api/admin")
	admin.Use(middleware.CSRFProtection(cfg.CORS.AllowedOrigins))
	registerPublicAdminRoutes(admin, authHandler, googleMerchantHandler, opsConnectorHandler, socialOAuthHandler)

	// 需要认证的路由
	authenticated := admin.Group("")
	authenticated.Use(middleware.AuthMiddleware(authService), middleware.RequireBackofficeAccess())

	storefrontGroup := authenticated.Group("/storefront")
	storefrontGroup.Use(middleware.RequirePermission(auth.PermSettingsView))
	{
		marketGroup := storefrontGroup.Group("/markets")
		{
			marketGroup.GET("", storefrontMarketHandler.ListMarkets)
			marketGroup.GET("/options", storefrontMarketHandler.GetOptions)
			marketGroup.GET("/:id", storefrontMarketHandler.GetMarket)
			marketGroup.POST("", middleware.RequirePermission(auth.PermSettingsEdit), storefrontMarketHandler.CreateMarket)
			marketGroup.PUT("/:id", middleware.RequirePermission(auth.PermSettingsEdit), storefrontMarketHandler.UpdateMarket)
			marketGroup.DELETE("/:id", middleware.RequirePermission(auth.PermSettingsEdit), storefrontMarketHandler.DeleteMarket)
		}
	}

	registerAuthenticatedCoreRoutes(authenticated, authHandler, dashboardHandler, userHandler, customerHandler)
	registerEmailProviderRoutes(authenticated, emailProviderHandler)
	registerNotificationTemplateRoutes(authenticated, notificationTemplateHandler)
	registerEmailDeliveryRecordRoutes(authenticated, emailDeliveryRecordHandler)
	registerProductRoutes(
		authenticated,
		productHandler,
		productSupplierCostRecordHandler,
		frameFitmentEntryHandler,
		forkFitmentEntryHandler,
		fitmentAxleInterfaceStandardEvidenceHandler,
		productProfitabilityHandler,
		productCategoryHandler,
		productBrandHandler,
		productInformationTemplateHandler,
		customsClassificationHandler,
		spokeCatalogHandler,
		quickBuyHandler,
		selectionAssistantHandler,
		selectionConfigurationKeyHandler,
		wheelsetFitQuestionnaireHandler,
	)
	registerProductRidingUseCatalogRoutes(authenticated, productRidingUseCatalogHandler)
	registerBicycleAxleInterfaceStandardRoutes(authenticated, bicycleAxleInterfaceStandardHandler)
	registerWorkbenchFeedRoutes(authenticated, workbenchFeedHandler)
	registerGlobalPartnershipInquiryRoutes(authenticated, globalPartnershipInquiryAdminHandler)
	registerIntegrationRoutes(authenticated, googleMerchantHandler, socialOAuthHandler)
	registerMediaAndPreflightRoutes(
		authenticated,
		mediaHandler,
		mediaImageDimensionsHandler,
		fontPreflightHandler,
		contentLinkPreflightHandler,
		siteQualityHandler,
	)
	registerCommerceRoutes(
		authenticated,
		orderHandler,
		afterSalesHandler,
		paymentHandler,
		paymentRefundExecutionHandler,
		paymentRiskMonitoringHandler,
		paymentProtectionHandler,
		paymentRefundRecommendationHandler,
		deps.RedisClient,
	)
	registerOrderEvidenceRoutes(authenticated, orderEvidenceHandler)
	registerProductQualityRequirementRoutes(authenticated, productQualityRequirementHandler)

	registerContentRoutes(
		authenticated,
		contentHandler,
		pageFeedbackHandler,
		homeVisualTileHandler,
		refundCancellationPolicyHandler,
		mediaHandler,
		reviewModerationHandler,
		faqHandler,
		galleryHandler,
		ugcShowcaseHandler,
		warrantyHandler,
		shipmentRecordHandler,
		subscriptionHandler,
		ticketHandler,
		autoReplyHandler,
		visitorProfileHandler,
		visitorRiskHandler,
		globalIPBlockHandler,
		blogCategoryHandler,
	)
	registerCustomerDownloadDocumentRoutes(authenticated, customerDownloadDocumentHandler)
	registerBusinessRoutes(
		authenticated,
		marketingHandler,
		exchangeRateHandler,
		seoHomeHandler,
		seoArticlesHandler,
		seoProductsHandler,
		seoCategoriesHandler,
		urlRoutesHandler,
		urlSearchProfilesHandler,
		urlRedirectsHandler,
		urlIssuesHandler,
		analyticsHandler,
		serviceCenterHandler,
		deps.RedisClient,
	)
	registerSystemRoutes(
		authenticated,
		settingsHandler,
		commercialCrawlerHandler,
		publicChatAgentHandler,
		customerServiceAvatarHandler,
		paymentHandler,
		currencyPolicyHandler,
		siteLogoHandler,
		exchangeRateHandler,
		taxRateRuleHandler,
		taxRateSourceSnapshotHandler,
		websiteProfileHandler,
		websiteNameHandler,
		shippingHandler,
		siteFaviconHandler,
	)
	registerLogisticsDomainRoutes(authenticated, fpxHandler, yanwenCollectionHandler)
	registerFpxAPIRoutes(authenticated, fpxAPIHandler)
	registerYanwenAPIConfigRoutes(authenticated, yanwenAPIConfigHandler)
	registerYanwenCatalogRoutes(authenticated, yanwenCatalogHandler)
	registerYanwenOverviewRoutes(authenticated, yanwenOverviewHandler)
	registerYanwenWaybillRoutes(authenticated, yanwenWaybillHandler)
	registerYanwenTrackingRoutes(authenticated, yanwenTrackingHandler)
	registerYanwenTrackingAlertRoutes(authenticated, yanwenTrackingAlertHandler)
	registerYanwenKoreaPersonalCustomsClearanceCodeRoutes(authenticated, yanwenKoreaPersonalCustomsClearanceCodeHandler)
	registerYanwenUnitedStatesAddressVerificationRoutes(authenticated, yanwenUnitedStatesAddressVerificationHandler)
	registerOperationsRoutes(
		authenticated,
		adminAccountHandler,
		opsOverviewHandler,
		opsNetworkSummaryHandler,
		outboxReconciliationHandler,
		opsLiveDomainConfigurationHandler,
		opsConnectorHandler,
		opsLiveProductionVPSConfigurationHandler,
		opsProjectBindingHandler,
		auditHandler,
	)
}

func fontPreflightStorefrontOrigin(cfg *config.Config) string {
	if origin := strings.TrimRight(strings.TrimSpace(os.Getenv("STOREFRONT_INTERNAL_ORIGIN")), "/"); origin != "" {
		return origin
	}

	// Local development may run the API on the host while Nuxt listens on 20240.
	// Containerized development supplies the service origin explicitly.
	if cfg == nil || !strings.EqualFold(strings.TrimSpace(cfg.Server.Mode), gin.ReleaseMode) {
		if origin := strings.TrimRight(strings.TrimSpace(os.Getenv("STOREFRONT_BASE_URL")), "/"); origin != "" {
			return origin
		}
		return "http://localhost:20240"
	}

	// Production must use an internal storefront origin. The public edge
	// intentionally returns 404 for /_internal/*.
	return ""
}
