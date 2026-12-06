package admin

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"commerce-platform/internal/domain/ops"
	"commerce-platform/internal/pkg/apierror"
	"commerce-platform/internal/pkg/response"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	serviceProviderCloudflare = "cloudflare"
	serviceProviderGitHub     = "github"
	serviceProviderGHCR       = "ghcr"
	serviceProviderHostinger  = "hostinger"

	adminAuditResourceServiceCloudflareCacheRule     = "service_cloudflare_cache_rule"
	adminAuditResourceServiceGitHubRepositoryBinding = "service_github_repository_binding"
	adminAuditResourceServiceGitHubLocalRepository   = "service_github_local_repository"
)

type ServiceCenterHandler struct {
	connectorService               *service.OpsConnectorService
	domainService                  *service.OpsDomainBindingService
	connectorHandler               *OpsConnectorHandler
	cacheRulesService              *service.CloudflareCacheRulesService
	liveDomainConfigurationReader  *service.LiveDomainConfigurationReader
	githubRepositoryBindingService *service.GitHubRepositoryBindingStatusService
	opsOverview                    *service.OpsOverviewService
	opsNetworkSummary              *service.OpsNetworkSummaryService
	auditService                   adminAuditRecorder
}

func NewServiceCenterHandler(
	connectorService *service.OpsConnectorService,
	domainService *service.OpsDomainBindingService,
	connectorHandler *OpsConnectorHandler,
) *ServiceCenterHandler {
	return &ServiceCenterHandler{
		connectorService: connectorService,
		domainService:    domainService,
		connectorHandler: connectorHandler,
	}
}

func (h *ServiceCenterHandler) ConfigureCloudflareCacheRulesService(cacheRulesService *service.CloudflareCacheRulesService) {
	if h == nil {
		return
	}
	h.cacheRulesService = cacheRulesService
}

func (h *ServiceCenterHandler) ConfigureLiveDomainConfigurationReader(
	configurationReader *service.LiveDomainConfigurationReader,
) {
	if h == nil {
		return
	}
	h.liveDomainConfigurationReader = configurationReader
}

func (h *ServiceCenterHandler) ConfigureGitHubRepositoryBindingService(
	bindingService *service.GitHubRepositoryBindingStatusService,
) {
	if h == nil {
		return
	}
	h.githubRepositoryBindingService = bindingService
}

func (h *ServiceCenterHandler) ConfigureOpsOverviewService(opsOverview *service.OpsOverviewService) {
	if h == nil {
		return
	}
	h.opsOverview = opsOverview
}

func (h *ServiceCenterHandler) ConfigureOpsNetworkSummaryService(opsNetworkSummary *service.OpsNetworkSummaryService) {
	if h == nil {
		return
	}
	h.opsNetworkSummary = opsNetworkSummary
}

func (h *ServiceCenterHandler) ConfigureAuditService(recorder adminAuditRecorder) {
	if h == nil {
		return
	}
	h.auditService = recorder
}

type serviceCenterProviderSummary struct {
	ID                    string `json:"id"`
	Label                 string `json:"label"`
	Route                 string `json:"route,omitempty"`
	ConnectionCount       int    `json:"connection_count"`
	ActiveConnectionCount int    `json:"active_connection_count"`
	ResourceCount         int    `json:"resource_count"`
	Status                string `json:"status"`
}

type serviceCenterCloudflareConnection struct {
	ops.ConnectorView
	ReaderSupported bool   `json:"reader_supported"`
	ReadError       string `json:"read_error,omitempty"`
}

type serviceCenterGitHubRepository struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	FullName      string     `json:"full_name"`
	Private       bool       `json:"private"`
	Visibility    string     `json:"visibility"`
	HTMLURL       string     `json:"html_url"`
	DefaultBranch string     `json:"default_branch"`
	UpdatedAt     *time.Time `json:"updated_at,omitempty"`
	PushedAt      *time.Time `json:"pushed_at,omitempty"`
	ConnectorID   uint       `json:"connector_id"`
	ConnectorName string     `json:"connector_name"`
}

type serviceCenterAssetOverview struct {
	VPS      []ops.VPSBinding         `json:"vps"`
	Projects []ops.ProjectBindingView `json:"projects"`
	Domains  []ops.DomainBinding      `json:"domains"`
}

