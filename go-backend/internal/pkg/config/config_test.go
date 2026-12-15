package config

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestCookieSecureAutoDisablesForLocalHTTP(t *testing.T) {
	cookie := CookieConfig{Secure: "auto"}
	server := ServerConfig{Mode: "debug", BaseURL: "http://localhost:9200"}

	if cookie.SecureEnabled(server) {
		t.Fatal("local HTTP debug server should not force Secure cookies")
	}
}

func TestCookieSecureAutoEnablesForRelease(t *testing.T) {
	cookie := CookieConfig{Secure: "auto"}
	server := ServerConfig{Mode: "release", BaseURL: "http://127.0.0.1:9200"}

	if !cookie.SecureEnabled(server) {
		t.Fatal("release server must force Secure cookies")
	}
}

func TestCookieSecureAutoEnablesForHTTPSBaseURL(t *testing.T) {
	cookie := CookieConfig{Secure: "auto"}
	server := ServerConfig{Mode: "debug", BaseURL: "https://api.example.com"}

	if !cookie.SecureEnabled(server) {
		t.Fatal("HTTPS base URL must force Secure cookies")
	}
}

func TestCookieSameSiteDefaultsToLax(t *testing.T) {
	cookie := CookieConfig{}

	if got := cookie.SameSiteMode(); got != http.SameSiteLaxMode {
		t.Fatalf("SameSite = %v, want %v", got, http.SameSiteLaxMode)
	}
}

func TestValidateConfigRejectsSameSiteNoneWithoutSecure(t *testing.T) {
	cfg := validTestConfig()
	cfg.Cookie = CookieConfig{Secure: "never", SameSite: "none"}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject SameSite=None without Secure cookies")
	}
}

func TestValidateConfigRejectsInvalidCookieSecureMode(t *testing.T) {
	cfg := validTestConfig()
	cfg.Cookie = CookieConfig{Secure: "maybe", SameSite: "lax"}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject invalid cookie.secure values")
	}
}

func TestValidateConfigRejectsShortJWTSecretInRelease(t *testing.T) {
	cfg := validTestConfig()
	cfg.Server.Mode = "release"
	cfg.JWT.Secret = "short-secret"

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject short JWT secrets in release mode")
	}
}

func TestValidateConfigAllowsShortJWTSecretInDebug(t *testing.T) {
	cfg := validTestConfig()
	cfg.Server.Mode = "debug"
	cfg.JWT.Secret = "short-secret"

	if err := validateConfig(cfg); err != nil {
		t.Fatalf("validateConfig should allow short JWT secrets outside release mode: %v", err)
	}
}

func TestValidateConfigRejectsNegativeHoneypotTimingTTL(t *testing.T) {
	cfg := validTestConfig()
	cfg.AntiAbuse.HoneypotTimingTTLSeconds = -1

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject a negative honeypot timing TTL")
	}
}

func TestValidateConfigRejectsShortHoneypotTimingSecretInRelease(t *testing.T) {
	cfg := validReleaseConfig()
	cfg.AntiAbuse.HoneypotTimingSecret = "short-secret"

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject a short dedicated honeypot timing secret in release mode")
	}
}

func TestValidateConfigRejectsInvalidPaymentExpirationConfig(t *testing.T) {
	cfg := validTestConfig()
	cfg.Worker.PaymentExpirationEnabled = true
	cfg.Worker.PaymentExpirationIntervalSeconds = 900
	cfg.Worker.PaymentPendingTTLSeconds = 0
	cfg.Worker.PaymentExpirationBatchLimit = 100

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject invalid payment expiration config")
	}
}

func TestValidateConfigRejectsNonPositiveVisitorProfileIPAddressRetentionWhenCleanupEnabled(t *testing.T) {
	cfg := validTestConfig()
	cfg.Worker.VisitorProfileCleanupEnabled = true
	cfg.Worker.VisitorProfileCleanupIntervalSeconds = 86400
	cfg.Worker.VisitorProfileIPAddressRetentionDays = 0

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject a non-positive visitor profile IP address retention period")
	}
}

func TestValidateConfigAllowsCustomerServiceRetentionDaysOverride(t *testing.T) {
	cfg := validTestConfig()
	cfg.Worker.CustomerServiceRetentionEnabled = true
	cfg.Worker.CustomerServiceRetentionIntervalSeconds = 86400
	cfg.Worker.CustomerServiceRetentionMinimumMonths = 24
	cfg.Worker.CustomerServiceRetentionMinimumDays = 730
	cfg.Worker.CustomerServiceRetentionRecoveryWindowDays = 30
	cfg.Worker.CustomerServiceRetentionBatchLimit = 100

	if err := validateConfig(cfg); err != nil {
		t.Fatalf("validateConfig should allow days to override the month default: %v", err)
	}
}

