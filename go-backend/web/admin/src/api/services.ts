import axios from '@/utils/axios'
import {
  requireApiArrayField,
  requireApiBooleanField,
  requireApiNumberField,
  requireApiObject,
  requireApiStringField,
  unwrapApiPayload,
} from '@/utils/apiResponse'
import type {
  OpsConnector,
  OpsConnectorOAuthStartResult,
  OpsConnectorTestResult,
  OpsDomain,
  OpsEnvironment,
  LiveDomainZoneConfiguration,
  OpsNetworkSummary,
  OpsProject,
  OpsVPS,
} from '@/api/ops'

export interface ServiceCenterProvider {
  id: string
  label: string
  route?: string
  connection_count: number
  active_connection_count: number
  resource_count: number
  status: 'active' | 'attention' | 'pending' | 'not_connected' | 'not_configured'
}

export interface ServiceCenterOverview {
  environment: OpsEnvironment | ''
  generated_at: string
  providers: ServiceCenterProvider[]
  assets: {
    vps: OpsVPS[]
    projects: OpsProject[]
    domains: OpsDomain[]
  }
  network: OpsNetworkSummary
}

export interface ServiceCenterCloudflareConnection extends OpsConnector {
  reader_supported: boolean
  read_error?: string
}

export interface ServiceCenterCloudflare {
  environment: string
  generated_at: string
  connection_count: number
  active_connection_count: number
  credential_configured_count: number
  readable_connection_count: number
  record_count: number
  zone_count: number
  attention_count: number
  connections: ServiceCenterCloudflareConnection[]
  zones: LiveDomainZoneConfiguration[]
}

export interface ServiceCenterGitHubRepository {
  id: number
  name: string
  full_name: string
  private: boolean
  visibility: string
  html_url: string
  default_branch: string
  updated_at?: string
  pushed_at?: string
  connector_id: number
  connector_name: string
}

export interface GitHubRepositoryFailedJob {
  name: string
  conclusion: string
  failed_steps: string[]
}

export interface GitHubRepositoryBindingStatus {
  id: number
  connector_id: number
  connector_name: string
  environment: string
  repository_full_name: string
  branch: string
  repository_url?: string
  repository_private: boolean
  repository_archived: boolean
  repository_description?: string
  latest_commit?: {
    sha: string
    message: string
    author: string
    committed_at: string
    url: string
  }
  workflow_run?: {
    id: number
    name: string
    display_title: string
    event: string
    status: string
    conclusion: string
    branch: string
    head_sha: string
    url: string
    created_at: string
    updated_at: string
  }
  failed_jobs: GitHubRepositoryFailedJob[]
  read_errors: string[]
  read_at: string
}

export interface GitHubRepositoryBindingInput {
  connector_id: number
  repository_full_name: string
  branch?: string
}

export interface GitHubLocalRepositoryDiffStatus {
  available: boolean
  repository_matches: boolean
  current_branch: string
  target_branch: string
  changed_files: Array<{
    path: string
    status: string
  }>
  diff_preview: string
  ahead_commits: number
  behind_commits: number
  can_push: boolean
  push_disabled_reason?: string
}

export interface ServiceCenterGitHub {
  environment: string
  runtime_environment: string
  generated_at: string
  connection_count: number
  active_connection_count: number
  credential_configured_count: number
  repository_count: number
  attention_count: number
  connections: OpsConnector[]
  repositories: ServiceCenterGitHubRepository[]
  repository_bindings: GitHubRepositoryBindingStatus[]
  repository_read_errors: string[]
}

export interface CloudflareCacheRule {
  id: string
  version?: string
  action: string
  description?: string
  expression: string
  enabled: boolean
  last_updated?: string
  edge_ttl_mode?: string
  browser_ttl?: string
  origin_cache_control_status: 'overridden' | 'respected' | 'not_applicable'
}

export interface CloudflareCacheRules {
  connector_id: number
  zone: string
  zone_id: string
  ruleset_id?: string
  ruleset_name?: string
  ruleset_configured: boolean
  origin_cache_control_status: 'overridden' | 'respected' | 'no_rules'
  rules: CloudflareCacheRule[]
}

const readPayload = (response: unknown, endpoint: string) => unwrapApiPayload(response, endpoint)

const readObjectPayload = (response: unknown, endpoint: string) => (
  requireApiObject(readPayload(response, endpoint), endpoint)
)

