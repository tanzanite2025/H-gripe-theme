package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"commerce-platform/internal/domain/ops"
)

type ReadOnlyVPSConfigurationProvider interface {
	VPSConfigurationProviderName() string
	ReadVPSInstances(context.Context, ops.ConnectorView) ([]LiveVPSInstance, error)
}

type liveProductionVPSConnectorSource interface {
	ListForEnvironment(string) ([]ops.ConnectorView, error)
	HostingerRead(context.Context, uint, string, url.Values, interface{}) (int, error)
}

type LiveProductionVPSConfigurationReader struct {
	connectorService liveProductionVPSConnectorSource
	providers        map[string]ReadOnlyVPSConfigurationProvider
}

type LiveVPSConfigurationSnapshot struct {
	Environment string                      `json:"environment"`
	GeneratedAt time.Time                   `json:"generated_at"`
	Connections []LiveVPSProviderConnection `json:"connections"`
	Instances   []LiveVPSInstance           `json:"instances"`
}

type LiveVPSProviderConnection struct {
	ID                   uint   `json:"id"`
	Name                 string `json:"name"`
	Provider             string `json:"provider"`
	Enabled              bool   `json:"enabled"`
	CredentialConfigured bool   `json:"credential_configured"`
	ReaderSupported      bool   `json:"reader_supported"`
	ReadError            string `json:"read_error,omitempty"`
}

type LiveVPSInstance struct {
	ID              string `json:"id"`
	Provider        string `json:"provider"`
	ProviderName    string `json:"provider_name"`
	Name            string `json:"name"`
	Hostname        string `json:"hostname"`
	IPv4            string `json:"ipv4"`
	Plan            string `json:"plan"`
	Region          string `json:"region"`
	OperatingSystem string `json:"operating_system"`
	RemoteState     string `json:"remote_state"`
	ObservedStatus  string `json:"observed_status"`
}

func NewLiveProductionVPSConfigurationReader(
	connectorService liveProductionVPSConnectorSource,
	additionalProviders ...ReadOnlyVPSConfigurationProvider,
) *LiveProductionVPSConfigurationReader {
	reader := &LiveProductionVPSConfigurationReader{
		connectorService: connectorService,
		providers:        map[string]ReadOnlyVPSConfigurationProvider{},
	}
	if connectorService != nil {
		_ = reader.RegisterVPSConfigurationProvider(&hostingerVPSConfigurationProvider{
			connectorService: connectorService,
		})
	}
	for _, provider := range additionalProviders {
		_ = reader.RegisterVPSConfigurationProvider(provider)
	}
	return reader
}

func (reader *LiveProductionVPSConfigurationReader) RegisterVPSConfigurationProvider(
	provider ReadOnlyVPSConfigurationProvider,
) error {
	if reader == nil || provider == nil {
		return errors.New("VPS configuration provider is required")
	}
	name := strings.TrimSpace(provider.VPSConfigurationProviderName())
	if name == "" {
		return errors.New("VPS configuration provider name is required")
	}
	if reader.providers == nil {
		reader.providers = map[string]ReadOnlyVPSConfigurationProvider{}
	}
	reader.providers[name] = provider
	return nil
}

