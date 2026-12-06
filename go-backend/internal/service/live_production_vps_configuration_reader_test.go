package service

import (
	"context"
	"encoding/json"
	"net/url"
	"testing"

	"commerce-platform/internal/domain/ops"
)

type liveProductionVPSTestConnectorSource struct {
	connectors     []ops.ConnectorView
	requestedEnv   string
	requestedPaths []string
	response       string
}

func (source *liveProductionVPSTestConnectorSource) ListForEnvironment(environment string) ([]ops.ConnectorView, error) {
	source.requestedEnv = environment
	return source.connectors, nil
}

func (source *liveProductionVPSTestConnectorSource) HostingerRead(
	_ context.Context,
	connectorID uint,
	path string,
	query url.Values,
	target interface{},
) (int, error) {
	source.requestedPaths = append(source.requestedPaths, path)
	if connectorID != 10 || len(query) != 0 {
		return 0, nil
	}
	return 200, json.Unmarshal([]byte(source.response), target)
}

func TestLiveProductionVPSConfigurationReaderReadsProviderInstances(t *testing.T) {
	source := &liveProductionVPSTestConnectorSource{
		connectors: []ops.ConnectorView{{
			ID:                   10,
			Name:                 "Hostinger Production",
			Provider:             ops.ConnectorProviderHostinger,
			Environment:          ops.ConnectorEnvironmentProduction,
			Enabled:              true,
			CredentialConfigured: true,
		}},
		response: `[{"id":123,"hostname":"web-prod","state":"running","data_center_id":2,"plan":{"name":"KVM 2"},"ipv4":[{"address":"203.0.113.12"}],"template":{"name":"Ubuntu 24.04"}}]`,
	}
	reader := NewLiveProductionVPSConfigurationReader(source)

	snapshot, err := reader.ReadProductionVPSConfiguration(context.Background())
	if err != nil {
		t.Fatalf("ReadProductionVPSConfiguration() error = %v", err)
	}
	if source.requestedEnv != ops.ConnectorEnvironmentProduction {
		t.Fatalf("provider environment = %q, want production", source.requestedEnv)
	}
	if len(source.requestedPaths) != 1 || source.requestedPaths[0] != "/api/vps/v1/virtual-machines" {
		t.Fatalf("Hostinger reads = %#v, want one read-only VPS list request", source.requestedPaths)
	}
	if len(snapshot.Instances) != 1 {
		t.Fatalf("instance count = %d, want 1", len(snapshot.Instances))
	}
	instance := snapshot.Instances[0]
	if instance.ID != "123" || instance.Name != "web-prod" || instance.Plan != "KVM 2" ||
		instance.RemoteState != "running" || instance.ObservedStatus != ops.VPSObservedHealthy ||
		instance.IPv4 != "203.0.113.12" || instance.OperatingSystem != "Ubuntu 24.04" {
		t.Fatalf("live VPS instance = %#v", instance)
	}
}