func TestValidateConfigRejectsInvalidCustomerServiceRetentionWorker(t *testing.T) {
	cfg := validTestConfig()
	cfg.Worker.CustomerServiceRetentionEnabled = true
	cfg.Worker.CustomerServiceRetentionIntervalSeconds = 0
	cfg.Worker.CustomerServiceRetentionMinimumMonths = 24
	cfg.Worker.CustomerServiceRetentionRecoveryWindowDays = 30
	cfg.Worker.CustomerServiceRetentionBatchLimit = 100

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject a non-positive customer-service retention interval")
	}
}

func TestValidateConfigRejectsInvalidOutboundHTTPResilienceConfig(t *testing.T) {
	cfg := validTestConfig()
	cfg.OutboundHTTPResilience = OutboundHTTPResilienceConfig{
		Enabled:                 true,
		RetryMaxAttempts:        3,
		RetryBaseDelayMillis:    500,
		RetryMaxDelayMillis:     250,
		RetryJitterMillis:       100,
		FailureThreshold:        4,
		FailureWindowSeconds:    60,
		OpenDurationSeconds:     30,
		HalfOpenProbeTimeoutSec: 30,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject a retry base delay above the maximum delay")
	}
}

func TestValidateConfigIgnoresLegacyGoogleIndexingWithoutCredentials(t *testing.T) {
	cfg := validTestConfig()
	cfg.GoogleIndexing = GoogleIndexingConfig{
		Enabled: true,
	}

	if err := validateConfig(cfg); err != nil {
		t.Fatalf("validateConfig should ignore legacy Google Indexing settings: %v", err)
	}
}

func TestValidateConfigIgnoresLegacyGoogleIndexingCredentialSources(t *testing.T) {
	cfg := validTestConfig()
	cfg.GoogleIndexing = GoogleIndexingConfig{
		ServiceAccountJSON: "json",
		ServiceAccountFile: "service-account.json",
	}

	if err := validateConfig(cfg); err != nil {
		t.Fatalf("validateConfig should ignore legacy Google Indexing settings: %v", err)
	}
}

func TestValidateConfigRejectsPaymentProbeLeaseShorterThanProviderBudget(t *testing.T) {
	cfg := validTestConfig()
	cfg.PaymentGatewayCircuitBreaker = PaymentGatewayCircuitBreakerConfig{
		Enabled:                 true,
		WindowSeconds:           60,
		FailureRateThreshold:    0.15,
		MinimumSampleCount:      20,
		OpenDurationSeconds:     30,
		HalfOpenProbeTimeoutSec: MinimumPaymentGatewayHalfOpenProbeTimeoutSeconds - 1,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatalf("validateConfig should reject a payment half-open probe lease shorter than %d seconds", MinimumPaymentGatewayHalfOpenProbeTimeoutSeconds)
	}
}

func TestValidateConfigRejectsOutboundProbeLeaseShorterThanHTTPBudget(t *testing.T) {
	cfg := validTestConfig()
	cfg.OutboundHTTPResilience = OutboundHTTPResilienceConfig{
		Enabled:                 true,
		RetryMaxAttempts:        3,
		RetryBaseDelayMillis:    250,
		RetryMaxDelayMillis:     3000,
		RetryJitterMillis:       250,
		FailureThreshold:        4,
		FailureWindowSeconds:    60,
		OpenDurationSeconds:     30,
		HalfOpenProbeTimeoutSec: MinimumOutboundHTTPHalfOpenProbeTimeoutSeconds - 1,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatalf("validateConfig should reject an outbound half-open probe lease shorter than %d seconds", MinimumOutboundHTTPHalfOpenProbeTimeoutSeconds)
	}
}

func TestValidateConfigAllowsRedisSentinel(t *testing.T) {
	cfg := validTestConfig()
	cfg.Redis = RedisConfig{
		Mode:       "sentinel",
		Addrs:      []string{"redis-sentinel-1:26379", "redis-sentinel-2:26379"},
		MasterName: "mymaster",
		DB:         0,
		PoolSize:   20,
	}

	if err := validateConfig(cfg); err != nil {
		t.Fatalf("validateConfig should allow Redis Sentinel: %v", err)
	}
}

func TestValidateConfigRejectsRedisClusterUntilScriptsAreHashTagged(t *testing.T) {
	cfg := validTestConfig()
	cfg.Redis = RedisConfig{
		Mode:     "cluster",
		Addrs:    []string{"redis-cluster:6379"},
		DB:       0,
		PoolSize: 20,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject Redis Cluster until every multi-key script is cluster-safe")
	}
}

