import axios from "@/utils/axios";
import {
  requireApiArrayField,
  requireApiBooleanField,
  requireApiNumberField,
  requireApiObject,
  requireApiObjectField,
  requireApiStringField,
  unwrapApiPayload,
} from "@/utils/apiResponse";

export interface OpsConnectorPayload {
  name: string;
  provider: string;
  environment: string;
  endpoint: string;
  auth_type: string;
  credential_ref: string;
  credentials?: Record<string, string>;
  scopes: string;
  status: string;
  enabled: boolean;
  notes: string;
}

export type OpsEnvironment = "production" | "staging" | "test" | "local";

export interface OpsConnectorOAuthStartResult {
  authorization_url: string;
  provider: string;
  connector_id: number;
  connector_name: string;
}

export interface OpsVPS {
  id: number;
  name: string;
  provider: string;
  environment: string;
  connector_id?: number | null;
  provider_resource_id: string;
  hostname: string;
  ipv4: string;
  region: string;
  operating_system: string;
  status: string;
  observed_status: string;
  observed_state: string;
  observed_source: string;
  observed_hostname: string;
  observed_ipv4: string;
  observed_operating_system: string;
  observed_plan: string;
  observed_region: string;
  enabled: boolean;
  last_observed_at?: string;
  last_error: string;
  notes: string;
}

export interface LiveVPSProviderConnection {
  id: number;
  name: string;
  provider: string;
  enabled: boolean;
  credential_configured: boolean;
  reader_supported: boolean;
  read_error?: string;
}

export interface LiveVPSInstance {
  id: string;
  provider: string;
  provider_name: string;
  name: string;
  hostname: string;
  ipv4: string;
  plan: string;
  region: string;
  operating_system: string;
  remote_state: string;
  observed_status: string;
}

export interface LiveVPSConfigurationSnapshot {
  environment: string;
  generated_at: string;
  connections: LiveVPSProviderConnection[];
  instances: LiveVPSInstance[];
}

export interface OpsConnector {
  id: number;
  name: string;
  provider: string;
  environment: string;
  endpoint: string;
  auth_type: string;
  credential_ref: string;
  credential_configured: boolean;
  credential_fields: string[];
  scopes: string;
  status: string;
  enabled: boolean;
  last_test_status: string;
  last_tested_at?: string;
  last_error: string;
  notes: string;
}

export interface OpsConnectorTestResult {
  connector_id: number;
  success: boolean;
  status_code?: number;
  message: string;
  checked_at: string;
  credential_configured: boolean;
}

export interface OpsProject {
  id: number;
  name: string;
  vps_binding_id: number;
  connector_id?: number | null;
  provider_resource_id: string;
  environment: string;
  compose_source: string;
  compose_project_name: string;
  gateway_network: string;
  gateway_alias: string;
  services: string;
  networks: string;
  volumes: string;
  current_image_tag: string;
  current_commit_sha: string;
  status: string;
  health_status: string;
  observed_state: string;
  observed_source: string;
  observed_container_count: number;
  observed_running_container_count: number;
  observed_healthy_container_count: number;
  enabled: boolean;
  last_deployment_at?: string;
  last_checked_at?: string;
  last_error: string;
  backup_policy: string;
  restore_notes: string;
  quick_buy_rate_limit_policy: string;
  notes: string;
  vps_name: string;
  vps_provider: string;
  vps_hostname: string;
  vps_ipv4: string;
  vps_connector_id?: number | null;
}

export interface OpsDomain {
  id: number;
  domain: string;
  connector_id?: number | null;
  project_binding_id?: number | null;
  role: string;
  environment: string;
  provider: string;
  zone: string;
  target: string;
  proxy_mode: string;
  tls_mode: string;
  redirect_target: string;
  status: string;
  observed_status: string;
  observed_target: string;
  observed_proxy_mode: string;
  observed_tls_mode: string;
  observed_source: string;
  last_observed_at?: string;
  observed_error?: string;
  enabled: boolean;
  notes: string;
}

