package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"commerce-platform/internal/pkg/config"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestFitmentCatalogRateLimitUsesOneTrustedClientIPBudgetForVisitorsAndGooglebot(t *testing.T) {
	gin.SetMode(gin.TestMode)
	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = redisClient.Close() })

	router := gin.New()
	router.GET("/fitment", FitmentCatalogRateLimit(redisClient, config.DefaultFitmentCatalogRateLimitConfig()), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for index := 0; index < config.DefaultFitmentCatalogRateLimitConfig().Burst; index++ {
		response := performFitmentRateLimitRequest(t, router, "198.51.100.10", "Mozilla/5.0")
		require.Equal(t, http.StatusOK, response.Code, "regular request %d", index+1)
	}
	regularLimited := performFitmentRateLimitRequest(t, router, "198.51.100.10", "Mozilla/5.0")
	require.Equal(t, http.StatusTooManyRequests, regularLimited.Code)
	spoofedGooglebot := performFitmentRateLimitRequest(t, router, "198.51.100.10", "Googlebot/2.1 (+http://www.google.com/bot.html)")
	require.Equal(t, http.StatusTooManyRequests, spoofedGooglebot.Code)

	for index := 0; index < config.DefaultFitmentCatalogRateLimitConfig().Burst; index++ {
		response := performFitmentRateLimitRequest(t, router, "198.51.100.11", "Googlebot/2.1 (+http://www.google.com/bot.html)")
		require.Equal(t, http.StatusOK, response.Code, "Googlebot request %d", index+1)
	}
	googlebotLimited := performFitmentRateLimitRequest(t, router, "198.51.100.11", "Googlebot/2.1 (+http://www.google.com/bot.html)")
	require.Equal(t, http.StatusTooManyRequests, googlebotLimited.Code)
}

func performFitmentRateLimitRequest(t *testing.T, router *gin.Engine, remoteIP, userAgent string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/fitment", nil)
	request.RemoteAddr = remoteIP + ":1234"
	request.Header.Set("User-Agent", userAgent)
	router.ServeHTTP(response, request)
	return response
}