func TestValidateConfigRejectsInvalidPaymentRiskMonitoringSchedule(t *testing.T) {
	cfg := validTestConfig()
	cfg.Worker.PaymentRiskMonitoringEnabled = true
	cfg.Worker.PaymentRiskMonitoringIntervalSeconds = 0

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject an invalid payment risk monitoring schedule")
	}
}

func TestValidateConfigRejectsInvalidSiteQualityWorkerPollInterval(t *testing.T) {
	cfg := validTestConfig()
	cfg.Worker.SiteQualityEnabled = true
	cfg.Worker.SiteQualityDispatchIntervalSeconds = 0

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject an invalid site quality schedule")
	}
}

func TestValidateConfigRequiresInternalRunnerForEnabledQualityWorker(t *testing.T) {
	cfg := validTestConfig()
	cfg.Worker = validSiteQualityWorkerConfig()

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should require an internal Site Quality runner when monitoring is enabled")
	}

	cfg.SiteQuality = validSiteQualityRunnerConfig(
		"http://site-quality-runner:8080",
		"01234567890123456789012345678901",
	)
	if err := validateConfig(cfg); err != nil {
		t.Fatalf("validateConfig should allow enabled quality monitoring with an internal runner: %v", err)
	}
}

func TestValidateConfigAllowsSiteQualityRunnerAccuracyControls(t *testing.T) {
	cfg := validTestConfig()
	cfg.Worker = validSiteQualityWorkerConfig()
	cfg.SiteQuality = validSiteQualityRunnerConfig(
		"http://site-quality-runner:8080",
		"01234567890123456789012345678901",
	)
	cfg.SiteQuality.RunnerTimeoutSeconds = 180
	cfg.SiteQuality.ThrottlingMethod = "devtools"
	cfg.SiteQuality.LighthouseRunCount = 3
	cfg.SiteQuality.RenderWaitSelector = "#custom-wheelset-builder"
	cfg.SiteQuality.RenderWaitTimeoutMilliseconds = 12000
	cfg.SiteQuality.HeadingSettleMilliseconds = 5500
	cfg.SiteQuality.StructuredDataSettleMilliseconds = 6000
	cfg.SiteQuality.InteractionProbes = `[{"selector":"#buy-button","action":"click"}]`

	if err := validateConfig(cfg); err != nil {
		t.Fatalf("validateConfig should allow bounded Site Quality runner accuracy controls: %v", err)
	}
}

func TestValidateConfigRejectsMalformedSiteQualityInteractionProbes(t *testing.T) {
	for name, value := range map[string]string{
		"selector": "#buy-button",
		"object":   `{"selector":"#buy-button"}`,
		"null":     "null",
	} {
		t.Run(name, func(t *testing.T) {
			cfg := validTestConfig()
			cfg.Worker = validSiteQualityWorkerConfig()
			cfg.SiteQuality = validSiteQualityRunnerConfig(
				"http://site-quality-runner:8080",
				"01234567890123456789012345678901",
			)
			cfg.SiteQuality.InteractionProbes = value

			if err := validateConfig(cfg); err == nil {
				t.Fatal("validateConfig should reject malformed Site Quality interaction probes")
			}
		})
	}
}

func TestValidateConfigRejectsInvalidSiteQualityRunnerAccuracyControls(t *testing.T) {
	for name, mutate := range map[string]func(*Config){
		"throttling": func(cfg *Config) { cfg.SiteQuality.ThrottlingMethod = "magic" },
		"run count":  func(cfg *Config) { cfg.SiteQuality.LighthouseRunCount = 6 },
		"wait":       func(cfg *Config) { cfg.SiteQuality.RenderWaitTimeoutMilliseconds = 30000 },
	} {
		t.Run(name, func(t *testing.T) {
			cfg := validTestConfig()
			cfg.Worker = validSiteQualityWorkerConfig()
			cfg.SiteQuality = validSiteQualityRunnerConfig(
				"http://site-quality-runner:8080",
				"01234567890123456789012345678901",
			)
			mutate(cfg)

			if err := validateConfig(cfg); err == nil {
				t.Fatal("validateConfig should reject invalid Site Quality runner accuracy controls")
			}
		})
	}
}

func TestValidateConfigRejectsDefaultSiteQualityRunnerTokenInRelease(t *testing.T) {
	for _, token := range []string{
		"dev-site-quality-runner-token-0123456789",
		"CHANGE_ME_SITE_QUALITY_RUNNER_TOKEN",
	} {
		t.Run(token, func(t *testing.T) {
			cfg := validReleaseConfig()
			cfg.Worker = validSiteQualityWorkerConfig()
			cfg.SiteQuality = validSiteQualityRunnerConfig("http://site-quality-runner:8080", token)

			if err := validateConfig(cfg); err == nil {
				t.Fatalf("validateConfig should reject default Site Quality runner token %q in release mode", token)
			}
		})
	}
}

