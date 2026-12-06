package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"commerce-platform/internal/domain/ops"
)

type liveDomainConnectionLister interface {
	ListForEnvironment(string) ([]ops.ConnectorView, error)
}

type cloudflareLiveZoneReadClient interface {
	CloudflareRead(context.Context, uint, string, url.Values, interface{}) (int, error)
}

type ReadOnlyDomainConfigurationProvider interface {
	DomainConfigurationProviderName() string
	ReadDomainConfiguration(context.Context, ops.ConnectorView) ([]LiveDomainZoneConfiguration, error)
}

type LiveDomainConfigurationReader struct {
	connectionLister             liveDomainConnectionLister
	serverRouteReader            *ReadOnlyServerCaddyRouteReader
	domainConfigurationProviders map[string]ReadOnlyDomainConfigurationProvider
}

type cloudflareDomainConfigurationProvider struct {
	readClient cloudflareLiveZoneReadClient
}

type LiveDomainConfigurationSnapshot struct {
	Environment          string                        `json:"environment"`
	GeneratedAt          time.Time                     `json:"generated_at"`
	Connections          []LiveDomainSourceConnection  `json:"connections"`
	Zones                []LiveDomainZoneConfiguration `json:"zones"`
	ServerRouteAvailable bool                          `json:"server_route_available"`
	ServerRouteContent   string                        `json:"server_route_content,omitempty"`
	ServerRouteReadError string                        `json:"server_route_read_error,omitempty"`
}

type LiveDomainSourceConnection struct {
	ID                   uint   `json:"id"`
	Name                 string `json:"name"`
	Provider             string `json:"provider"`
	Environment          string `json:"environment"`
	Status               string `json:"status"`
	Enabled              bool   `json:"enabled"`
	CredentialConfigured bool   `json:"credential_configured"`
	ReaderSupported      bool   `json:"reader_supported"`
	ReadError            string `json:"read_error,omitempty"`
}

type LiveDomainZoneConfiguration struct {
	ID          string                `json:"id"`
	Name        string                `json:"name"`
	Provider    string                `json:"provider"`
	AccountID   string                `json:"account_id,omitempty"`
	Environment string                `json:"environment"`
	Status      string                `json:"status"`
	ConnectorID uint                  `json:"connector_id"`
	Connector   string                `json:"connector_name"`
	SSLMode     string                `json:"ssl_mode"`
	Records     []LiveDomainDNSRecord `json:"records"`
	ReadErrors  []string              `json:"read_errors"`
}

type LiveDomainDNSRecord struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
	Proxied bool   `json:"proxied"`
}

type cloudflareLiveZoneListResponse struct {
	Result     []cloudflareLiveZoneRemote `json:"result"`
	ResultInfo cloudflareLiveResultInfo   `json:"result_info"`
}

type cloudflareLiveZoneRemote struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	Account struct {
		ID string `json:"id"`
	} `json:"account"`
}

type cloudflareLiveDNSRecordListResponse struct {
	Result     []cloudflareLiveDNSRecordRemote `json:"result"`
	ResultInfo cloudflareLiveResultInfo        `json:"result_info"`
}

type cloudflareLiveDNSRecordRemote struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
	Proxied bool   `json:"proxied"`
}

type cloudflareLiveResultInfo struct {
	TotalPages int `json:"total_pages"`
}

type cloudflareLiveSSLSettingResponse struct {
	Value string `json:"value"`
}

func NewLiveDomainConfigurationReader(
	connectionLister liveDomainConnectionLister,
	serverRouteReaders ...*ReadOnlyServerCaddyRouteReader,
) *LiveDomainConfigurationReader {
	reader := &LiveDomainConfigurationReader{
		connectionLister:             connectionLister,
		domainConfigurationProviders: map[string]ReadOnlyDomainConfigurationProvider{},
	}
	if len(serverRouteReaders) > 0 {
		reader.serverRouteReader = serverRouteReaders[0]
	}
	if cloudflareClient, ok := connectionLister.(cloudflareLiveZoneReadClient); ok {
		_ = reader.RegisterDomainConfigurationProvider(&cloudflareDomainConfigurationProvider{
			readClient: cloudflareClient,
		})
	}
	return reader
}

func (reader *LiveDomainConfigurationReader) RegisterDomainConfigurationProvider(
	provider ReadOnlyDomainConfigurationProvider,
) error {
	if reader == nil || provider == nil {
		return errors.New("domain configuration provider is required")
	}
	name := strings.TrimSpace(provider.DomainConfigurationProviderName())
	if name == "" {
		return errors.New("domain configuration provider name is required")
	}
	if reader.domainConfigurationProviders == nil {
		reader.domainConfigurationProviders = map[string]ReadOnlyDomainConfigurationProvider{}
	}
	reader.domainConfigurationProviders[name] = provider
	return nil
}