export interface LiveDomainSourceConnection {
  id: number;
  name: string;
  provider: string;
  environment: string;
  status: string;
  enabled: boolean;
  credential_configured: boolean;
  reader_supported: boolean;
  read_error?: string;
}

export interface LiveDomainDNSRecord {
  id: string;
  name: string;
  type: string;
  content: string;
  proxied: boolean;
}

export interface LiveDomainZoneConfiguration {
  id: string;
  name: string;
  provider: string;
  account_id?: string;
  environment: string;
  status: string;
  connector_id: number;
  connector_name: string;
  ssl_mode: string;
  records: LiveDomainDNSRecord[];
  read_errors: string[];
}

export interface LiveDomainConfigurationSnapshot {
  environment: string;
  generated_at: string;
  connections: LiveDomainSourceConnection[];
  zones: LiveDomainZoneConfiguration[];
  server_route_available: boolean;
  server_route_content?: string;
  server_route_read_error?: string;
}

export interface OpsAdminAccount {
  id: number;
  email: string;
  username: string;
  first_name?: string;
  last_name?: string;
  role: "admin" | "manager" | "editor" | "support";
  locale: string;
  status: "active" | "inactive" | "suspended";
  created_at: string;
  updated_at: string;
}

export interface OpsAdminAccountInput {
  email: string;
  username?: string;
  password: string;
  role?: "admin" | "manager" | "editor" | "support";
  first_name?: string;
  last_name?: string;
  locale?: string;
}

export interface OpsNetworkSummaryItem {
  key: string;
  kind: "rule" | "domain_dns" | string;
  id: number;
  name: string;
  environment: string;
  owner_kind: string;
  owner_id: number;
  owner_name: string;
  vps_binding_id?: number | null;
  vps_name?: string;
  project_binding_id?: number | null;
  project_name?: string;
  domain_binding_id?: number | null;
  domain_name?: string;
  connector_id?: number | null;
  connector_name?: string;
  managed_by: string;
  source_kind: string;
  scope: string;
  direction: string;
  protocol: string;
  ports: string;
  source_cidr: string;
  target: string;
  desired_state: string;
  observed_state: string;
  effective_state: string;
  status: string;
  enabled: boolean;
  last_observed_at?: string;
  last_error?: string;
  notes?: string;
}

export interface OpsNetworkSummary {
  environment: string;
  generated_at: string;
  summary: {
    total: number;
    enabled: number;
    attention: number;
    unknown: number;
    explicit_rule_count: number;
    inferred_item_count: number;
    vps_count: number;
    managed_by: Record<string, number>;
    scopes: Record<string, number>;
  };
  items: OpsNetworkSummaryItem[];
}

export interface OutboxFailureEvent {
  id: number;
  event_key: string;
  event_type: string;
  aggregate_type: string;
  aggregate_id: string;
  status: 'failed' | 'dead_letter';
  attempts: number;
  max_attempts: number;
  available_at: string;
  last_attempt_at?: string;
  last_error?: string;
  created_at: string;
  updated_at: string;
  payload_bytes: number;
}

const readPayload = (response: unknown, endpoint: string) =>
  unwrapApiPayload(response, endpoint);

const readObjectPayload = (response: unknown, endpoint: string) =>
  requireApiObject(readPayload(response, endpoint), endpoint);

const readListPayload = (
  response: unknown,
  endpoint: string,
  field: string,
) => {
  const payload = readObjectPayload(response, endpoint);
  requireApiArrayField(payload, field, endpoint);
  return payload;
};

const readEntityPayload = (response: unknown, endpoint: string): any => {
  const payload = readObjectPayload(response, endpoint);
  requireApiNumberField(payload, "id", endpoint);
  return payload;
};