func TestValidateConfigAllowsStrongSiteQualityRunnerTokenInRelease(t *testing.T) {
	cfg := validReleaseConfig()
	cfg.Worker = validSiteQualityWorkerConfig()
	cfg.SiteQuality = validSiteQualityRunnerConfig(
		"http://site-quality-runner:8080",
		"production-site-quality-runner-token-2026-rotation-a",
	)

	if err := validateConfig(cfg); err != nil {
		t.Fatalf("validateConfig should allow a non-default Site Quality runner token in release mode: %v", err)
	}
}

func TestValidateConfigRejectsReleaseRunnerURLWithoutToken(t *testing.T) {
	cfg := validReleaseConfig()
	cfg.SiteQuality = validSiteQualityRunnerConfig("http://site-quality-runner:8080", "")

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject a release Site Quality runner URL without a token")
	}
}

func TestValidateConfigRejectsOrderAbuseWithoutIdentityLimit(t *testing.T) {
	cfg := validTestConfig()
	cfg.OrderAbuse = OrderAbuseConfig{
		Enabled:                  true,
		OrderCreateWindowSeconds: 600,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject enabled order abuse protection without an identity limit")
	}
}

func TestValidateConfigRejectsInvalidQuickBuyRateLimitConfig(t *testing.T) {
	cfg := validTestConfig()
	cfg.QuickBuyRateLimit = QuickBuyRateLimitConfig{
		Enabled:                  true,
		IPRequestsPerMinute:      120,
		IPBurst:                  0,
		SessionRequestsPerMinute: 60,
		SessionBurst:             20,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject invalid Quick Buy rate limit config")
	}
}

func TestValidateConfigRejectsInvalidFeedbackRateLimitConfig(t *testing.T) {
	cfg := validTestConfig()
	cfg.FeedbackRateLimit = FeedbackRateLimitConfig{
		Enabled:                    true,
		ReadIPRequestsPerMinute:    120,
		ReadIPBurst:                40,
		WriteIPRequestsPerMinute:   12,
		WriteIPBurst:               0,
		WriteUserRequestsPerMinute: 6,
		WriteUserBurst:             2,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject invalid feedback rate limit config")
	}
}

func TestValidateConfigRejectsOpenFitmentCatalogRateLimit(t *testing.T) {
	cfg := validTestConfig()
	cfg.FitmentCatalogRateLimit = FitmentCatalogRateLimitConfig{
		Enabled:           true,
		RequestsPerMinute: 60,
		Burst:             12,
		FailOpen:          true,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject fail-open fitment catalog protection")
	}
}

func TestFeedbackRateLimitDefaultsFailClosed(t *testing.T) {
	t.Setenv("SERVER_MODE", "debug")
	t.Setenv("FEEDBACK_RATE_LIMIT_FAIL_OPEN", "")

	configFile := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configFile, []byte("jwt:\n  secret: test-secret\n"), 0o600); err != nil {
		t.Fatalf("write test config: %v", err)
	}

	cfg, err := Load(configFile)
	if err != nil {
		t.Fatalf("Load config: %v", err)
	}
	if !cfg.FeedbackRateLimit.Enabled {
		t.Fatal("feedback rate limit should be enabled by default")
	}
	if cfg.FeedbackRateLimit.FailOpen {
		t.Fatal("feedback rate limit must default to fail-closed")
	}
}

