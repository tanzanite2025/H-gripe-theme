package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"testing"

	"commerce-platform/internal/domain/ops"
)

type cloudflareLiveConfigurationTestResponse struct {
	body string
	err  error
}

type additionalLiveDomainConfigurationTestProvider struct{}

func (additionalLiveDomainConfigurationTestProvider) DomainConfigurationProviderName() string {
	return ops.ConnectorProviderOther
}

func (additionalLiveDomainConfigurationTestProvider) ReadDomainConfiguration(
	_ context.Context,
	connector ops.ConnectorView,
) ([]LiveDomainZoneConfiguration, error) {
	return []LiveDomainZoneConfiguration{{
		ID:          "other-zone-1",
		Name:        "example.net",
		Provider:    connector.Provider,
		Environment: connector.Environment,
		ConnectorID: connector.ID,
		Connector:   connector.Name,
		Records:     []LiveDomainDNSRecord{{ID: "record-1", Name: "www.example.net", Type: "A", Content: "203.0.113.9"}},
		ReadErrors:  []string{},
	}}, nil
}

type cloudflareLiveConfigurationTestClient struct {
	connectors []ops.ConnectorView
	responses  map[string]cloudflareLiveConfigurationTestResponse
	calls      []string
}

func (client *cloudflareLiveConfigurationTestClient) ListForEnvironment(string) ([]ops.ConnectorView, error) {
	return client.connectors, nil
}

func (client *cloudflareLiveConfigurationTestClient) CloudflareRead(
	_ context.Context,
	_ uint,
	path string,
	_ url.Values,
	target interface{},
) (int, error) {
	client.calls = append(client.calls, path)
	response, exists := client.responses[path]
	if !exists {
		return 0, errors.New("unexpected Cloudflare read: " + path)
	}
	if response.err != nil {
		return 0, response.err
	}
	if target != nil && response.body != "" {
		if err := json.Unmarshal([]byte(response.body), target); err != nil {
			return 0, err
		}
	}
	return 200, nil
}

func TestLiveDomainConfigurationReaderReturnsConnectedCloudflareState(t *testing.T) {
	client := &cloudflareLiveConfigurationTestClient{
		connectors: []ops.ConnectorView{{
			ID:                   12,
			Name:                 "Live Cloudflare",
			Provider:             ops.ConnectorProviderCloudflare,
			Environment:          ops.ConnectorEnvironmentProduction,
			Status:               ops.ConnectorStatusActive,
			Enabled:              true,
			CredentialConfigured: true,
		}, {
			ID:                   18,
			Name:                 "Hostinger Production",
			Provider:             ops.ConnectorProviderHostinger,
			Environment:          ops.ConnectorEnvironmentProduction,
			Status:               ops.ConnectorStatusPending,
			Enabled:              true,
			CredentialConfigured: false,
		}},
		responses: map[string]cloudflareLiveConfigurationTestResponse{
			"/zones": {
				body: `{"result":[{"id":"zone-1","name":"example.com","status":"active","account":{"id":"0123456789abcdef0123456789abcdef"},"plan":{"name":"Pro"},"name_servers":["ns1.example.net"]}],"result_info":{"total_pages":1}}`,
			},
			"/zones/zone-1/dns_records": {
				body: `{"result":[{"id":"record-1","name":"www.example.com","type":"A","content":"203.0.113.8","proxied":true,"ttl":1}],"result_info":{"total_pages":1}}`,
			},
			"/zones/zone-1/settings/ssl": {
				body: `{"id":"ssl","value":"strict"}`,
			},
		},
	}
	reader := NewLiveDomainConfigurationReader(client)

	snapshot, err := reader.ReadLiveProviderDomainConfiguration(context.Background(), "production", ops.ConnectorProviderCloudflare)
	if err != nil {
		t.Fatalf("ReadLiveDomainConfiguration() error = %v", err)
	}
	if len(snapshot.Zones) != 1 {
		t.Fatalf("zone count = %d, want 1", len(snapshot.Zones))
	}
	if len(snapshot.Connections) != 1 || snapshot.Connections[0].Provider != ops.ConnectorProviderCloudflare {
		t.Fatalf("provider connections = %#v, want only Cloudflare", snapshot.Connections)
	}
	zone := snapshot.Zones[0]
	if zone.Name != "example.com" || zone.Status != "active" || zone.SSLMode != "strict" {
		t.Fatalf("Cloudflare Zone state = %#v", zone)
	}
	if zone.AccountID != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("Cloudflare account ID = %q, want the account ID returned for the Zone", zone.AccountID)
	}
	if len(zone.Records) != 1 || zone.Records[0].Content != "203.0.113.8" || !zone.Records[0].Proxied {
		t.Fatalf("Cloudflare DNS records = %#v", zone.Records)
	}
	if len(client.calls) != 3 {
		t.Fatalf("Cloudflare read calls = %#v, want one Zone, DNS, and SSL read", client.calls)
	}
}