const readOverviewPayload = (response: unknown, endpoint: string): ServiceCenterOverview => {
  const payload = readObjectPayload(response, endpoint)
  requireApiStringField(payload, 'environment', endpoint)
  requireApiStringField(payload, 'generated_at', endpoint)
  requireApiArrayField(payload, 'providers', endpoint)
  const assets = requireApiObject(payload.assets, endpoint)
  requireApiArrayField(assets, 'vps', endpoint)
  requireApiArrayField(assets, 'projects', endpoint)
  requireApiArrayField(assets, 'domains', endpoint)
  const network = requireApiObject(payload.network, endpoint)
  requireApiStringField(network, 'environment', endpoint)
  requireApiStringField(network, 'generated_at', endpoint)
  const networkSummary = requireApiObject(network.summary, endpoint)
  requireApiNumberField(networkSummary, 'total', endpoint)
  requireApiNumberField(networkSummary, 'explicit_rule_count', endpoint)
  requireApiNumberField(networkSummary, 'inferred_item_count', endpoint)
  requireApiArrayField(network, 'items', endpoint)
  return payload as ServiceCenterOverview
}

const readCloudflarePayload = (response: unknown, endpoint: string): ServiceCenterCloudflare => {
  const payload = readObjectPayload(response, endpoint)
  requireApiStringField(payload, 'generated_at', endpoint)
  requireApiNumberField(payload, 'connection_count', endpoint)
  requireApiNumberField(payload, 'zone_count', endpoint)
  requireApiNumberField(payload, 'record_count', endpoint)
  requireApiNumberField(payload, 'readable_connection_count', endpoint)
  requireApiArrayField(payload, 'connections', endpoint)
  requireApiArrayField(payload, 'zones', endpoint)
  return payload as ServiceCenterCloudflare
}

const readGitHubPayload = (response: unknown, endpoint: string): ServiceCenterGitHub => {
  const payload = readObjectPayload(response, endpoint)
  requireApiStringField(payload, 'environment', endpoint)
  requireApiStringField(payload, 'runtime_environment', endpoint)
  requireApiStringField(payload, 'generated_at', endpoint)
  requireApiNumberField(payload, 'connection_count', endpoint)
  requireApiNumberField(payload, 'active_connection_count', endpoint)
  requireApiNumberField(payload, 'credential_configured_count', endpoint)
  requireApiNumberField(payload, 'repository_count', endpoint)
  requireApiNumberField(payload, 'attention_count', endpoint)
  requireApiArrayField(payload, 'connections', endpoint)
  requireApiArrayField(payload, 'repositories', endpoint)
  requireApiArrayField(payload, 'repository_bindings', endpoint)
  requireApiArrayField(payload, 'repository_read_errors', endpoint)
  return payload as ServiceCenterGitHub
}

const readGitHubLocalRepositoryDiffStatusPayload = (
  response: unknown,
  endpoint: string,
): GitHubLocalRepositoryDiffStatus => {
  const payload = readObjectPayload(response, endpoint)
  requireApiBooleanField(payload, 'available', endpoint)
  requireApiBooleanField(payload, 'repository_matches', endpoint)
  requireApiStringField(payload, 'current_branch', endpoint)
  requireApiStringField(payload, 'target_branch', endpoint)
  requireApiArrayField(payload, 'changed_files', endpoint)
  requireApiStringField(payload, 'diff_preview', endpoint)
  requireApiNumberField(payload, 'ahead_commits', endpoint)
  requireApiNumberField(payload, 'behind_commits', endpoint)
  requireApiBooleanField(payload, 'can_push', endpoint)
  return payload as GitHubLocalRepositoryDiffStatus
}

const readOAuthStartPayload = (response: unknown, endpoint: string): OpsConnectorOAuthStartResult => {
  const payload = readObjectPayload(response, endpoint)
  requireApiStringField(payload, 'authorization_url', endpoint)
  requireApiStringField(payload, 'provider', endpoint)
  requireApiNumberField(payload, 'connector_id', endpoint)
  requireApiStringField(payload, 'connector_name', endpoint)
  return payload as OpsConnectorOAuthStartResult
}

const readCloudflareCacheRulesPayload = (response: unknown, endpoint: string): CloudflareCacheRules => {
  const payload = readObjectPayload(response, endpoint)
  requireApiNumberField(payload, 'connector_id', endpoint)
  requireApiStringField(payload, 'zone', endpoint)
  requireApiStringField(payload, 'zone_id', endpoint)
  requireApiBooleanField(payload, 'ruleset_configured', endpoint)
  requireApiStringField(payload, 'origin_cache_control_status', endpoint)
  requireApiArrayField(payload, 'rules', endpoint)
  return payload as CloudflareCacheRules
}