func (reader *LiveProductionVPSConfigurationReader) ReadProductionVPSConfiguration(
	ctx context.Context,
) (*LiveVPSConfigurationSnapshot, error) {
	if reader == nil || reader.connectorService == nil {
		return nil, errors.New("production VPS configuration reader is not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	connectors, err := reader.connectorService.ListForEnvironment(ops.ConnectorEnvironmentProduction)
	if err != nil {
		return nil, fmt.Errorf("list production provider connections: %w", err)
	}
	snapshot := &LiveVPSConfigurationSnapshot{
		Environment: ops.ConnectorEnvironmentProduction,
		GeneratedAt: time.Now().UTC(),
		Connections: []LiveVPSProviderConnection{},
		Instances:   []LiveVPSInstance{},
	}
	for _, connector := range connectors {
		if connector.Provider == ops.ConnectorProviderCloudflare ||
			connector.Provider == ops.ConnectorProviderGitHub ||
			connector.Provider == ops.ConnectorProviderGHCR {
			continue
		}
		provider, readerSupported := reader.providers[connector.Provider]
		connection := LiveVPSProviderConnection{
			ID:                   connector.ID,
			Name:                 connector.Name,
			Provider:             connector.Provider,
			Enabled:              connector.Enabled,
			CredentialConfigured: connector.CredentialConfigured,
			ReaderSupported:      readerSupported,
		}
		snapshot.Connections = append(snapshot.Connections, connection)
		connectionIndex := len(snapshot.Connections) - 1
		switch {
		case !connector.Enabled:
			snapshot.Connections[connectionIndex].ReadError = "连接器已停用"
		case !connector.CredentialConfigured:
			snapshot.Connections[connectionIndex].ReadError = "尚未配置服务商凭据"
		case !readerSupported:
			snapshot.Connections[connectionIndex].ReadError = "此服务商尚未接入 VPS 实例读取接口"
		default:
			instances, readErr := provider.ReadVPSInstances(ctx, connector)
			snapshot.Instances = append(snapshot.Instances, instances...)
			if readErr != nil {
				snapshot.Connections[connectionIndex].ReadError = readErr.Error()
			}
		}
	}
	return snapshot, nil
}

type hostingerVPSConfigurationProvider struct {
	connectorService liveProductionVPSConnectorSource
}

func (provider *hostingerVPSConfigurationProvider) VPSConfigurationProviderName() string {
	return ops.ConnectorProviderHostinger
}

func (provider *hostingerVPSConfigurationProvider) ReadVPSInstances(
	ctx context.Context,
	connector ops.ConnectorView,
) ([]LiveVPSInstance, error) {
	if provider == nil || provider.connectorService == nil {
		return nil, errors.New("no configuration for the Hostinger VPS reader")
	}
	var virtualMachines []hostingerVirtualMachine
	_, err := provider.connectorService.HostingerRead(
		ctx,
		connector.ID,
		"/api/vps/v1/virtual-machines",
		url.Values{},
		&virtualMachines,
	)
	if err != nil {
		return nil, fmt.Errorf("读取 Hostinger VPS 列表失败：%w", err)
	}

	instances := make([]LiveVPSInstance, 0, len(virtualMachines))
	for _, virtualMachine := range virtualMachines {
		if virtualMachine.ID == 0 {
			continue
		}
		resourceID := strconv.FormatUint(uint64(virtualMachine.ID), 10)
		instances = append(instances, LiveVPSInstance{
			ID:              resourceID,
			Provider:        connector.Provider,
			ProviderName:    connector.Name,
			Name:            hostingerFirstNonEmpty(virtualMachine.Hostname, "VPS "+resourceID),
			Hostname:        strings.TrimSpace(virtualMachine.Hostname),
			IPv4:            firstHostingerIPv4(virtualMachine.IPv4),
			Plan:            strings.TrimSpace(virtualMachine.Plan.Value),
			Region:          liveHostingerDataCenter(virtualMachine.DataCenterID),
			OperatingSystem: liveHostingerOperatingSystem(virtualMachine.Template),
			RemoteState:     strings.TrimSpace(virtualMachine.State),
			ObservedStatus:  hostingerVPSObservedStatus(virtualMachine.State),
		})
	}
	return instances, nil
}

func liveHostingerDataCenter(dataCenterID *uint) string {
	if dataCenterID == nil || *dataCenterID == 0 {
		return ""
	}
	return fmt.Sprintf("数据中心 %d", *dataCenterID)
}

func liveHostingerOperatingSystem(template *hostingerTemplate) string {
	if template == nil {
		return ""
	}
	return strings.TrimSpace(template.Name)
}
