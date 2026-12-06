package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"commerce-platform/internal/domain/ops"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestServiceCenterHandlerCloudflareShowsOnlyLiveAuthorizedConfiguration(t *testing.T) {
	handler := newServiceCenterTestHandler(t)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/api/admin/services/cloudflare?environment=production", nil)

	handler.Cloudflare(context)

	require.Equal(t, http.StatusOK, recorder.Code)
	var body struct {
		Code int `json:"code"`
		Data struct {
			ConnectionCount         int `json:"connection_count"`
			ReadableConnectionCount int `json:"readable_connection_count"`
			RecordCount             int `json:"record_count"`
			ZoneCount               int `json:"zone_count"`
			Connections             []struct {
				Name      string `json:"name"`
				ReadError string `json:"read_error"`
			} `json:"connections"`
			Zones []struct {
				Name string `json:"name"`
			} `json:"zones"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	require.Equal(t, 0, body.Code)
	require.Equal(t, 1, body.Data.ConnectionCount)
	require.Equal(t, 0, body.Data.ReadableConnectionCount)
	require.Equal(t, 0, body.Data.RecordCount)
	require.Equal(t, 0, body.Data.ZoneCount)
	require.Len(t, body.Data.Connections, 1)
	require.Equal(t, "Cloudflare Production", body.Data.Connections[0].Name)
	require.NotEmpty(t, body.Data.Connections[0].ReadError)
	require.Empty(t, body.Data.Zones)
	require.NotContains(t, recorder.Body.String(), "www.example.com")
}

func TestServiceCenterHandlerGitHubFiltersResources(t *testing.T) {
	handler := newServiceCenterTestHandler(t)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/api/admin/services/github?environment=production", nil)

	handler.GitHub(context)

	require.Equal(t, http.StatusOK, recorder.Code)
	var body struct {
		Code int `json:"code"`
		Data struct {
			ConnectionCount      int      `json:"connection_count"`
			RepositoryCount      int      `json:"repository_count"`
			RepositoryReadErrors []string `json:"repository_read_errors"`
			Connections          []struct {
				Name     string `json:"name"`
				Provider string `json:"provider"`
			} `json:"connections"`
			Repositories []struct {
				FullName string `json:"full_name"`
			} `json:"repositories"`
			RepositoryBindings []service.GitHubRepositoryBindingStatus `json:"repository_bindings"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	require.Equal(t, 0, body.Code)
	require.Equal(t, 1, body.Data.ConnectionCount)
	require.Equal(t, 0, body.Data.RepositoryCount)
	require.Empty(t, body.Data.RepositoryReadErrors)
	require.Len(t, body.Data.Connections, 1)
	require.Equal(t, "GitHub Production", body.Data.Connections[0].Name)
	require.Equal(t, ops.ConnectorProviderGitHub, body.Data.Connections[0].Provider)
	require.Empty(t, body.Data.Repositories)
	require.Empty(t, body.Data.RepositoryBindings)
}

func TestServiceCenterHandlerGitHubUsesLocalRuntimeAndKeepsExistingProductionConnectionVisible(t *testing.T) {
	t.Setenv("SERVER_MODE", "debug")
	handler := newServiceCenterTestHandler(t)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/admin/services/github", nil)

	handler.GitHub(context)

	require.Equal(t, http.StatusOK, recorder.Code)
	var body struct {
		Data struct {
			Environment        string `json:"environment"`
			RuntimeEnvironment string `json:"runtime_environment"`
			Connections        []struct {
				Name string `json:"name"`
			} `json:"connections"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	require.Equal(t, ops.ConnectorEnvironmentProduction, body.Data.Environment)
	require.Equal(t, ops.ConnectorEnvironmentLocal, body.Data.RuntimeEnvironment)
	require.Len(t, body.Data.Connections, 1)
	require.Equal(t, "GitHub Production", body.Data.Connections[0].Name)
}

func TestServiceCenterGitHubRuntimeEnvironmentUsesLocalOnlyForDevelopmentModes(t *testing.T) {
	tests := []struct {
		serverMode string
		want       string
	}{
		{serverMode: "debug", want: ops.ConnectorEnvironmentLocal},
		{serverMode: "development", want: ops.ConnectorEnvironmentLocal},
		{serverMode: "release", want: ops.ConnectorEnvironmentProduction},
		{serverMode: "", want: ops.ConnectorEnvironmentProduction},
	}
	for _, test := range tests {
		t.Run(test.serverMode, func(t *testing.T) {
			t.Setenv("SERVER_MODE", test.serverMode)
			if actual := serviceCenterGitHubRuntimeEnvironment(); actual != test.want {
				t.Fatalf("serviceCenterGitHubRuntimeEnvironment() = %q, want %q", actual, test.want)
			}
		})
	}
}

func TestServiceCenterHandlerOverviewIncludesProviders(t *testing.T) {
	handler := newServiceCenterTestHandler(t)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/api/admin/services/overview", nil)

	handler.Overview(context)

	require.Equal(t, http.StatusOK, recorder.Code)
	var body struct {
		Code int `json:"code"`
		Data struct {
			Providers []struct {
				ID            string `json:"id"`
				Route         string `json:"route"`
				ResourceCount int    `json:"resource_count"`
			} `json:"providers"`
			Network struct {
				Summary struct {
					ExplicitRuleCount int `json:"explicit_rule_count"`
					InferredItemCount int `json:"inferred_item_count"`
					VPSCount          int `json:"vps_count"`
				} `json:"summary"`
			} `json:"network"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	require.Equal(t, 0, body.Code)
	require.Len(t, body.Data.Providers, 4)
	require.Equal(t, serviceProviderCloudflare, body.Data.Providers[0].ID)
	require.Equal(t, 2, body.Data.Providers[0].ResourceCount)
	require.Equal(t, serviceProviderGitHub, body.Data.Providers[2].ID)
	require.Equal(t, "/services/github", body.Data.Providers[2].Route)
	require.Equal(t, 1, body.Data.Providers[2].ResourceCount)
	require.Equal(t, serviceProviderGHCR, body.Data.Providers[3].ID)
	require.Equal(t, "/services/github", body.Data.Providers[3].Route)
	require.Equal(t, 1, body.Data.Network.Summary.ExplicitRuleCount)
	require.Equal(t, 2, body.Data.Network.Summary.InferredItemCount)
	require.Equal(t, 1, body.Data.Network.Summary.VPSCount)
}

func newServiceCenterTestHandler(t *testing.T) *ServiceCenterHandler {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&ops.Connector{},
		&ops.VPSBinding{},
		&ops.ProjectBinding{},
		&ops.DomainBinding{},
		&ops.NetworkRule{},
	))

	connector := ops.Connector{
		Name:        "Cloudflare Production",
		Provider:    ops.ConnectorProviderCloudflare,
		Environment: ops.ConnectorEnvironmentProduction,
		AuthType:    ops.ConnectorAuthManual,
		Status:      ops.ConnectorStatusActive,
		Enabled:     true,
	}
	require.NoError(t, db.Create(&connector).Error)
	require.NoError(t, db.Create(&ops.Connector{
		Name:        "Hostinger Production",
		Provider:    ops.ConnectorProviderHostinger,
		Environment: ops.ConnectorEnvironmentProduction,
		AuthType:    ops.ConnectorAuthManual,
		Status:      ops.ConnectorStatusPending,
		Enabled:     true,
	}).Error)
	githubConnector := &ops.Connector{
		Name:        "GitHub Production",
		Provider:    ops.ConnectorProviderGitHub,
		Environment: ops.ConnectorEnvironmentProduction,
		AuthType:    ops.ConnectorAuthBearer,
		Status:      ops.ConnectorStatusActive,
		Enabled:     true,
	}
	require.NoError(t, db.Create(githubConnector).Error)
	require.NoError(t, db.Create(&ops.Connector{
		Name:        "GHCR Production",
		Provider:    ops.ConnectorProviderGHCR,
		Environment: ops.ConnectorEnvironmentProduction,
		AuthType:    ops.ConnectorAuthBearer,
		Status:      ops.ConnectorStatusPending,
		Enabled:     true,
	}).Error)
	vps := &ops.VPSBinding{
		Name:        "Hostinger Production VPS",
		Provider:    ops.VPSProviderHostinger,
		Environment: ops.VPSEnvironmentProduction,
		Status:      ops.VPSStatusActive,
		Enabled:     true,
	}
	require.NoError(t, db.Create(vps).Error)
	project := &ops.ProjectBinding{
		Name:         "commerce-platform",
		VPSBindingID: vps.ID,
		ConnectorID:  &githubConnector.ID,
		Environment:  ops.ProjectEnvironmentProduction,
		Status:       ops.ProjectStatusActive,
		HealthStatus: ops.ProjectHealthUnknown,
		Enabled:      true,
	}
	require.NoError(t, db.Create(project).Error)
	require.NoError(t, db.Create(&ops.DomainBinding{
		Domain:           "www.example.com",
		ConnectorID:      &connector.ID,
		ProjectBindingID: &project.ID,
		Role:             ops.DomainRoleCanonical,
		Environment:      ops.DomainEnvironmentProduction,
		Provider:         ops.DomainProviderCloudflare,
		Zone:             "example.com",
		Status:           ops.DomainStatusActive,
		ObservedStatus:   ops.DomainObservedMatched,
		Enabled:          true,
	}).Error)
	require.NoError(t, db.Create(&ops.DomainBinding{
		Domain:         "staging.example.com",
		Role:           ops.DomainRoleCanonical,
		Environment:    ops.DomainEnvironmentStaging,
		Provider:       ops.DomainProviderCloudflare,
		Zone:           "example.com",
		Status:         ops.DomainStatusActive,
		ObservedStatus: ops.DomainObservedMatched,
		Enabled:        true,
	}).Error)
	require.NoError(t, db.Create(&ops.NetworkRule{
		Name:           "Hostinger ingress",
		Environment:    ops.DomainEnvironmentProduction,
		VPSBindingID:   &vps.ID,
		OwnerKind:      ops.NetworkOwnerVPS,
		OwnerID:        vps.ID,
		ManagedBy:      ops.NetworkManagedByHostinger,
		SourceKind:     ops.NetworkSourceFirewallRule,
		Scope:          ops.NetworkScopeOSFirewall,
		Direction:      ops.NetworkDirectionIngress,
		Protocol:       ops.NetworkProtocolTCP,
		Ports:          "80,443",
		DesiredState:   ops.NetworkStateOpen,
		ObservedState:  ops.NetworkStateUnknown,
		EffectiveState: ops.NetworkStateUnknown,
		Status:         ops.NetworkStatusPending,
		Enabled:        true,
	}).Error)

	connectorService := service.NewOpsConnectorService(repository.NewOpsConnectorRepository(db))
	domainService := service.NewOpsDomainBindingService(
		repository.NewOpsDomainBindingRepository(db),
		repository.NewOpsProjectBindingRepository(db),
		repository.NewOpsConnectorRepository(db),
	)
	handler := NewServiceCenterHandler(connectorService, domainService, NewOpsConnectorHandler(connectorService))
	handler.ConfigureLiveDomainConfigurationReader(service.NewLiveDomainConfigurationReader(connectorService))
	handler.ConfigureOpsNetworkSummaryService(service.NewOpsNetworkSummaryService(
		repository.NewOpsNetworkRuleRepository(db),
		repository.NewOpsVPSBindingRepository(db),
		repository.NewOpsProjectBindingRepository(db),
		repository.NewOpsDomainBindingRepository(db),
		repository.NewOpsConnectorRepository(db),
	))
	handler.ConfigureOpsOverviewService(service.NewOpsOverviewService(
		repository.NewOpsDomainBindingRepository(db),
		repository.NewOpsConnectorRepository(db),
		repository.NewOpsVPSBindingRepository(db),
		repository.NewOpsProjectBindingRepository(db),
		nil,
	))
	return handler
}
