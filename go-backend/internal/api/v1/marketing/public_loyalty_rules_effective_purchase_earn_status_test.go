package marketing

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"commerce-platform/internal/domain/loyalty"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestPublicLoyaltyRulesReportEffectivePurchaseEarningStatusAndKeepCheckInReward(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "loyalty-program-rules.sqlite")), &gorm.Config{})
	require.NoError(t, err)
	connection, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, connection.Close()) })
	require.NoError(t, db.AutoMigrate(&loyalty.ProgramConfig{}))
	activeProgram := loyalty.ProgramConfig{
		Version:                   1,
		Status:                    "active",
		Enabled:                   true,
		Currency:                  "USD",
		PurchaseEarnPointsPerUnit: 2,
		CheckInBasePoints:         10,
		CheckInStreakIntervalDays: 7,
		CheckInStreakBonusPoints:  5,
		CheckInMaxPoints:          50,
	}
	require.NoError(t, db.Create(&activeProgram).Error)
	router := gin.New()
	programService := service.NewLoyaltyProgramService(repository.NewLoyaltyProgramRepository(db))
	router.GET("/marketing/loyalty/rules", NewHandler(nil, nil, programService).GetLoyaltyRules)

	for _, scenario := range []struct {
		name              string
		programEnabled    bool
		purchaseEarnRate  int
		shouldAwardPoints bool
	}{
		{"enabled program and positive rate", true, 2, true},
		{"disabled program and positive rate", false, 2, false},
		{"enabled program and zero rate", true, 0, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			require.NoError(t, db.Model(&activeProgram).Updates(map[string]any{
				"enabled":                                scenario.programEnabled,
				"purchase_earn_points_per_currency_unit": scenario.purchaseEarnRate,
			}).Error)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/marketing/loyalty/rules", nil))
			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
			var rules struct {
				PurchaseEarnEnabled *bool `json:"purchase_earn_enabled"`
				PurchaseEarnRate    int   `json:"purchase_earn_points_per_currency_unit"`
				CheckInBasePoints   int   `json:"checkin_base_points"`
			}
			require.NoError(t, json.Unmarshal(response.Body.Bytes(), &rules))
			require.NotNil(t, rules.PurchaseEarnEnabled)
			require.Equal(t, scenario.shouldAwardPoints, *rules.PurchaseEarnEnabled)
			require.Equal(t, scenario.purchaseEarnRate, rules.PurchaseEarnRate)
			require.Equal(t, 10, rules.CheckInBasePoints)
		})
	}
}