func TestLiveDomainConfigurationReaderDoesNotShowUncredentialedSeedAsLive(t *testing.T) {
	client := &cloudflareLiveConfigurationTestClient{
		connectors: []ops.ConnectorView{{
			ID:                   3,
			Name:                 "Cloudflare Production",
			Provider:             ops.ConnectorProviderCloudflare,
			Environment:          ops.ConnectorEnvironmentProduction,
			Status:               ops.ConnectorStatusPending,
			Enabled:              true,
			CredentialConfigured: false,
		}},
		responses: map[string]cloudflareLiveConfigurationTestResponse{},
	}
	reader := NewLiveDomainConfigurationReader(client)

	snapshot, err := reader.ReadLiveProviderDomainConfiguration(context.Background(), "production", ops.ConnectorProviderCloudflare)
	if err != nil {
		t.Fatalf("ReadLiveDomainConfiguration() error = %v", err)
	}
	if len(snapshot.Zones) != 0 {
		t.Fatalf("zone count = %d, want no live zones without credentials", len(snapshot.Zones))
	}
	if len(snapshot.Connections) != 1 || snapshot.Connections[0].ReadError == "" {
		t.Fatalf("uncredentialed connector status = %#v, want an explicit not-connected reason", snapshot.Connections)
	}
	if len(client.calls) != 0 {
		t.Fatalf("Cloudflare API calls = %#v, want no calls without credentials", client.calls)
	}
}

func TestLiveDomainConfigurationReaderAcceptsAdditionalProviderReader(t *testing.T) {
	client := &cloudflareLiveConfigurationTestClient{
		connectors: []ops.ConnectorView{{
			ID:                   21,
			Name:                 "Other Provider Production",
			Provider:             ops.ConnectorProviderOther,
			Environment:          ops.ConnectorEnvironmentProduction,
			Status:               ops.ConnectorStatusActive,
			Enabled:              true,
			CredentialConfigured: true,
		}},
		responses: map[string]cloudflareLiveConfigurationTestResponse{},
	}
	reader := NewLiveDomainConfigurationReader(client)
	if err := reader.RegisterDomainConfigurationProvider(additionalLiveDomainConfigurationTestProvider{}); err != nil {
		t.Fatalf("RegisterDomainConfigurationProvider() error = %v", err)
	}

	snapshot, err := reader.ReadLiveDomainConfiguration(context.Background(), "production")
	if err != nil {
		t.Fatalf("ReadLiveDomainConfiguration() error = %v", err)
	}
	if len(snapshot.Connections) != 1 || !snapshot.Connections[0].ReaderSupported {
		t.Fatalf("provider connection = %#v, want an active registered reader", snapshot.Connections)
	}
	if len(snapshot.Zones) != 1 || snapshot.Zones[0].Provider != ops.ConnectorProviderOther {
		t.Fatalf("provider zones = %#v, want the registered provider's actual zone", snapshot.Zones)
	}
}
