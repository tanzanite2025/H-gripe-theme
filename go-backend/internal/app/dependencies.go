package app

import (
	"os"
	"strings"

	"commerce-platform/internal/pkg/antibot"
	"commerce-platform/internal/pkg/antifraud"
	"commerce-platform/internal/pkg/cache"
	"commerce-platform/internal/pkg/cardtesting"
	"commerce-platform/internal/pkg/config"
	"commerce-platform/internal/pkg/email"
	"commerce-platform/internal/pkg/orderabuse"
	"commerce-platform/internal/pkg/storage"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"
	"commerce-platform/internal/workbenchfeed"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Dependencies struct {
	Repositories                 Repositories
	Services                     Services
	Storage                      storage.StorageService
	EmailService                 email.EmailService
	SiteLogoStorage              storage.StorageService
	AntiBot                      *antibot.Service
	AntiFraud                    *antifraud.Service
	CardBINLimiter               *cardtesting.Service
	PaymentGatewayCircuitBreaker *service.PaymentGatewayCircuitBreakerService
	OrderAbuse                   *orderabuse.Service
	RedisClient                  redis.UniversalClient
	CustomerServiceRealtimeRelay *service.CustomerServiceRealtimeRelay
}

const defaultDevStorefrontOrigin = "http://localhost:20240"

type Repositories struct {
	User                                 *repository.UserRepository
	Post                                 *repository.PostRepository
	BlogCategory                         *repository.BlogCategoryRepository
	StorefrontRouteCatalog               *repository.StorefrontRouteCatalogRepository
	StorefrontURLSearchProfiles          *repository.StorefrontURLSearchProfileRepository
	StorefrontRedirectRules              *repository.StorefrontRedirectRuleRepository
	StorefrontURLIssues                  *repository.StorefrontURLIssueRepository
	PreflightContentLinks                *repository.PreflightContentLinkRepository
	SiteQualityTargets                   *repository.SiteQualityTargetRepository
	SiteQualityJobs                      *repository.SiteQualityJobRepository
	SiteQualityRuns                      *repository.SiteQualityRunRepository
	SiteQualityFindings                  *repository.SiteQualityFindingRepository
	HotDataArchive                       *repository.HotDataArchiveRepository
	Product                              *repository.ProductRepository
	ProductRidingUse                     *repository.ProductRidingUseRepository
	ProductSupplierCostRecord            *repository.ProductSupplierCostRecordRepository
	FrameFitmentEntry                    *repository.FrameFitmentEntryRepository
	ForkFitmentEntry                     *repository.ForkFitmentEntryRepository
	FitmentFrameAxleInterfaceStandard    *repository.FitmentFrameAxleInterfaceStandardRepository
	FitmentForkAxleInterfaceStandard     *repository.FitmentForkAxleInterfaceStandardRepository
	FitmentAxleInterfaceStandardEvidence *repository.FitmentAxleInterfaceStandardEvidenceRepository
	BicycleAxleInterfaceStandard         *repository.BicycleAxleInterfaceStandardRepository
	ProductSupplierCostCatalog           *repository.ProductSupplierCostCatalogRepository
	ProductProfitCalculation             *repository.ProductProfitCalculationRepository
	ProductCategory                      *repository.ProductCategoryRepository
	ProductBrand                         *repository.ProductBrandRepository
	ProductInformationTemplate           *repository.ProductInformationTemplateRepository
	CustomsClassification                *repository.CustomsClassificationRepository
	Cart                                 *repository.CartRepository
	Setting                              *repository.SettingRepository
	FAQ                                  *repository.FAQRepository
	Order                                *repository.OrderRepository
	AfterSales                           *repository.AfterSalesCaseRepository
	Warranty                             *repository.WarrantyRepository
	AfterSalesRefundReview               *repository.AfterSalesRefundReviewRepository
	OrderIdempotency                     *repository.OrderIdempotencyRepository
	OrderPolicyDisclosure                *repository.OrderPolicyDisclosureRepository
	OrderAttribution                     *repository.OrderAttributionRepository
	ProductQualityRequirement            *repository.ProductQualityRequirementRepository
	OrderEvidenceSnapshot                *repository.OrderEvidenceSnapshotRepository
	OrderEvidence                        *repository.OrderEvidenceRepository
	OrderEvidenceSubmission              *repository.OrderEvidenceSubmissionSnapshotRepository
	OrderEvidenceExport                  *repository.OrderEvidenceExportSnapshotRepository
	Payment                              *repository.PaymentRepository
	TaxRate                              *repository.TaxRateRepository
	PaymentOperationIdempotency          *repository.PaymentOperationIdempotencyRepository
	PaymentRisk                          *repository.PaymentRiskRepository
	PaymentProtection                    *repository.PaymentProtectionRepository
	PaymentRefundReview                  *repository.PaymentRefundRecommendationRepository
	PaymentRefundExec                    *repository.PaymentRefundExecutionRepository
	PaymentRefundIdempotency             *repository.PaymentRefundIdempotencyRepository
	TaxRateSourceSnapshot                *repository.TaxRateSourceSnapshotRepository
	ExchangeRate                         *repository.ExchangeRateRepository
	Shipping                             *repository.ShippingRepository
	FpxAPIConfig                         *repository.FpxAPIConfigRepository
	YanwenAPIConfig                      *repository.YanwenAPIConfigRepository
	YanwenPublishedChannel               *repository.YanwenPublishedChannelRepository
	YanwenProductCatalog                 *repository.YanwenProductCatalogRepository
	YanwenCountryCatalog                 *repository.YanwenCountryCatalogRepository
	YanwenWarehouseCatalog               *repository.YanwenWarehouseCatalogRepository
	YanwenWaybill                        *repository.YanwenWaybillRepository
	YanwenTrackingSnapshot               *repository.YanwenTrackingSnapshotRepository
	Coupon                               *repository.CouponRepository
	Loyalty                              *repository.LoyaltyRepository
	LoyaltyProgram                       *repository.LoyaltyProgramRepository
	Referral                             *repository.ReferralRepository
	ReferralProgram                      *repository.ReferralProgramRepository
	Review                               *repository.ReviewRepository
	Ticket                               *repository.TicketRepository
	GlobalPartnershipInquiry             *repository.GlobalPartnershipInquiryRepository
	CustomerServiceRetentionPolicy       *repository.CustomerServiceRetentionPolicyRepository
	Gallery                              *repository.GalleryRepository
	Media                                *repository.MediaRepository
	SiteLogo                             *repository.SiteLogoRepository
	SiteFavicon                          *repository.SiteFaviconRepository
	MediaDerivativePresets               *repository.MediaDerivativePresetRepository
	MediaDerivativeRebuildJobs           *repository.MediaDerivativeRebuildJobRepository
	StorefrontMarket                     *repository.StorefrontMarketRepository
	OpsDomainBinding                     *repository.OpsDomainBindingRepository
	OpsConnector                         *repository.OpsConnectorRepository
	OpsConnectorOAuth                    *repository.OpsConnectorOAuthRepository
	OpsGitHubRepositoryBinding           *repository.OpsGitHubRepositoryBindingRepository
	OpsVPSBinding                        *repository.OpsVPSBindingRepository
	OpsProjectBinding                    *repository.OpsProjectBindingRepository
	OpsNetworkRule                       *repository.OpsNetworkRuleRepository
	GlobalIPBlockRule                    *repository.GlobalIPBlockRuleRepository
	GoogleMerchant                       *repository.GoogleMerchantRepository
	SocialOAuth                          *repository.SocialOAuthRepository
	ShipmentRecord                       *repository.ShipmentRecordRepository
	Audit                                *repository.AuditRepository
	UGCShowcase                          *repository.UGCShowcaseRepository
	HomeVisualTiles                      *repository.HomeVisualTileRepository
	Wishlist                             *repository.WishlistRepository
	Feedback                             *repository.FeedbackRepository
	SuggestionFeedback                   *repository.SuggestionFeedbackRepository
	Spoke                                *repository.SpokeRepository
	QuickBuy                             *repository.QuickBuyRepository
	SelectionAssistant                   *repository.SelectionAssistantRepository
	SelectionConfigurationKey            *repository.SelectionConfigurationKeyRepository
	WheelsetFitQuestionnaire             *repository.WheelsetFitQuestionnaireRepository
	Subscription                         *repository.SubscriptionRepository
	EmailChallenge                       *repository.EmailChallengeRepository
	NotificationTemplates                *repository.NotificationTemplateRepository
	EmailProviders                       *repository.EmailProviderRepository
	EmailDeliveryRecords                 *repository.EmailDeliveryRecordRepository
	VisitorProfile                       *repository.VisitorProfileRepository
	RecommendationEvent                  *repository.RecommendationEventRepository
	VisitorRiskFact                      *repository.VisitorRiskFactRepository
	Outbox                               *repository.OutboxRepository

	DashboardOutboxBusinessFollowUpRead           *repository.DashboardOutboxBusinessFollowUpReadRepository
	DashboardBusinessFollowUpBusinessIdentityRead *repository.DashboardBusinessFollowUpBusinessIdentityReadRepository
}

type Services struct {
	Auth                               *service.AuthService
	AdminAccountMaintenance            *service.AdminAccountMaintenanceService
	Post                               *service.PostService
	BlogCategory                       *service.BlogCategoryService
	Product                            *service.ProductService
	ProductRidingUse                   *service.ProductRidingUseCatalogService
	ProductSupplierCostRecord          *service.ProductSupplierCostRecordService
	FrameFitmentEntry                  *service.FrameFitmentEntryService
	ForkFitmentEntry                   *service.ForkFitmentEntryService
	BicycleAxleInterfaceStandard       *service.BicycleAxleInterfaceStandardService
	ProductProfitability               *service.ProductProfitabilityService
	ProductCategory                    *service.ProductCategoryService
	ProductBrand                       *service.ProductBrandService
	ProductInformationTemplate         *service.ProductInformationTemplateService
	CustomsClassification              *service.CustomsClassificationService
	ProductQualityRequirement          *service.ProductQualityRequirementService
	Cart                               *service.CartService
	Setting                            *service.SettingService
	WebsiteProfile                     *service.WebsiteProfileService
	WebsiteName                        *service.WebsiteNameService
	RefundCancellationPolicy           *service.RefundCancellationPolicyService
	PayPalDisputeInvoiceSellerProfile  *service.PayPalDisputeInvoiceSellerProfileService
	AdminSettings                      *service.AdminSettingsService
	SEO                                *service.SEOService
	SEOResources                       *service.SEOResourceService
	GoogleIndexing                     *service.GoogleIndexingService
	Analytics                          *service.AnalyticsService
	AdminPublicChat                    *service.AdminPublicChatAgentService
	CustomerServiceAvatar              *service.CustomerServiceAvatarService
	FAQ                                *service.FAQService
	Gallery                            *service.GalleryService
	Media                              *service.MediaService
	SiteLogo                           *service.SiteLogoService
	SiteFavicon                        *service.SiteFaviconService
	Warranty                           *service.WarrantyService
	ShipmentRecord                     *service.ShipmentRecordService
	Checkout                           *service.CheckoutService
	Order                              *service.OrderService
	OrderEvidenceSnapshot              *service.OrderEvidenceSnapshotService
	OrderEvidence                      *service.OrderEvidenceService
	OrderEvidenceAdmin                 *service.OrderEvidenceAdminService
	OrderEvidenceAttachment            *service.OrderEvidenceAttachmentService
	OrderEvidenceExport                *service.OrderEvidenceExportSnapshotService
	AfterSales                         *service.AfterSalesService
	Payment                            *service.PaymentService
	TaxRate                            *service.TaxRateService
	Marketing                          *service.MarketingService
	LoyaltyProgram                     *service.LoyaltyProgramService
	Referral                           *service.ReferralService
	Review                             *service.ReviewService
	ReviewModeration                   *service.ReviewModerationService
	Ticket                             *service.TicketService
	GlobalPartnershipInquiry           *service.GlobalPartnershipInquiryService
	CustomerServiceContext             *service.CustomerServiceContextService
	CustomerServiceRetention           *service.CustomerServiceRetentionService
	CustomerServiceAnalytics           *service.CustomerServiceAnalyticsService
	CustomerServiceEvents              *service.CustomerServiceEventHub
	Subscription                       *service.SubscriptionService
	Sitemap                            *service.SitemapService
	StorefrontRouteCatalog             *service.StorefrontRouteCatalogService
	StorefrontURLSearchProfiles        *service.StorefrontURLSearchProfileService
	StorefrontRedirectRules            *service.StorefrontRedirectRuleService
	StorefrontURLIssues                *service.StorefrontURLIssueService
	PreflightContentLinks              *service.PreflightContentLinkService
	LighthouseRunner                   *service.LighthouseRunnerService
	SiteQualityEngine                  *service.SiteQualityEngineService
	HotDataArchive                     *service.HotDataArchiveService
	UGCShowcase                        *service.UGCShowcaseService
	Wishlist                           *service.WishlistService
	Feedback                           *service.FeedbackService
	SuggestionFeedback                 *service.SuggestionFeedbackService
	User                               *service.UserService
	Dashboard                          *service.DashboardService
	DashboardBusinessFollowUpRead      *service.DashboardBusinessFollowUpReadService
	Audit                              *service.AuditService
	Shipping                           *service.ShippingService
	FpxAPI                             *service.FpxAPIService
	YanwenGatewayConfiguration         *service.YanwenGatewayConfigurationService
	YanwenOfficialCatalog              *service.YanwenOfficialCatalogService
	YanwenWaybillOperations            *service.YanwenWaybillOperationsService
	YanwenTrackingOperations           *service.YanwenTrackingOperationsService
	YanwenOperationsOverview           *service.YanwenOperationsOverviewService
	YanwenPublishedCollection          *service.YanwenPublishedCollectionService
	YanwenKoreaPCCCVerification        *service.YanwenKoreaPersonalCustomsClearanceCodeService
	YanwenUSAddressVerification        *service.YanwenUnitedStatesAddressVerificationService
	YanwenTrackingPolling              *service.YanwenTrackingPollingService
	YanwenTrackingAlerts               *service.YanwenTrackingAlertService
	Spoke                              *service.SpokeService
	WheelsetLacing                     *service.WheelsetLacingService
	QuickBuy                           *service.QuickBuyService
	SelectionAssistant                 *service.SelectionAssistantService
	SelectionConfigurationKey          *service.SelectionConfigurationKeyService
	WheelsetFitQuestionnaire           *service.WheelsetFitQuestionnaireService
	VisitorProfile                     *service.VisitorProfileService
	GlobalIPBlock                      *service.GlobalIPBlockService
	BehaviorEvents                     *service.BehaviorEventService
	Recommendations                    *service.RecommendationService
	VisitorRisk                        *service.VisitorRiskService
	PaymentRiskMonitoring              *service.PaymentRiskMonitoringService
	PaymentProtection                  *service.PaymentProtectionService
	PaymentRefundReview                *service.PaymentRefundRecommendationService
	PaymentThreeDS                     *service.PaymentThreeDSPolicyService
	Outbox                             *service.OutboxService
	TransactionalNotificationTemplates *service.TransactionalNotificationTemplateService
	EmailDeliveryRecords               *service.TransactionalNotificationDeliveryRecordService
	EmailProviders                     *service.EmailProviderService
	CurrencyPolicy                     *service.CurrencyPolicyService
	ExchangeRate                       *service.ExchangeRateService
	TaxRateSourceSnapshot              *service.TaxRateSourceSnapshotService
	StorefrontMarket                   *service.StorefrontMarketService
	OpsDomainBinding                   *service.OpsDomainBindingService
	OpsDomainDiff                      *service.OpsDomainDiffService
	OpsDomainPreview                   *service.OpsDomainPreviewService
	OpsDomainSync                      *service.OpsDomainSyncService
	OpsConnector                       *service.OpsConnectorService
	OpsConnectorOAuth                  *service.OpsConnectorOAuthService
	OpsGitHubRepositoryBinding         *service.GitHubRepositoryBindingStatusService
	OpsVPSBinding                      *service.OpsVPSBindingService
	OpsProjectBinding                  *service.OpsProjectBindingService
	OpsNetworkSummary                  *service.OpsNetworkSummaryService
	OpsHostingerSync                   *service.OpsHostingerSyncService
	OpsCloudflareCachePurge            *service.OpsCloudflareCachePurgeService
	OpsOverview                        *service.OpsOverviewService
	StorefrontContext                  *service.StorefrontContextService
	GoogleMerchant                     *service.GoogleMerchantService
	SocialOAuth                        *service.SocialOAuthService
	UGCShowcaseUploadProtection        *service.UGCShowcaseUploadProtectionService
	UGCShowcaseUploadEligibility       *service.UGCShowcaseUploadEligibilityService
	PublicUploadAccess                 *service.PublicUploadAccessService
	HomeVisualTiles                    *service.HomeVisualTileService
	WorkbenchFeed                      *workbenchfeed.Service
}

func NewDependencies(db *gorm.DB, redisCache *cache.RedisCache, cfg *config.Config) (*Dependencies, error) {
	repos, err := newDependencyRepositories(db)
	if err != nil {
		return nil, err
	}
	support, err := newDependencySupport(db, redisCache, cfg, repos)
	if err != nil {
		return nil, err
	}
	services, customerServiceRealtimeRelay, err := newDependencyServices(db, redisCache, cfg, repos, support)
	if err != nil {
		return nil, err
	}

	return &Dependencies{
		Repositories:                 repos,
		Services:                     services,
		Storage:                      support.StorageSvc,
		EmailService:                 support.EmailSvc,
		SiteLogoStorage:              support.SiteLogoStorageSvc,
		AntiBot:                      support.AntiBotService,
		AntiFraud:                    support.AntiFraudService,
		CardBINLimiter:               support.CardBINLimiter,
		PaymentGatewayCircuitBreaker: support.PaymentGatewayCircuitBreaker,
		OrderAbuse:                   support.OrderAbuseService,
		RedisClient:                  redisCache.Client(),
		CustomerServiceRealtimeRelay: customerServiceRealtimeRelay,
	}, nil
}

func envBoolDefault(key string, fallback bool) bool {
	value, configured := os.LookupEnv(key)
	if !configured || strings.TrimSpace(value) == "" {
		return fallback
	}
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "y", "on", "enabled":
		return true
	case "0", "false", "no", "n", "off", "disabled":
		return false
	default:
		return fallback
	}
}
