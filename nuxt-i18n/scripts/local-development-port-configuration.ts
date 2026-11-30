import { readFileSync } from 'node:fs'

export interface LocalDevelopmentPortConfiguration {
  storefront: number
  api: number
  admin: number
  siteQualityRunner: number
  postgres: number
  redis: number
}

export const localDevelopmentPortConfiguration = JSON.parse(
  readFileSync(new URL('../config/local-development-port-configuration.json', import.meta.url), 'utf8'),
) as LocalDevelopmentPortConfiguration

export const localDevelopmentApiOrigin = `http://localhost:${localDevelopmentPortConfiguration.api}`