const readNetworkSummaryPayload = (response: unknown, endpoint: string) => {
  const payload = readObjectPayload(response, endpoint);
  requireApiStringField(payload, "environment", endpoint);
  requireApiStringField(payload, "generated_at", endpoint);
  const summary = requireApiObjectField(payload, "summary", endpoint);
  requireApiNumberField(summary, "total", endpoint);
  requireApiNumberField(summary, "explicit_rule_count", endpoint);
  requireApiNumberField(summary, "inferred_item_count", endpoint);
  requireApiNumberField(summary, "vps_count", endpoint);
  requireApiArrayField(payload, "items", endpoint);
  return payload;
};

const readConnectorTestPayload = (response: unknown, endpoint: string) => {
  const payload = readObjectPayload(response, endpoint);
  requireApiNumberField(payload, "connector_id", endpoint);
  requireApiBooleanField(payload, "success", endpoint);
  requireApiStringField(payload, "message", endpoint);
  return payload;
};

const readAdminAccountsPayload = (
  response: unknown,
  endpoint: string,
): OpsAdminAccount[] => {
  const payload = readObjectPayload(response, endpoint);
  requireApiArrayField(payload, "accounts", endpoint);
  return payload.accounts as OpsAdminAccount[];
};

const readAdminAccountResult = (response: unknown, endpoint: string) => {
  const payload = readObjectPayload(response, endpoint);
  requireApiNumberField(payload, "user_id", endpoint);
  requireApiStringField(payload, "email", endpoint);
  requireApiStringField(payload, "username", endpoint);
  requireApiStringField(payload, "role", endpoint);
  requireApiStringField(payload, "status", endpoint);
  requireApiBooleanField(payload, "created", endpoint);
  return payload;
};

const readOutboxFailuresPayload = (response: unknown, endpoint: string): OutboxFailureEvent[] => {
  const payload = readObjectPayload(response, endpoint);
  requireApiArrayField(payload, 'events', endpoint);
  return payload.events as OutboxFailureEvent[];
};

const readLiveDomainConfigurationPayload = (
  response: unknown,
  endpoint: string,
): LiveDomainConfigurationSnapshot => {
  const payload = readObjectPayload(response, endpoint);
  requireApiStringField(payload, "environment", endpoint);
  requireApiStringField(payload, "generated_at", endpoint);
  requireApiBooleanField(payload, "server_route_available", endpoint);
  requireApiArrayField(payload, "connections", endpoint);
  requireApiArrayField(payload, "zones", endpoint);
  return payload as LiveDomainConfigurationSnapshot;
};

const readLiveProductionVPSConfigurationPayload = (
  response: unknown,
  endpoint: string,
): LiveVPSConfigurationSnapshot => {
  const payload = readObjectPayload(response, endpoint);
  requireApiStringField(payload, "environment", endpoint);
  requireApiStringField(payload, "generated_at", endpoint);
  requireApiArrayField(payload, "connections", endpoint);
  requireApiArrayField(payload, "instances", endpoint);
  return payload as LiveVPSConfigurationSnapshot;
};