func (h *ServiceCenterHandler) Overview(c *gin.Context) {
	environment := strings.TrimSpace(c.Query("environment"))
	connectors, domains, err := h.loadResources(environment)
	if err != nil {
		h.respondResourceError(c, err)
		return
	}
	assets, err := h.loadAssets(environment)
	if err != nil {
		h.respondResourceError(c, err)
		return
	}
	network, err := h.loadNetworkSummary(environment)
	if err != nil {
		h.respondResourceError(c, err)
		return
	}

	cloudflareConnectors := filterServiceConnectors(connectors, ops.ConnectorProviderCloudflare)
	hostingerConnectors := filterServiceConnectors(connectors, ops.ConnectorProviderHostinger)
	githubConnectors := filterServiceConnectors(connectors, ops.ConnectorProviderGitHub)
	ghcrConnectors := filterServiceConnectors(connectors, ops.ConnectorProviderGHCR)
	cloudflareDomains := filterServiceDomains(domains, ops.DomainProviderCloudflare)
	hostingerVPSCount := countServiceVPS(assets.VPS, ops.VPSProviderHostinger)

	response.Success(c, gin.H{
		"generated_at": time.Now().UTC(),
		"providers": []serviceCenterProviderSummary{
			newServiceCenterProviderSummary(
				serviceProviderCloudflare,
				"Cloudflare",
				"/services/cloudflare",
				cloudflareConnectors,
				len(cloudflareDomains),
			),
			newServiceCenterProviderSummary(
				serviceProviderHostinger,
				"Hostinger",
				"/ops/vps",
				hostingerConnectors,
				hostingerVPSCount,
			),
			newServiceCenterProviderSummary(
				serviceProviderGitHub,
				"GitHub",
				"/services/github",
				githubConnectors,
				countServiceProjectsForConnector(assets.Projects, githubConnectors),
			),
			newServiceCenterProviderSummary(
				serviceProviderGHCR,
				"GHCR",
				"/services/github",
				ghcrConnectors,
				countServiceProjectsForConnector(assets.Projects, ghcrConnectors),
			),
		},
		"environment": environment,
		"assets":      assets,
		"network":     network,
	})
}

func (h *ServiceCenterHandler) GitHub(c *gin.Context) {
	environment := strings.TrimSpace(c.Query("environment"))
	usesRuntimeEnvironment := environment == ""
	if environment == "" {
		environment = serviceCenterGitHubRuntimeEnvironment()
	}
	connectors, _, err := h.loadResources(environment)
	if err != nil {
		h.respondResourceError(c, err)
		return
	}
	githubConnectors := filterServiceConnectors(connectors, ops.ConnectorProviderGitHub)
	if usesRuntimeEnvironment && environment == ops.ConnectorEnvironmentLocal && len(githubConnectors) == 0 {
		environment = ops.ConnectorEnvironmentProduction
		connectors, _, err = h.loadResources(environment)
		if err != nil {
			h.respondResourceError(c, err)
			return
		}
		githubConnectors = filterServiceConnectors(connectors, ops.ConnectorProviderGitHub)
	}
	serviceConnectors := githubConnectors
	repositories, repositoryReadErrors := h.readGitHubRepositories(c.Request.Context(), githubConnectors)
	repositoryBindings := []service.GitHubRepositoryBindingStatus{}
	if h.githubRepositoryBindingService != nil {
		repositoryBindings, err = h.githubRepositoryBindingService.ListStatuses(c.Request.Context(), environment)
		if err != nil {
			h.respondResourceError(c, err)
			return
		}
	}
	repositoryAttentionCount := 0
	for _, binding := range repositoryBindings {
		if len(binding.ReadErrors) > 0 ||
			binding.WorkflowRun != nil && binding.WorkflowRun.Status == "completed" && binding.WorkflowRun.Conclusion != "success" {
			repositoryAttentionCount++
		}
	}

	response.Success(c, gin.H{
		"environment":                 environment,
		"runtime_environment":         serviceCenterGitHubRuntimeEnvironment(),
		"generated_at":                time.Now().UTC(),
		"connections":                 serviceConnectors,
		"repositories":                repositories,
		"repository_bindings":         repositoryBindings,
		"repository_read_errors":      repositoryReadErrors,
		"connection_count":            len(serviceConnectors),
		"active_connection_count":     countActiveServiceConnections(serviceConnectors),
		"credential_configured_count": countCredentialConfiguredServiceConnections(serviceConnectors),
		"repository_count":            len(repositories),
		"attention_count": countServiceConnectionAttention(serviceConnectors) +
			repositoryAttentionCount +
			len(repositoryReadErrors),
	})
}

