import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const repositoryRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const readRepositoryFile = (relativePath) => readFileSync(path.join(repositoryRoot, relativePath), 'utf8')
const portConfiguration = JSON.parse(readRepositoryFile('nuxt-i18n/config/local-development-port-configuration.json'))
const requiredPortNames = ['storefront', 'api', 'admin', 'siteQualityRunner', 'postgres', 'redis']

for (const portName of requiredPortNames) {
  const port = portConfiguration[portName]
  assert.ok(Number.isInteger(port) && port > 0 && port <= 65535, `Invalid local development port: ${portName}`)
}

assert.equal(
  new Set(requiredPortNames.map(portName => portConfiguration[portName])).size,
  requiredPortNames.length,
  'Local development service ports must be unique',
)

const sharedConfigurationConsumers = [
  ['start-dev.ps1', 'local-development-port-configuration.json'],
  ['nuxt-i18n/scripts/local-development-port-configuration.ts', 'local-development-port-configuration.json'],
  ['nuxt-i18n/scripts/dev-fixed-port.ts', './local-development-port-configuration'],
  ['nuxt-i18n/nuxt.config.ts', './scripts/local-development-port-configuration'],
  ['go-backend/web/admin/vite.config.ts', 'local-development-port-configuration.json'],
]

for (const [relativePath, configurationReference] of sharedConfigurationConsumers) {
  assert.ok(
    readRepositoryFile(relativePath).includes(configurationReference),
    `${relativePath} must read the shared local development port configuration`,
  )
}

const apiOrigin = `http://localhost:${portConfiguration.api}`
const storefrontOrigin = `http://localhost:${portConfiguration.storefront}`
const adminOrigin = `http://localhost:${portConfiguration.admin}`
const backendExample = readRepositoryFile('go-backend/config/config.example.yaml')
const backendEnvironmentExample = readRepositoryFile('go-backend/.env.example')
const backendConfigDefaults = readRepositoryFile('go-backend/internal/pkg/config/config.go')
const backendStorefrontDefaults = readRepositoryFile('go-backend/internal/app/dependencies.go')
const adminStorefrontFallback = readRepositoryFile('go-backend/internal/api/admin/router_routes.go')
const composeConfiguration = readRepositoryFile('docker-compose.yml')
const adminViteConfiguration = readRepositoryFile('go-backend/web/admin/vite.config.ts')

for (const [relativePath, contents] of [
  ['go-backend/config/config.example.yaml', backendExample],
  ['go-backend/.env.example', backendEnvironmentExample],
]) {
  for (const origin of [storefrontOrigin, adminOrigin]) {
    assert.ok(contents.includes(origin), `${relativePath} is missing CORS origin ${origin}`)
  }
}

for (const fragment of [
  `port: ":${portConfiguration.api}"`,
  `base_url: "${apiOrigin}"`,
  `port: ${portConfiguration.postgres}`,
  `port: ${portConfiguration.redis}`,
]) {
  assert.ok(backendExample.includes(fragment), `Backend config example is missing ${fragment}`)
}

for (const fragment of [
  `SERVER_PORT=:${portConfiguration.api}`,
  `SERVER_BASE_URL=${apiOrigin}`,
  `DB_PORT=${portConfiguration.postgres}`,
  `REDIS_PORT=${portConfiguration.redis}`,
  `STOREFRONT_BASE_URL=${storefrontOrigin}`,
  `CORS_ORIGINS=${storefrontOrigin},http://127.0.0.1:${portConfiguration.storefront}`,
]) {
  assert.ok(backendEnvironmentExample.includes(fragment), `Backend environment example is missing ${fragment}`)
}

for (const fragment of [
  `viper.SetDefault("server.port", ":${portConfiguration.api}")`,
  `viper.SetDefault("server.base_url", "${apiOrigin}")`,
  `viper.SetDefault("database.port", ${portConfiguration.postgres})`,
  `viper.SetDefault("redis.port", ${portConfiguration.redis})`,
]) {
  assert.ok(backendConfigDefaults.includes(fragment), `Backend defaults are missing ${fragment}`)
}

for (const origin of [
  `http://localhost:${portConfiguration.storefront}`,
  `http://127.0.0.1:${portConfiguration.storefront}`,
  `http://localhost:${portConfiguration.admin}`,
  `http://127.0.0.1:${portConfiguration.admin}`,
]) {
  assert.ok(backendConfigDefaults.includes(origin), `Backend default CORS origins are missing ${origin}`)
}

for (const [relativePath, contents] of [
  ['go-backend/internal/app/dependencies.go', backendStorefrontDefaults],
  ['go-backend/internal/api/admin/router_routes.go', adminStorefrontFallback],
]) {
  assert.ok(contents.includes(`http://localhost:${portConfiguration.storefront}`), `${relativePath} has a stale storefront fallback`)
}

for (const composeOverride of [
  'SERVER_BASE_URL=http://localhost:9200',
  'STOREFRONT_BASE_URL=http://localhost:9100',
  'CORS_ORIGINS=http://localhost:9100,http://127.0.0.1:9100,http://localhost:9200,http://127.0.0.1:9200',
]) {
  assert.ok(composeConfiguration.includes(composeOverride), `Docker Compose is missing its own port override ${composeOverride}`)
}

assert.ok(
  adminViteConfiguration.includes(`: { admin: ${portConfiguration.admin}, api: ${portConfiguration.api} }`),
  'Standalone Admin Docker build fallback must match the shared local development ports',
)

for (const [relativePath, expectedOrigin] of [
  ['go-backend/test-gallery-api.ps1', `http://localhost:${portConfiguration.api}`],
  ['go-backend/test-i18n-api.ps1', `http://localhost:${portConfiguration.api}`],
  ['go-backend/test-i18n-api.sh', `http://localhost:${portConfiguration.api}`],
]) {
  assert.ok(readRepositoryFile(relativePath).includes(expectedOrigin), `${relativePath} has a stale API default`)
}

assert.ok(
  readRepositoryFile('go-backend/scripts/dev-setup.sh').includes(`SERVER_PORT=:${portConfiguration.api}`),
  'Go development setup script has a stale API port',
)
assert.ok(
  readRepositoryFile('go-backend/scripts/dev-setup.sh').includes(
    `CORS_ORIGINS=http://localhost:${portConfiguration.storefront},http://127.0.0.1:${portConfiguration.storefront}`,
  ),
  'Go development setup script has stale CORS origins or uses an unsupported environment key',
)

console.log('Local development port configuration is consistent across launchers and Go defaults.')