export default {
  async getOverview(environment?: OpsEnvironment): Promise<ServiceCenterOverview> {
    const endpoint = '/api/admin/services/overview'
    return readOverviewPayload(
      await axios.get(endpoint, { params: environment ? { environment } : undefined }),
      endpoint,
    )
  },
  async getCloudflare(environment?: OpsEnvironment): Promise<ServiceCenterCloudflare> {
    const endpoint = '/api/admin/services/cloudflare'
    return readCloudflarePayload(
      await axios.get(endpoint, { params: environment ? { environment } : undefined }),
      endpoint,
    )
  },
  async getGitHub(environment?: OpsEnvironment): Promise<ServiceCenterGitHub> {
    const endpoint = '/api/admin/services/github'
    return readGitHubPayload(
      await axios.get(endpoint, {
        params: environment ? { environment } : undefined,
        suppressGlobalErrorToast: true,
      }),
      endpoint,
    )
  },
  async startGitHubOAuth(
    connectorID?: number,
    returnPath = '/services/github',
    environment?: OpsEnvironment,
  ): Promise<OpsConnectorOAuthStartResult> {
    const endpoint = '/api/admin/services/github/oauth/start'
    const payload: Record<string, unknown> = { return_path: returnPath }
    if (connectorID) payload.connector_id = connectorID
    if (environment) payload.environment = environment
    return readOAuthStartPayload(await axios.post(endpoint, payload), endpoint)
  },
  async testGitHubConnection(id: number): Promise<OpsConnectorTestResult> {
    const endpoint = `/api/admin/services/github/connectors/${id}/test`
    const payload = readObjectPayload(await axios.post(endpoint), endpoint)
    requireApiNumberField(payload, 'connector_id', endpoint)
    requireApiBooleanField(payload, 'success', endpoint)
    requireApiStringField(payload, 'message', endpoint)
    return payload as OpsConnectorTestResult
  },
  async bindGitHubRepository(input: GitHubRepositoryBindingInput) {
    const endpoint = '/api/admin/services/github/repository-bindings'
    const payload = readObjectPayload(await axios.post(endpoint, input), endpoint)
    requireApiNumberField(payload, 'connector_id', endpoint)
    requireApiStringField(payload, 'repository_full_name', endpoint)
    return payload
  },
  async unbindGitHubRepository(bindingID: number): Promise<void> {
    await axios.delete(`/api/admin/services/github/repository-bindings/${bindingID}`)
  },
  async getLocalGitHubRepositoryDiff(bindingID: number): Promise<GitHubLocalRepositoryDiffStatus> {
    const endpoint = `/api/admin/services/github/repository-bindings/${bindingID}/local-diff`
    return readGitHubLocalRepositoryDiffStatusPayload(await axios.get(endpoint), endpoint)
  },
  async commitAndPushLocalGitHubRepository(bindingID: number, commitMessage: string): Promise<GitHubLocalRepositoryDiffStatus> {
    const endpoint = `/api/admin/services/github/repository-bindings/${bindingID}/local-push`
    return readGitHubLocalRepositoryDiffStatusPayload(
      await axios.post(endpoint, { commit_message: commitMessage }),
      endpoint,
    )
  },
  async startCloudflareOAuth(
    connectorID?: number,
    returnPath = '/services/cloudflare',
    environment?: OpsEnvironment,
  ): Promise<OpsConnectorOAuthStartResult> {
    const endpoint = '/api/admin/services/cloudflare/oauth/start'
    const payload: Record<string, unknown> = { return_path: returnPath }
    if (connectorID) payload.connector_id = connectorID
    if (environment) payload.environment = environment
    return readOAuthStartPayload(await axios.post(endpoint, payload), endpoint)
  },
  async testCloudflareConnection(id: number) {
    const endpoint = `/api/admin/services/cloudflare/connectors/${id}/test`
    const payload = readObjectPayload(await axios.post(endpoint), endpoint)
    requireApiNumberField(payload, 'connector_id', endpoint)
    requireApiStringField(payload, 'message', endpoint)
    return payload
  },
  async getCloudflareCacheRules(connectorID: number, zone: string): Promise<CloudflareCacheRules> {
    const endpoint = '/api/admin/services/cloudflare/cache-rules'
    return readCloudflareCacheRulesPayload(
      await axios.get(endpoint, { params: { connector_id: connectorID, zone } }),
      endpoint,
    )
  },
  async setCloudflareCacheRuleEnabled(
    connectorID: number,
    zone: string,
    ruleID: string,
    enabled: boolean,
  ): Promise<CloudflareCacheRules> {
    const endpoint = `/api/admin/services/cloudflare/cache-rules/${encodeURIComponent(ruleID)}/enabled`
    return readCloudflareCacheRulesPayload(
      await axios.patch(endpoint, { enabled }, { params: { connector_id: connectorID, zone } }),
      endpoint,
    )
  },
}