func (reader *LiveDomainConfigurationReader) ReadLiveDomainConfiguration(
	ctx context.Context,
	environment string,
) (*LiveDomainConfigurationSnapshot, error) {
	return reader.readLiveDomainConfiguration(ctx, environment, "", true)
}

func (reader *LiveDomainConfigurationReader) ReadLiveProviderDomainConfiguration(
	ctx context.Context,
	environment string,
	provider string,
) (*LiveDomainConfigurationSnapshot, error) {
	provider = strings.TrimSpace(provider)
	if provider == "" {
		return nil, errors.New("domain configuration provider is required")
	}
	return reader.readLiveDomainConfiguration(ctx, environment, provider, false)
}

func (reader *LiveDomainConfigurationReader) readLiveDomainConfiguration(
	ctx context.Context,
	environment string,
	providerFilter string,
	readServerRoute bool,
) (*LiveDomainConfigurationSnapshot, error) {
	if reader == nil || reader.connectionLister == nil {
		return nil, errors.New("live domain configuration reader is not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	environment = strings.TrimSpace(environment)
	connectors, err := reader.connectionLister.ListForEnvironment(environment)
	if err != nil {
		return nil, fmt.Errorf("list provider connections: %w", err)
	}

	snapshot := &LiveDomainConfigurationSnapshot{
		Environment: environment,
		GeneratedAt: time.Now().UTC(),
		Connections: []LiveDomainSourceConnection{},
		Zones:       []LiveDomainZoneConfiguration{},
	}
	if readServerRoute {
		if reader.serverRouteReader == nil {
			snapshot.ServerRouteReadError = ErrReadOnlyServerCaddyRouteNotConfigured.Error()
		} else {
			snapshot.ServerRouteContent, err = reader.serverRouteReader.ReadConfiguredServerCaddyRoute(ctx)
			if err != nil {
				snapshot.ServerRouteReadError = err.Error()
			} else {
				snapshot.ServerRouteAvailable = true
			}
		}
	}
	for _, connector := range connectors {
		if connector.Provider == ops.ConnectorProviderGitHub || connector.Provider == ops.ConnectorProviderGHCR {
			continue
		}
		if providerFilter != "" && connector.Provider != providerFilter {
			continue
		}
		provider, readerSupported := reader.domainConfigurationProviders[connector.Provider]
		connection := LiveDomainSourceConnection{
			ID:                   connector.ID,
			Name:                 connector.Name,
			Provider:             connector.Provider,
			Environment:          connector.Environment,
			Status:               connector.Status,
			Enabled:              connector.Enabled,
			CredentialConfigured: connector.CredentialConfigured,
			ReaderSupported:      readerSupported,
		}
		snapshot.Connections = append(snapshot.Connections, connection)

		connectionIndex := len(snapshot.Connections) - 1
		switch {
		case !connector.Enabled:
			snapshot.Connections[connectionIndex].ReadError = "连接器已停用"
			continue
		case !connector.CredentialConfigured:
			snapshot.Connections[connectionIndex].ReadError = "尚未配置服务商凭据"
			continue
		case !readerSupported:
			snapshot.Connections[connectionIndex].ReadError = "此服务商尚未接入域名配置读取接口"
			continue
		}

		zones, zoneErr := provider.ReadDomainConfiguration(ctx, connector)
		snapshot.Zones = append(snapshot.Zones, zones...)
		if zoneErr != nil {
			snapshot.Connections[connectionIndex].ReadError = zoneErr.Error()
		}
	}

	sort.Slice(snapshot.Zones, func(i, j int) bool {
		left := strings.ToLower(snapshot.Zones[i].Name)
		right := strings.ToLower(snapshot.Zones[j].Name)
		if left == right {
			return snapshot.Zones[i].ConnectorID < snapshot.Zones[j].ConnectorID
		}
		return left < right
	})
	return snapshot, nil
}

func (provider *cloudflareDomainConfigurationProvider) DomainConfigurationProviderName() string {
	return ops.ConnectorProviderCloudflare
}

func (provider *cloudflareDomainConfigurationProvider) ReadDomainConfiguration(
	ctx context.Context,
	connector ops.ConnectorView,
) ([]LiveDomainZoneConfiguration, error) {
	return provider.readCloudflareZonesForConnection(ctx, connector)
}

func (provider *cloudflareDomainConfigurationProvider) readCloudflareZonesForConnection(
	ctx context.Context,
	connector ops.ConnectorView,
) ([]LiveDomainZoneConfiguration, error) {
	zones, err := provider.readAllCloudflareZones(ctx, connector.ID)
	if err != nil {
		return nil, err
	}

	result := make([]LiveDomainZoneConfiguration, 0, len(zones))
	for _, zone := range zones {
		if strings.TrimSpace(zone.ID) == "" || strings.TrimSpace(zone.Name) == "" {
			continue
		}
		current := LiveDomainZoneConfiguration{
			ID:          strings.TrimSpace(zone.ID),
			Name:        strings.TrimSpace(zone.Name),
			Provider:    connector.Provider,
			AccountID:   strings.TrimSpace(zone.Account.ID),
			Environment: connector.Environment,
			Status:      strings.TrimSpace(zone.Status),
			ConnectorID: connector.ID,
			Connector:   connector.Name,
			Records:     []LiveDomainDNSRecord{},
			ReadErrors:  []string{},
		}
		current.Records, err = provider.readAllCloudflareDNSRecords(ctx, connector.ID, current.ID)
		if err != nil {
			current.ReadErrors = append(current.ReadErrors, err.Error())
		}
		current.SSLMode, err = provider.readCloudflareZoneSSLMode(ctx, connector.ID, current.ID)
		if err != nil {
			current.ReadErrors = append(current.ReadErrors, err.Error())
		}
		result = append(result, current)
	}
	return result, nil
}

func (provider *cloudflareDomainConfigurationProvider) readAllCloudflareZones(
	ctx context.Context,
	connectorID uint,
) ([]cloudflareLiveZoneRemote, error) {
	const pageSize = 50
	const maximumPages = 100
	result := make([]cloudflareLiveZoneRemote, 0)
	for page := 1; page <= maximumPages; page++ {
		var response cloudflareLiveZoneListResponse
		_, err := provider.readClient.CloudflareRead(
			ctx,
			connectorID,
			"/zones",
			url.Values{
				"page":     []string{fmt.Sprintf("%d", page)},
				"per_page": []string{fmt.Sprintf("%d", pageSize)},
			},
			&response,
		)
		if err != nil {
			return result, fmt.Errorf("读取 Cloudflare Zone 失败：%w", err)
		}
		result = append(result, response.Result...)
		if page >= response.ResultInfo.TotalPages || len(response.Result) == 0 {
			return result, nil
		}
	}
	return result, errors.New("读取 Cloudflare Zone 时超过分页上限")
}

func (provider *cloudflareDomainConfigurationProvider) readAllCloudflareDNSRecords(
	ctx context.Context,
	connectorID uint,
	zoneID string,
) ([]LiveDomainDNSRecord, error) {
	const pageSize = 100
	const maximumPages = 100
	result := make([]LiveDomainDNSRecord, 0)
	for page := 1; page <= maximumPages; page++ {
		var response cloudflareLiveDNSRecordListResponse
		_, err := provider.readClient.CloudflareRead(
			ctx,
			connectorID,
			"/zones/"+url.PathEscape(zoneID)+"/dns_records",
			url.Values{
				"page":     []string{fmt.Sprintf("%d", page)},
				"per_page": []string{fmt.Sprintf("%d", pageSize)},
			},
			&response,
		)
		if err != nil {
			return result, fmt.Errorf("读取 DNS 记录失败：%w", err)
		}
		for _, record := range response.Result {
			result = append(result, LiveDomainDNSRecord{
				ID:      strings.TrimSpace(record.ID),
				Name:    strings.TrimSpace(record.Name),
				Type:    strings.TrimSpace(record.Type),
				Content: strings.TrimSpace(record.Content),
				Proxied: record.Proxied,
			})
		}
		if page >= response.ResultInfo.TotalPages || len(response.Result) == 0 {
			sort.Slice(result, func(i, j int) bool {
				if result[i].Name == result[j].Name {
					return result[i].Type < result[j].Type
				}
				return result[i].Name < result[j].Name
			})
			return result, nil
		}
	}
	return result, errors.New("DNS 记录超过单次读取页数上限")
}

func (provider *cloudflareDomainConfigurationProvider) readCloudflareZoneSSLMode(
	ctx context.Context,
	connectorID uint,
	zoneID string,
) (string, error) {
	var setting cloudflareLiveSSLSettingResponse
	_, err := provider.readClient.CloudflareRead(
		ctx,
		connectorID,
		"/zones/"+url.PathEscape(zoneID)+"/settings/ssl",
		nil,
		&setting,
	)
	if err != nil {
		return "", fmt.Errorf("读取 SSL 模式失败：%w", err)
	}
	return strings.TrimSpace(setting.Value), nil
}