func (h *ServiceCenterHandler) BindGitHubRepository(c *gin.Context) {
	startedAt := adminAuditStartedAt()
	if h == nil || h.githubRepositoryBindingService == nil {
		apierror.RespondInternalError(c, errors.New("GitHub repository binding service is not configured"))
		return
	}
	var input service.GitHubRepositoryBindingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.recordGitHubRepositoryBindingAudit(c, adminAuditEvent{
			StartedAt:    startedAt,
			Action:       adminAuditActionUpdate,
			Resource:     adminAuditResourceServiceGitHubRepositoryBinding,
			ResourceID:   input.ConnectorID,
			Status:       adminAuditStatusFailed,
			ErrorMessage: err.Error(),
		})
		apierror.RespondBadRequest(c, err.Error())
		return
	}
	binding, err := h.githubRepositoryBindingService.BindRepository(c.Request.Context(), input)
	if err != nil {
		h.recordGitHubRepositoryBindingAudit(c, adminAuditEvent{
			StartedAt:    startedAt,
			Action:       adminAuditActionUpdate,
			Resource:     adminAuditResourceServiceGitHubRepositoryBinding,
			ResourceID:   input.ConnectorID,
			Status:       adminAuditStatusFailed,
			ErrorMessage: err.Error(),
			Changes:      input,
		})
		h.respondGitHubRepositoryBindingError(c, err)
		return
	}
	h.recordGitHubRepositoryBindingAudit(c, adminAuditEvent{
		StartedAt:  startedAt,
		Action:     adminAuditActionUpdate,
		Resource:   adminAuditResourceServiceGitHubRepositoryBinding,
		ResourceID: binding.ID,
		Status:     adminAuditStatusSuccess,
		Changes:    input,
		NewValue:   binding,
	})
	response.Success(c, binding)
}

func (h *ServiceCenterHandler) UnbindGitHubRepository(c *gin.Context) {
	startedAt := adminAuditStartedAt()
	if h == nil || h.githubRepositoryBindingService == nil {
		apierror.RespondInternalError(c, errors.New("GitHub repository binding service is not configured"))
		return
	}
	bindingID, err := parseUintParam(c, "binding_id", "invalid GitHub repository binding ID")
	if err != nil {
		return
	}
	if err := h.githubRepositoryBindingService.UnbindRepository(bindingID); err != nil {
		h.recordGitHubRepositoryBindingAudit(c, adminAuditEvent{
			StartedAt:    startedAt,
			Action:       adminAuditActionUpdate,
			Resource:     adminAuditResourceServiceGitHubRepositoryBinding,
			ResourceID:   bindingID,
			Status:       adminAuditStatusFailed,
			ErrorMessage: err.Error(),
			Changes:      gin.H{"unbound": true},
		})
		h.respondGitHubRepositoryBindingError(c, err)
		return
	}
	h.recordGitHubRepositoryBindingAudit(c, adminAuditEvent{
		StartedAt:  startedAt,
		Action:     adminAuditActionUpdate,
		Resource:   adminAuditResourceServiceGitHubRepositoryBinding,
		ResourceID: bindingID,
		Status:     adminAuditStatusSuccess,
		Changes:    gin.H{"unbound": true},
	})
	response.Success(c, gin.H{"id": bindingID, "unbound": true})
}

func (h *ServiceCenterHandler) GetLocalGitHubRepositoryDiff(c *gin.Context) {
	if h == nil || h.githubRepositoryBindingService == nil {
		apierror.RespondInternalError(c, errors.New("GitHub repository binding service is not configured"))
		return
	}
	bindingID, err := parseUintParam(c, "binding_id", "invalid GitHub repository binding ID")
	if err != nil {
		return
	}
	status, err := h.githubRepositoryBindingService.GetLocalGitHubRepositoryDiff(c.Request.Context(), bindingID)
	if err != nil {
		h.respondGitHubRepositoryBindingError(c, err)
		return
	}
	response.Success(c, status)
}