func TestLoadEnablesPaymentExpirationByDefault(t *testing.T) {
	t.Setenv("SERVER_MODE", "debug")
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("WORKER_PAYMENT_EXPIRATION_ENABLED", "")
	t.Setenv("PAYMENT_EXPIRATION_ENABLED", "")
	t.Setenv("WORKER_PAYMENT_EXPIRATION_INTERVAL_SECONDS", "")
	t.Setenv("PAYMENT_EXPIRATION_INTERVAL_SECONDS", "")
	t.Setenv("WORKER_PAYMENT_PENDING_TTL_SECONDS", "")
	t.Setenv("PAYMENT_PENDING_TTL_SECONDS", "")
	t.Setenv("WORKER_PAYMENT_EXPIRATION_BATCH_LIMIT", "")
	t.Setenv("PAYMENT_EXPIRATION_BATCH_LIMIT", "")

	configFile := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configFile, []byte("jwt:\n  secret: test-secret\n"), 0o600); err != nil {
		t.Fatalf("write test config: %v", err)
	}

	cfg, err := Load(configFile)
	if err != nil {
		t.Fatalf("Load config: %v", err)
	}

	if !cfg.Worker.PaymentExpirationEnabled {
		t.Fatal("payment expiration scheduler should be enabled by default")
	}
	if cfg.Worker.PaymentExpirationIntervalSeconds != 900 {
		t.Fatalf("payment expiration interval = %d, want 900", cfg.Worker.PaymentExpirationIntervalSeconds)
	}
	if cfg.Worker.PaymentPendingTTLSeconds != 1800 {
		t.Fatalf("payment pending TTL = %d, want 1800", cfg.Worker.PaymentPendingTTLSeconds)
	}
	if cfg.Worker.YanwenCatalogSyncEnabled {
		t.Fatal("Yanwen catalog sync should be opt-in by default")
	}
	if cfg.Worker.YanwenCatalogSyncIntervalSeconds != 86400 {
		t.Fatalf("Yanwen catalog sync interval = %d, want 86400", cfg.Worker.YanwenCatalogSyncIntervalSeconds)
	}
	if cfg.Worker.PaymentExpirationBatchLimit != 100 {
		t.Fatalf("payment expiration batch limit = %d, want 100", cfg.Worker.PaymentExpirationBatchLimit)
	}
	if cfg.Worker.CustomerServiceRetentionMinimumMonths != 24 ||
		cfg.Worker.CustomerServiceRetentionRecoveryWindowDays != 30 ||
		cfg.Worker.CustomerServiceRetentionBatchLimit != 100 {
		t.Fatalf("customer-service retention defaults not applied: %+v", cfg.Worker)
	}
}

func TestValidateConfigRejectsShortPreviousOrderNumberSecretInRelease(t *testing.T) {
	cfg := validTestConfig()
	cfg.Server.Mode = "release"
	cfg.JWT.Secret = "test-production-secret-at-least-32-chars"
	cfg.OrderNumber.PreviousSecret = "short-secret"

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject a short previous order number secret in release mode")
	}
}

func TestValidateConfigRejectsInvalidPaymentThreeDSConfig(t *testing.T) {
	cfg := validTestConfig()
	cfg.PaymentThreeDS = PaymentThreeDSConfig{
		AdaptiveEnabled:       true,
		LowRiskMaxAmountMinor: 10000,
		AVSBillingShippingMismatchHighValueThresholdMinor: 80000,
		TrustedPaidOrders:   0,
		VisitorRiskLookback: 30,
		StepUpRiskScore:     80,
		ChallengeRiskScore:  60,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject invalid payment 3DS config")
	}
}

func TestValidateConfigRejectsInvalidPaymentThreeDSAvsThreshold(t *testing.T) {
	cfg := validTestConfig()
	cfg.PaymentThreeDS = PaymentThreeDSConfig{
		AdaptiveEnabled:       true,
		LowRiskMaxAmountMinor: 10000,
		AVSBillingShippingMismatchHighValueThresholdMinor: 0,
		TrustedPaidOrders:   1,
		VisitorRiskLookback: 30,
		StepUpRiskScore:     20,
		ChallengeRiskScore:  60,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject non-positive AVS threshold")
	}
}

func TestValidateConfigRejectsInvalidPaymentProtectionDurationHierarchy(t *testing.T) {
	cfg := validTestConfig()
	cfg.PaymentProtection = PaymentProtectionConfig{
		Enabled:                            true,
		MaxControlDurationHours:            24,
		MaxPausePaymentDurationHours:       48,
		MaxGlobalPausePaymentDurationHours: 2,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject pause duration above the broader control duration")
	}

	cfg.PaymentProtection.MaxPausePaymentDurationHours = 24
	cfg.PaymentProtection.MaxGlobalPausePaymentDurationHours = 25
	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject global pause duration above the broader pause duration")
	}
}

func TestValidateConfigRejectsInvalidOutboxDispatchConfig(t *testing.T) {
	cfg := validTestConfig()
	cfg.Worker.OutboxDispatchEnabled = true
	cfg.Worker.OutboxDispatchIntervalSeconds = 10
	cfg.Worker.OutboxDispatchBatchLimit = 0
	cfg.Worker.OutboxDispatchLockTimeoutSeconds = 300

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject invalid outbox dispatch config")
	}
}

func TestValidateConfigRejectsInvalidCustomerServiceRealtimeConfig(t *testing.T) {
	cfg := validTestConfig()
	cfg.Worker = WorkerConfig{
		OutboxDispatchEnabled:            true,
		OutboxDispatchIntervalSeconds:    2,
		OutboxDispatchBatchLimit:         100,
		OutboxDispatchLockTimeoutSeconds: 300,
	}
	cfg.CustomerServiceRealtime = CustomerServiceRealtimeConfig{
		Enabled:                         true,
		Stream:                          "customer_service:{realtime}:v1",
		StreamMaxLen:                    10000,
		ReplayLimit:                     0,
		ConsumerBlockSeconds:            5,
		DedupRetentionSeconds:           86400,
		WebSocketMaxConnectionsPerIP:    5,
		WebSocketConnectionLeaseSeconds: 120,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject invalid customer-service realtime configuration")
	}
}