export default {
  async getNetworkSummary(
    environment?: OpsEnvironment,
  ): Promise<OpsNetworkSummary> {
    const endpoint = "/api/admin/ops/network/summary";
    return readNetworkSummaryPayload(
      await axios.get(endpoint, {
        params: environment ? { environment } : undefined,
      }),
      endpoint,
    ) as OpsNetworkSummary;
  },
  async listOutboxFailures(params?: { status?: 'failed' | 'dead_letter'; event_type?: string; limit?: number }): Promise<OutboxFailureEvent[]> {
    const endpoint = '/api/admin/ops/outbox/failures';
    return readOutboxFailuresPayload(await axios.get(endpoint, { params }), endpoint);
  },
  async getOutboxFailure(id: number, suppressGlobalErrorToast = false): Promise<OutboxFailureEvent> {
    const endpoint = `/api/admin/ops/outbox/failures/${id}`;
    const payload = readObjectPayload(await axios.get(endpoint, { suppressGlobalErrorToast }), endpoint);
    requireApiNumberField(payload, 'id', endpoint);
    requireApiStringField(payload, 'status', endpoint);
    if (payload.id !== id || !['failed', 'dead_letter'].includes(payload.status)) {
      throw new Error('Outbox 详情编号或失败状态与请求不匹配');
    }
    return payload as OutboxFailureEvent;
  },
  async retryOutboxFailure(id: number, note: string): Promise<void> {
    await axios.post(`/api/admin/ops/outbox/failures/${id}/retry`, { note });
  },
  async ignoreOutboxFailure(id: number, note: string): Promise<void> {
    await axios.post(`/api/admin/ops/outbox/failures/${id}/ignore`, { note });
  },
  async listAdminAccounts(search = ""): Promise<OpsAdminAccount[]> {
    const endpoint = "/api/admin/ops/admin-accounts";
    const response = await axios.get(endpoint, {
      params: search.trim() ? { search: search.trim() } : undefined,
    });
    return readAdminAccountsPayload(response, endpoint);
  },
  async ensureAdminAccount(payload: OpsAdminAccountInput) {
    const endpoint = "/api/admin/ops/admin-accounts/ensure";
    return readAdminAccountResult(
      await axios.post(endpoint, payload),
      endpoint,
    );
  },
  async listLiveDomainConfiguration(
    environment?: OpsEnvironment,
  ): Promise<LiveDomainConfigurationSnapshot> {
    const endpoint = "/api/admin/ops/domains/live";
    return readLiveDomainConfigurationPayload(
      await axios.get(endpoint, {
        params: environment ? { environment } : undefined,
      }),
      endpoint,
    );
  },
  async listConnectors(environment?: OpsEnvironment) {
    const endpoint = "/api/admin/ops/connectors";
    return readListPayload(
      await axios.get(endpoint, {
        params: environment ? { environment } : undefined,
      }),
      endpoint,
      "connectors",
    );
  },
  async getConnector(id: number) {
    const endpoint = `/api/admin/ops/connectors/${id}`;
    return readEntityPayload(await axios.get(endpoint), endpoint);
  },
  async createConnector(payload: OpsConnectorPayload) {
    const endpoint = "/api/admin/ops/connectors";
    return readEntityPayload(await axios.post(endpoint, payload), endpoint);
  },
  async updateConnector(id: number, payload: OpsConnectorPayload) {
    const endpoint = `/api/admin/ops/connectors/${id}`;
    return readEntityPayload(await axios.put(endpoint, payload), endpoint);
  },
  async setConnectorEnabled(id: number, enabled: boolean) {
    const endpoint = `/api/admin/ops/connectors/${id}/enabled`;
    return readEntityPayload(
      await axios.patch(endpoint, { enabled }),
      endpoint,
    );
  },
  async testConnector(id: number): Promise<OpsConnectorTestResult> {
    const endpoint = `/api/admin/ops/connectors/${id}/test`;
    return readConnectorTestPayload(await axios.post(endpoint), endpoint) as OpsConnectorTestResult;
  },
  async startConnectorOAuth(
    provider: "cloudflare" | "hostinger" | "github",
    connectorID?: number,
    returnPath = "/services/connectors",
    environment?: OpsEnvironment,
  ): Promise<OpsConnectorOAuthStartResult> {
    const endpoint = "/api/admin/ops/connectors/oauth/start";
    const payload: Record<string, unknown> = {
      provider,
      return_path: returnPath,
    };
    if (connectorID) payload.connector_id = connectorID;
    if (environment) payload.environment = environment;
    const result = readObjectPayload(
      await axios.post(endpoint, payload),
      endpoint,
    );
    requireApiStringField(result, "authorization_url", endpoint);
    requireApiStringField(result, "provider", endpoint);
    requireApiNumberField(result, "connector_id", endpoint);
    requireApiStringField(result, "connector_name", endpoint);
    return result as OpsConnectorOAuthStartResult;
  },
  async listLiveProductionVPSConfiguration(): Promise<LiveVPSConfigurationSnapshot> {
    const endpoint = "/api/admin/ops/vps/live";
    return readLiveProductionVPSConfigurationPayload(await axios.get(endpoint), endpoint);
  },
};