func (h *ServiceCenterHandler) CommitAndPushLocalGitHubRepository(c *gin.Context) {
	startedAt := adminAuditStartedAt()
	if h == nil || h.githubRepositoryBindingService == nil {
		apierror.RespondInternalError(c, errors.New("GitHub repository binding service is not configured"))
		return
	}
	bindingID, err := parseUintParam(c, "binding_id", "invalid GitHub repository binding ID")
	if err != nil {
		return
	}
	var input struct {
		CommitMessage string `json:"commit_message"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		apierror.RespondBadRequest(c, err.Error())
		return
	}
	status, err := h.githubRepositoryBindingService.CommitAndPushLocalGitHubRepositoryChanges(
		c.Request.Context(),
		bindingID,
		input.CommitMessage,
	)
	if err != nil {
		h.recordGitHubRepositoryBindingAudit(c, adminAuditEvent{
			StartedAt:    startedAt,
			Action:       adminAuditActionUpdate,
			Resource:     adminAuditResourceServiceGitHubLocalRepository,
			ResourceID:   bindingID,
			Status:       adminAuditStatusFailed,
			ErrorMessage: err.Error(),
			Changes:      gin.H{"commit_message": input.CommitMessage},
		})
		h.respondGitHubRepositoryBindingError(c, err)
		return
	}
	h.recordGitHubRepositoryBindingAudit(c, adminAuditEvent{
		StartedAt:  startedAt,
		Action:     adminAuditActionUpdate,
		Resource:   adminAuditResourceServiceGitHubLocalRepository,
		ResourceID: bindingID,
		Status:     adminAuditStatusSuccess,
		Changes:    gin.H{"commit_message": input.CommitMessage, "pushed": true},
		NewValue:   gin.H{"pushed": true, "ahead_commits": status.AheadCommits},
	})
	response.Success(c, status)
}

func (h *ServiceCenterHandler) recordGitHubRepositoryBindingAudit(c *gin.Context, event adminAuditEvent) {
	if h == nil {
		return
	}
	_ = recordAdminAudit(h.auditService, c, event)
}

func (h *ServiceCenterHandler) respondGitHubRepositoryBindingError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrInvalidGitHubRepositoryBinding) ||
		errors.Is(err, service.ErrInvalidOpsConnectorEnvironment) ||
		errors.Is(err, service.ErrInvalidGitHubLocalRepositoryCommitMessage) {
		apierror.RespondBadRequest(c, err.Error())
		return
	}
	if errors.Is(err, service.ErrGitHubLocalRepositoryPushUnavailable) {
		apierror.RespondConflict(c, err.Error())
		return
	}
	if repository.IsRecordNotFound(err) {
		apierror.RespondNotFound(c, "GitHub repository binding target")
		return
	}
	apierror.RespondInternalError(c, err)
}

func serviceCenterGitHubRuntimeEnvironment() string {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SERVER_MODE"))) {
	case "debug", "dev", "development", "local":
		return ops.ConnectorEnvironmentLocal
	case ops.ConnectorEnvironmentStaging:
		return ops.ConnectorEnvironmentStaging
	case ops.ConnectorEnvironmentTest:
		return ops.ConnectorEnvironmentTest
	default:
		return ops.ConnectorEnvironmentProduction
	}
}

func (h *ServiceCenterHandler) Cloudflare(c *gin.Context) {
	environment := strings.TrimSpace(c.Query("environment"))
	if h == nil || h.connectorService == nil || h.liveDomainConfigurationReader == nil {
		apierror.RespondInternalError(c, errors.New("live Cloudflare configuration reader is not configured"))
		return
	}
	connectors, err := h.connectorService.ListForEnvironment(environment)
	if err != nil {
		h.respondResourceError(c, err)
		return
	}
	cloudflareConnectors := filterServiceConnectors(connectors, ops.ConnectorProviderCloudflare)
	liveConfiguration, err := h.liveDomainConfigurationReader.ReadLiveProviderDomainConfiguration(
		c.Request.Context(),
		environment,
		ops.ConnectorProviderCloudflare,
	)
	if err != nil {
		h.respondResourceError(c, err)
		return
	}

	liveConnectionsByID := make(map[uint]service.LiveDomainSourceConnection, len(liveConfiguration.Connections))
	for _, connection := range liveConfiguration.Connections {
		liveConnectionsByID[connection.ID] = connection
	}
	serviceConnections := make([]serviceCenterCloudflareConnection, 0, len(cloudflareConnectors))
	readableConnectionCount := 0
	credentialConfiguredCount := 0
	attentionCount := 0
	for _, connector := range cloudflareConnectors {
		connection := serviceCenterCloudflareConnection{ConnectorView: connector}
		if liveConnection, exists := liveConnectionsByID[connector.ID]; exists {
			connection.ReaderSupported = liveConnection.ReaderSupported
			connection.ReadError = liveConnection.ReadError
		} else {
			connection.ReadError = "Cloudflare 实时读取状态缺失"
		}
		if connector.CredentialConfigured {
			credentialConfiguredCount++
		}
		if connector.Status == ops.ConnectorStatusPending || connector.Status == ops.ConnectorStatusError {
			attentionCount++
		}
		if connector.Enabled && connector.CredentialConfigured && connection.ReadError == "" && connection.ReaderSupported {
			readableConnectionCount++
		}
		if connection.ReadError != "" || !connection.ReaderSupported {
			attentionCount++
		}
		serviceConnections = append(serviceConnections, connection)
	}
	recordCount := 0
	for _, zone := range liveConfiguration.Zones {
		recordCount += len(zone.Records)
		if len(zone.ReadErrors) > 0 {
			attentionCount++
		}
	}

	response.Success(c, gin.H{
		"environment":                 environment,
		"generated_at":                liveConfiguration.GeneratedAt,
		"connections":                 serviceConnections,
		"zones":                       liveConfiguration.Zones,
		"connection_count":            len(cloudflareConnectors),
		"active_connection_count":     countActiveServiceConnections(cloudflareConnectors),
		"credential_configured_count": credentialConfiguredCount,
		"readable_connection_count":   readableConnectionCount,
		"record_count":                recordCount,
		"zone_count":                  len(liveConfiguration.Zones),
		"attention_count":             attentionCount,
	})
}

func (h *ServiceCenterHandler) StartGitHubOAuth(c *gin.Context) {
	if h == nil || h.connectorHandler == nil || h.connectorHandler.oauthService == nil {
		apierror.RespondInternalError(c, errors.New("GitHub OAuth service is not configured"))
		return
	}
	userID, ok := currentOpsConnectorUserID(c)
	if !ok {
		return
	}

	var req struct {
		ConnectorID *uint  `json:"connector_id"`
		Environment string `json:"environment"`
		ReturnPath  string `json:"return_path"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.RespondBadRequest(c, err.Error())
		return
	}
	if strings.TrimSpace(req.Environment) == "" {
		req.Environment = serviceCenterGitHubRuntimeEnvironment()
		if req.Environment == ops.ConnectorEnvironmentLocal && h.connectorService != nil {
			localConnectors, connectorErr := h.connectorService.ListForEnvironment(req.Environment)
			if connectorErr == nil && len(filterServiceConnectors(localConnectors, ops.ConnectorProviderGitHub)) == 0 {
				productionConnectors, productionErr := h.connectorService.ListForEnvironment(ops.ConnectorEnvironmentProduction)
				if productionErr == nil && len(filterServiceConnectors(productionConnectors, ops.ConnectorProviderGitHub)) > 0 {
					req.Environment = ops.ConnectorEnvironmentProduction
				}
			}
		}
	}

	result, err := h.connectorHandler.oauthService.Start(c.Request.Context(), userID, service.OpsConnectorOAuthStartInput{
		Provider:    ops.ConnectorProviderGitHub,
		ConnectorID: req.ConnectorID,
		Environment: req.Environment,
		ReturnPath:  req.ReturnPath,
	})
	if err != nil {
		respondOpsConnectorOAuthError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *ServiceCenterHandler) TestGitHubConnection(c *gin.Context) {
	if h == nil || h.connectorService == nil || h.connectorHandler == nil {
		apierror.RespondInternalError(c, errors.New("GitHub connector service is not configured"))
		return
	}
	id, err := parseUintParam(c, "id", "invalid connector id")
	if err != nil {
		return
	}
	connector, err := h.connectorService.Get(id)
	if err != nil {
		respondOpsConnectorError(c, err)
		return
	}
	if connector.Provider != ops.ConnectorProviderGitHub && connector.Provider != ops.ConnectorProviderGHCR {
		apierror.RespondError(c, http.StatusNotFound, "service_not_found", "GitHub connection was not found")
		return
	}
	h.connectorHandler.Test(c)
}

func (h *ServiceCenterHandler) StartCloudflareOAuth(c *gin.Context) {
	if h == nil || h.connectorHandler == nil || h.connectorHandler.oauthService == nil {
		apierror.RespondInternalError(c, errors.New("Cloudflare OAuth service is not configured"))
		return
	}
	userID, ok := currentOpsConnectorUserID(c)
	if !ok {
		return
	}

	var req struct {
		ConnectorID *uint  `json:"connector_id"`
		Environment string `json:"environment"`
		ReturnPath  string `json:"return_path"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.RespondBadRequest(c, err.Error())
		return
	}

	result, err := h.connectorHandler.oauthService.Start(c.Request.Context(), userID, service.OpsConnectorOAuthStartInput{
		Provider:    ops.ConnectorProviderCloudflare,
		ConnectorID: req.ConnectorID,
		Environment: req.Environment,
		ReturnPath:  req.ReturnPath,
	})
	if err != nil {
		respondOpsConnectorOAuthError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *ServiceCenterHandler) TestCloudflareConnection(c *gin.Context) {
	if h == nil || h.connectorService == nil || h.connectorHandler == nil {
		apierror.RespondInternalError(c, errors.New("Cloudflare connector service is not configured"))
		return
	}
	id, err := parseUintParam(c, "id", "invalid connector id")
	if err != nil {
		return
	}
	connector, err := h.connectorService.Get(id)
	if err != nil {
		respondOpsConnectorError(c, err)
		return
	}
	if connector.Provider != ops.ConnectorProviderCloudflare {
		apierror.RespondError(c, http.StatusNotFound, "service_not_found", "Cloudflare connection was not found")
		return
	}
	h.connectorHandler.Test(c)
}

func (h *ServiceCenterHandler) GetCloudflareCacheRules(c *gin.Context) {
	connectorID, zone, ok := serviceCenterCacheRuleTarget(c)
	if !ok {
		return
	}
	if h == nil || h.cacheRulesService == nil {
		apierror.RespondInternalError(c, errors.New("Cloudflare cache rules service is not configured"))
		return
	}
	result, err := h.cacheRulesService.Get(c.Request.Context(), connectorID, zone)
	if err != nil {
		h.respondCacheRulesError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *ServiceCenterHandler) UpdateCloudflareCacheRuleEnabled(c *gin.Context) {
	startedAt := adminAuditStartedAt()
	connectorID, zone, ok := serviceCenterCacheRuleTarget(c)
	if !ok {
		return
	}
	ruleID := strings.TrimSpace(c.Param("rule_id"))
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.recordCloudflareCacheRuleAudit(c, adminAuditEvent{
			StartedAt:    startedAt,
			Action:       adminAuditActionUpdate,
			Resource:     adminAuditResourceServiceCloudflareCacheRule,
			ResourceID:   connectorID,
			Status:       adminAuditStatusFailed,
			ErrorMessage: err.Error(),
			Changes:      gin.H{"zone": zone, "rule_id": ruleID},
		})
		apierror.RespondBadRequest(c, err.Error())
		return
	}
	if h == nil || h.cacheRulesService == nil {
		err := errors.New("Cloudflare cache rules service is not configured")
		h.recordCloudflareCacheRuleAudit(c, adminAuditEvent{
			StartedAt:    startedAt,
			Action:       adminAuditActionUpdate,
			Resource:     adminAuditResourceServiceCloudflareCacheRule,
			ResourceID:   connectorID,
			Status:       adminAuditStatusFailed,
			ErrorMessage: err.Error(),
			Changes:      gin.H{"zone": zone, "rule_id": ruleID, "enabled": req.Enabled},
		})
		apierror.RespondInternalError(c, err)
		return
	}
	result, err := h.cacheRulesService.SetRuleEnabled(c.Request.Context(), connectorID, zone, ruleID, req.Enabled)
	if err != nil {
		h.recordCloudflareCacheRuleAudit(c, adminAuditEvent{
			StartedAt:    startedAt,
			Action:       adminAuditActionUpdate,
			Resource:     adminAuditResourceServiceCloudflareCacheRule,
			ResourceID:   connectorID,
			Status:       adminAuditStatusFailed,
			ErrorMessage: err.Error(),
			Changes:      gin.H{"zone": zone, "rule_id": ruleID, "enabled": req.Enabled},
		})
		h.respondCacheRulesError(c, err)
		return
	}
	h.recordCloudflareCacheRuleAudit(c, adminAuditEvent{
		StartedAt:  startedAt,
		Action:     adminAuditActionUpdate,
		Resource:   adminAuditResourceServiceCloudflareCacheRule,
		ResourceID: connectorID,
		Status:     adminAuditStatusSuccess,
		Changes:    gin.H{"zone": zone, "rule_id": ruleID, "enabled": req.Enabled},
		NewValue:   result,
	})
	response.Success(c, result)
}