func TestValidateConfigRejectsInvalidCustomerServiceWebSocketLimit(t *testing.T) {
	cfg := validTestConfig()
	cfg.CustomerServiceRealtime.WebSocketMaxConnectionsPerIP = 0

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject a non-positive customer-service websocket IP limit")
	}
}

func TestValidateConfigRejectsCustomerServiceRealtimeStreamWithoutRedisHashTag(t *testing.T) {
	cfg := validTestConfig()
	cfg.Worker = WorkerConfig{
		OutboxDispatchEnabled:            true,
		OutboxDispatchIntervalSeconds:    2,
		OutboxDispatchBatchLimit:         100,
		OutboxDispatchLockTimeoutSeconds: 300,
	}
	cfg.CustomerServiceRealtime = CustomerServiceRealtimeConfig{
		Enabled:                         true,
		Stream:                          "customer_service:realtime:v1",
		StreamMaxLen:                    10000,
		ReplayLimit:                     200,
		ConsumerBlockSeconds:            5,
		DedupRetentionSeconds:           86400,
		WebSocketMaxConnectionsPerIP:    5,
		WebSocketConnectionLeaseSeconds: 120,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should require a Redis Cluster hash tag for customer-service realtime")
	}
}

func TestValidateConfigRejectsCustomerServiceRealtimeWithoutOutboxDispatcher(t *testing.T) {
	cfg := validTestConfig()
	cfg.CustomerServiceRealtime = CustomerServiceRealtimeConfig{
		Enabled:                         true,
		Stream:                          "customer_service:{realtime}:v1",
		StreamMaxLen:                    10000,
		ReplayLimit:                     200,
		ConsumerBlockSeconds:            5,
		DedupRetentionSeconds:           86400,
		WebSocketMaxConnectionsPerIP:    5,
		WebSocketConnectionLeaseSeconds: 120,
	}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should require the outbox dispatcher when customer-service realtime is enabled")
	}
}

func TestValidateConfigAllowsCustomerServiceRealtimeWithOutboxDispatcher(t *testing.T) {
	cfg := validTestConfig()
	cfg.Worker = WorkerConfig{
		OutboxDispatchEnabled:            true,
		OutboxDispatchIntervalSeconds:    2,
		OutboxDispatchBatchLimit:         100,
		OutboxDispatchLockTimeoutSeconds: 300,
	}
	cfg.CustomerServiceRealtime = CustomerServiceRealtimeConfig{
		Enabled:                         true,
		Stream:                          "customer_service:{realtime}:v1",
		StreamMaxLen:                    10000,
		ReplayLimit:                     200,
		ConsumerBlockSeconds:            5,
		DedupRetentionSeconds:           86400,
		WebSocketMaxConnectionsPerIP:    5,
		WebSocketConnectionLeaseSeconds: 120,
	}

	if err := validateConfig(cfg); err != nil {
		t.Fatalf("validateConfig should allow a complete customer-service realtime configuration: %v", err)
	}
}

func TestValidateConfigRejectsMissingMediaUploadQuota(t *testing.T) {
	cfg := validTestConfig()
	cfg.MediaUpload.AccountStorageQuotaBytes = 0

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject a missing media upload storage quota")
	}
}

func TestValidateConfigRejectsInvalidProductLockTTL(t *testing.T) {
	cfg := validTestConfig()
	cfg.Cache.ProductLockTTL = 0

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject a non-positive product cache lock TTL")
	}
}

func TestValidateConfigRejectsReleaseWithoutTrustedProxies(t *testing.T) {
	cfg := validTestConfig()
	cfg.Server.Mode = "release"
	cfg.JWT.Secret = "test-production-secret-at-least-32-chars"

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject release mode without trusted proxies")
	}
}

func TestValidateConfigRejectsDefaultTrustedProxyRoutes(t *testing.T) {
	for _, value := range []string{"0.0.0.0/0", "::/0"} {
		t.Run(value, func(t *testing.T) {
			cfg := validTestConfig()
			cfg.Server.TrustedProxies = []string{value}

			if err := validateConfig(cfg); err == nil {
				t.Fatalf("validateConfig should reject default trusted proxy route %q", value)
			}
		})
	}
}

func TestValidateConfigRejectsBroadRFC1918TrustedProxyInRelease(t *testing.T) {
	cfg := validTestConfig()
	cfg.Server.Mode = "release"
	cfg.JWT.Secret = "test-production-secret-at-least-32-chars"
	cfg.Server.TrustedProxies = []string{"10.0.0.0/8"}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject a broad RFC1918 trusted proxy network in release mode")
	}
}

func TestValidateConfigAllowsSpecificTrustedProxyInRelease(t *testing.T) {
	cfg := validTestConfig()
	cfg.Server.Mode = "release"
	cfg.JWT.Secret = "test-production-secret-at-least-32-chars"
	cfg.Server.TrustedProxies = []string{"172.30.0.10/32"}

	if err := validateConfig(cfg); err != nil {
		t.Fatalf("validateConfig should allow a specific trusted proxy address in release mode: %v", err)
	}
}

func TestValidateConfigRejectsMalformedTrustedProxy(t *testing.T) {
	cfg := validTestConfig()
	cfg.Server.TrustedProxies = []string{"not-a-network"}

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig should reject malformed trusted proxy values")
	}
}

func TestSplitEnvListTrimsAndDropsEmptyValues(t *testing.T) {
	got := splitEnvList("https://example.com, https://admin.example.com, ,")
	want := []string{"https://example.com", "https://admin.example.com"}

	if len(got) != len(want) {
		t.Fatalf("splitEnvList length = %d, want %d", len(got), len(want))
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("splitEnvList[%d] = %q, want %q", index, got[index], want[index])
		}
	}
}

func TestLoadUsesGinModeAsServerModeFallback(t *testing.T) {
	t.Setenv("SERVER_MODE", "")
	t.Setenv("GIN_MODE", "release")
	t.Setenv("JWT_SECRET", "test-production-secret-at-least-32-chars")
	t.Setenv("TRUSTED_PROXIES", "172.30.0.10/32")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load with GIN_MODE fallback: %v", err)
	}
	if cfg.Server.Mode != "release" {
		t.Fatalf("server mode = %q, want release", cfg.Server.Mode)
	}
}

func TestLoadProductionConfigUsesEnvironmentOverrides(t *testing.T) {
	t.Setenv("SERVER_BASE_URL", "https://example.com")
	t.Setenv("DB_HOST", "db")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USERNAME", "commerce_platform_prod")
	t.Setenv("DB_PASSWORD", "test-database-password")
	t.Setenv("DB_NAME", "commerce_platform_prod")
	t.Setenv("DB_AUTO_MIGRATE", "false")
	t.Setenv("REDIS_HOST", "redis")
	t.Setenv("REDIS_PORT", "6379")
	t.Setenv("REDIS_PASSWORD", "test-redis-password")
	t.Setenv("JWT_SECRET", "test-production-secret-at-least-32-chars")
	t.Setenv("GOOGLE_CLIENT_ID", "test-google-client")
	t.Setenv("CORS_ORIGINS", "https://example.com,https://admin.example.com")
	t.Setenv("TRUSTED_PROXIES", "172.30.0.10/32, 172.30.0.11/32")
	t.Setenv("QUICK_BUY_RATE_LIMIT_IP_REQUESTS_PER_MINUTE", "88")
	t.Setenv("QUICK_BUY_RATE_LIMIT_SESSION_BURST", "9")
	t.Setenv("FEEDBACK_RATE_LIMIT_WRITE_USER_REQUESTS_PER_MINUTE", "4")
	t.Setenv("FEEDBACK_RATE_LIMIT_WRITE_USER_BURST", "1")
	t.Setenv("OUTBOUND_HTTP_RESILIENCE_FAILURE_THRESHOLD", "7")
	t.Setenv("VISITOR_PROFILE_IP_ADDRESS_RETENTION_DAYS", "45")

	cfg, err := Load("../../../config/config.production.yaml")
	if err != nil {
		t.Fatalf("Load production config: %v", err)
	}

	if cfg.Database.Host != "db" || cfg.Database.Username != "commerce_platform_prod" {
		t.Fatalf("database environment overrides not applied: %+v", cfg.Database)
	}
	if cfg.Database.AutoMigrate {
		t.Fatal("production config must keep GORM AutoMigrate disabled")
	}
	if len(cfg.CORS.AllowedOrigins) != 2 || cfg.CORS.AllowedOrigins[1] != "https://admin.example.com" {
		t.Fatalf("CORS_ORIGINS override not applied: %v", cfg.CORS.AllowedOrigins)
	}
	if len(cfg.Server.TrustedProxies) != 2 || cfg.Server.TrustedProxies[1] != "172.30.0.11/32" {
		t.Fatalf("TRUSTED_PROXIES override not applied: %v", cfg.Server.TrustedProxies)
	}
	if cfg.QuickBuyRateLimit.IPRequestsPerMinute != 88 || cfg.QuickBuyRateLimit.SessionBurst != 9 {
		t.Fatalf("Quick Buy rate limit overrides not applied: %+v", cfg.QuickBuyRateLimit)
	}
	if cfg.FeedbackRateLimit.WriteUserRequestsPerMinute != 4 || cfg.FeedbackRateLimit.WriteUserBurst != 1 {
		t.Fatalf("feedback rate limit overrides not applied: %+v", cfg.FeedbackRateLimit)
	}
	if !cfg.CustomerServiceRealtime.Enabled || !cfg.Worker.OutboxDispatchEnabled {
		t.Fatalf("production config must enable the durable customer-service relay and dispatcher: realtime=%+v worker=%+v", cfg.CustomerServiceRealtime, cfg.Worker)
	}
	if cfg.Worker.OutboxDispatchIntervalSeconds != 2 {
		t.Fatalf("production outbox dispatcher interval = %d, want 2", cfg.Worker.OutboxDispatchIntervalSeconds)
	}
	if !cfg.OutboundHTTPResilience.Enabled || cfg.OutboundHTTPResilience.FailureThreshold != 7 {
		t.Fatalf("outbound HTTP resilience environment override not applied: %+v", cfg.OutboundHTTPResilience)
	}
	if cfg.Worker.VisitorProfileIPAddressRetentionDays != 45 {
		t.Fatalf("visitor profile IP address retention environment override not applied: %d", cfg.Worker.VisitorProfileIPAddressRetentionDays)
	}
}

func validReleaseConfig() *Config {
	cfg := validTestConfig()
	cfg.Server.Mode = "release"
	cfg.Server.TrustedProxies = []string{"172.30.0.10/32"}
	cfg.JWT.Secret = "test-production-secret-at-least-32-chars"
	return cfg
}

func validSiteQualityWorkerConfig() WorkerConfig {
	return WorkerConfig{
		SiteQualityEnabled:                 true,
		SiteQualityDispatchIntervalSeconds: 30,
		SiteQualityBatchLimit:              2,
		SiteQualityLeaseTimeoutSeconds:     900,
		SiteQualitySampleCount:             3,
		SiteQualityConfirmations:           2,
		SiteQualityCleanEvaluations:        2,
		SiteQualityProviderConcurrency:     1,
		SiteQualityProviderSpacingSeconds:  5,
	}
}

func validTestConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Mode:              "debug",
			BaseURL:           "http://localhost:9200",
			ReadTimeout:       60,
			ReadHeaderTimeout: 10,
			WriteTimeout:      60,
			IdleTimeout:       120,
			MaxHeaderBytes:    1 << 20,
		},
		Database: DatabaseConfig{
			Host:     "localhost",
			Database: "commerce_platform",
		},
		Redis: RedisConfig{
			Mode:     "standalone",
			Host:     "localhost",
			Port:     6379,
			PoolSize: 10,
		},
		JWT: JWTConfig{Secret: "test-secret"},
		Cache: CacheConfig{
			ProductLockTTL: 5,
		},
		MediaUpload: MediaUploadConfig{
			AccountStorageQuotaBytes:        20 << 30,
			VisitorSessionStorageQuotaBytes: 20 << 20,
		},
		PaymentThreeDS: PaymentThreeDSConfig{
			AVSBillingShippingMismatchHighValueThresholdMinor: 80000,
		},
		CustomerServiceRealtime: CustomerServiceRealtimeConfig{
			WebSocketMaxConnectionsPerIP:    5,
			WebSocketConnectionLeaseSeconds: 120,
		},
		AntiAbuse: AntiAbuseConfig{
			VerificationIPWindowSeconds:          60,
			VerificationDestinationWindowSeconds: 60,
			VerificationDailyLimit:               8,
			VerificationGlobalWindowSeconds:      60,
			VerificationGlobalLimit:              100,
			VerificationCircuitSeconds:           300,
		},
		SiteQuality: validSiteQualityRunnerConfig("", ""),
	}
}

func validSiteQualityRunnerConfig(runnerURL string, runnerToken string) SiteQualityConfig {
	return SiteQualityConfig{
		RunnerURL:                        runnerURL,
		RunnerToken:                      runnerToken,
		RunnerTimeoutSeconds:             90,
		ThrottlingMethod:                 "simulate",
		LighthouseRunCount:               1,
		RenderWaitTimeoutMilliseconds:    3000,
		HeadingSettleMilliseconds:        1500,
		StructuredDataSettleMilliseconds: 1500,
		InteractionMaxResponseMillis:     200,
		SoftNavigationMaxDurationMillis:  2000,
		SoftNavigationMaxHeapGrowthMB:    32,
		LinkCheckTimeoutMillis:           2500,
	}
}
