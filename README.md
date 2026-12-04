# Commerce Operations Platform

This repository is a monorepo for a configurable commerce software platform. It is not tied to a single storefront brand.

The platform currently contains:

- `nuxt-i18n/` - customer-facing storefront built with Nuxt 4 and Vue 3.
- `go-backend/` - Go API service for public storefront APIs and admin APIs.
- `go-backend/web/admin/` - Vue 3 + Vite admin console.
- `shared/` - cross-stack registry data shared by frontend, backend, and admin checks.

The project is still under active development. Treat this README as the current developer entry point, not as a production readiness claim.

## Repository Map

```text
repo-root/
|-- nuxt-i18n/              # Storefront app
|-- go-backend/
|   |-- cmd/server/          # Go API entrypoint
|   |-- internal/            # API, service, repository, domain packages
|   |-- migrations/          # Database migrations
|   |-- config/              # Backend config examples
|   `-- web/admin/           # Admin console
|-- shared/                  # Shared fixed registries
|-- docs/                    # Current docs plus archive index
|-- docker-compose.yml       # Local development Compose source of truth
|-- compose.prod.yml         # Production Compose source of truth
`-- start-dev.ps1            # Windows local development launcher
```

The backend exposes:

- Public/customer API under `/api/v1`.
- Admin API under `/api/admin`.
- Health checks under `/health`, `/ready`, and `/liveness`.
- Metrics under `/metrics`.

## Tech Stack

| Area | Stack |
| --- | --- |
| Backend | Go `1.25.1`, Gin, GORM, PostgreSQL, Redis |
| Storefront | Nuxt 4, Vue 3, Pinia, Tailwind CSS |
| Admin | Vue 3, Vite, Pinia, Tailwind CSS, shadcn-vue, Reka UI, Axios |
| Local infra | Docker Compose for PostgreSQL, Redis, API, and storefront |

## Local Development

### Prerequisites

- Go matching `go-backend/go.mod` (`1.25.1` at the time of writing).
- Node.js 24 recommended for current frontend workflows.
- Docker Desktop, or local PostgreSQL + Redis.

### Start the full local stack

From the repository root:

```powershell
npm run dev
```

The root development command starts local infrastructure and the three app servers:

- Storefront Nuxt: `http://localhost:10240`
- Go API: `http://localhost:10241`
- Admin console: `http://localhost:10242`
- Site Quality runner: `http://localhost:10243/healthz` (override with `SITE_QUALITY_RUNNER_HOST_PORT`)
- PostgreSQL host port: `localhost:9410` (override with `POSTGRES_HOST_PORT`)
- Redis host port: `localhost:10662` (override with `REDIS_HOST_PORT`)

These native DEV ports come from `nuxt-i18n/config/local-development-port-configuration.json`.
Run `npm run check:local-development-port-configuration` to verify that the
launchers and Go backend defaults still match it. Docker Compose keeps its own
host mappings (`9100` for storefront and `9200` for API).

The launcher also clears the app ports before starting and writes logs under `output/dev/`.

Useful root commands:

```powershell
npm run dev
npm run dev:stop
npm run dev:ports
```

For installation-specific historical customer-service attachment access, copy
`local-development-reviewed-historical-customer-service-attachment-access.example.json`
to `local-development-reviewed-historical-customer-service-attachment-access.json`
and fill in only origins reviewed for this installation. The local file is
ignored by Git and is loaded on each `npm run dev`; the example trusts no
historical origin and disables automatic migrations. Apply reviewed migrations
before launching a fresh database with automatic migrations disabled. Nonempty
`MEDIA_REVIEWED_HISTORICAL_CUSTOMER_SERVICE_ATTACHMENT_ORIGINS` and
`DB_AUTO_MIGRATE` environment variables override the local file. Validate it
without starting or stopping services:

```powershell
./start-dev.ps1 -ValidateLocalMediaAccessConfiguration
```

The deployment guide's Media Upgrade Step 20 records the local rollout and
frontend proxy/image-transform verification.

The local dev launcher ensures a first backoffice account exists after the API health check passes:

- Email: `admin@example.com`
- Password: `Admin123456!`
- Role: `admin`

Override these with `DEV_ADMIN_EMAIL`, `DEV_ADMIN_USERNAME`, `DEV_ADMIN_PASSWORD`, and `DEV_ADMIN_ROLE` before running `npm run dev`. If a backoffice user already exists, the bootstrap is skipped. Set `DEV_ADMIN_RESET=true` to reset or create the configured dev admin account.

### Start only infrastructure

```powershell
docker compose up -d postgres redis
```

### Start backend manually

```powershell
cd go-backend
Copy-Item .env.example .env -ErrorAction SilentlyContinue
Copy-Item config/config.example.yaml config/config.yaml -ErrorAction SilentlyContinue
go run ./cmd/server
```

Default backend address:

- `http://localhost:10241`
- Health check: `http://localhost:10241/health`

### Start storefront manually

```powershell
cd nuxt-i18n
npm install
npm run dev
```

Default storefront address:

- `http://localhost:10240`
- API: `http://localhost:10241`

### Start admin manually

```powershell
cd go-backend/web/admin
npm install
npm run dev
```

Default admin address:

- `http://localhost:10242`
- Backend API base: `/api/admin`
- API proxy target: `http://localhost:10241`

## Docker Compose

The root `docker-compose.yml` is the only local development Compose file. It can start PostgreSQL, Redis, backend, and the Nuxt storefront:

```powershell
docker compose up -d
```

Compose ports:

- Storefront: `http://localhost:9100`
- API: `http://localhost:9200`
- Site Quality runner: `http://localhost:10243/healthz` (override with `SITE_QUALITY_RUNNER_HOST_PORT`)
- PostgreSQL: `localhost:9410` (override with `POSTGRES_HOST_PORT`)
- Redis: `localhost:10662` (override with `REDIS_HOST_PORT`)

The admin console is not a service in the root Compose file; run it manually from `go-backend/web/admin/`.

Optional database/Redis tools are behind the `tools` profile:

```powershell
docker compose --profile tools up -d adminer redis-commander
```

Optional tools:

- Adminer: `http://localhost:9600`
- Redis Commander: `http://localhost:9700`

The root Compose file is for local development only.
The backend directory does not contain a second Compose file; backend-only commands use this root file with `-f ../docker-compose.yml` when run from `go-backend/`.

## Production Notes

Production deployment assets exist, but they must be reviewed against the current environment before use:

- Compose: `compose.prod.yml`
- Environment template: `deployment/production.env.example`
- Image workflow: `.github/workflows/publish-images.yml`
- VPS runbook: `docs/ops/hostinger-vps-docker-runbook.md`
- Current readiness boundary: `docs/ops/production-readiness-status.md`

Do not share images, volumes, environment variables, databases, Redis instances, or Compose project names with unrelated applications.

Some deployment identifiers may still carry legacy names until the deployment assets are renamed. Treat those identifiers as operational configuration, not as product branding.

Build and deploy the Nuxt storefront through the Linux Docker image path. Do not upload a Windows-built `nuxt-i18n/.output`; native dependencies such as `sharp` are built for the target platform.

## Validation

Backend:

```powershell
cd go-backend
go test ./...
```

Storefront:

```powershell
cd nuxt-i18n
npm run check-locales
npm run scripts:typecheck
npm run check:production-artifacts
npm run build
```

Admin:

```powershell
cd go-backend/web/admin
npm run typecheck
npm run build
```

If a frontend build fails immediately after checkout, run `npm install` in that app directory first.

## Important Boundaries

- Brand/customer-specific names belong in runtime settings, uploaded media, localized content, and deployment environment, not in generic platform docs or new reusable code.
- Storefront locale definitions are fixed through `shared/storefront-locales.json`; Nuxt, Go, and Admin must stay aligned through `npm run check-locales`.
- Admin-editable localized content must use canonical storefront locale codes and controlled locale selectors.
- Payment and refund state should be changed through verified payment provider callbacks or controlled service methods, not by direct handler/repository writes.
- Admin order status must not manually write payment-owned states such as `paid` or `refunded`.
- Handlers should stay thin: parse requests, call services, and return responses.
- Business logic belongs in `go-backend/internal/service`; persistence details belong in `go-backend/internal/repository`.
- Avoid adding legacy CMS or storefront compatibility paths unless they are explicit migration tools.

## Documentation Map

- Project docs index: `docs/README.md`
- Backend guide: `go-backend/README.md`
- Backend API notes: `go-backend/API.md`
- Storefront i18n status: `nuxt-i18n/docs/notes/I18N-CURRENT-STATUS.md`
- Storefront locale registry: `go-backend/docs/STOREFRONT_LOCALE_REGISTRY.md`
- Storefront payment UX rules: `docs/design/storefront-payment-ux.md`
- Admin app guide: `go-backend/web/admin/README.md`
- Kubernetes manifests and notes: `go-backend/k8s/`
- Technical algorithm and engineering standards: `docs/design/technical-algorithm-engineering-standards.md`
- Hookless rim and tire/tube physical safety fitment engine specification: `docs/design/hookless-tire-tube-fitment-engine-specification.md`
- Drivetrain cassette and freehub mechanical fitment engine specification: `docs/design/drivetrain-freehub-fitment-engine-specification.md`
- Dynamic dual-wheel tire pressure and surface impedance engineering specification: `docs/design/dynamic-tire-pressure-and-impedance-engine-specification.md`
- Wheelset fit questionnaire specification: `docs/design/wheelset-fit-questionnaire-specification.zh-cn.md`
- Distributed locks, task state machine, and idempotency architecture: `docs/design/distributed-lock-task-state-machine-idempotency-architecture.md`
- Internal payment-provider cost accounting and profit snapshots: `docs/design/payment-provider-cost-accounting-architecture.md`
- Multi-carrier logistics three-tier short-link architecture: `docs/design/cross-border-logistics-three-tier-architecture.md`
- Published route identity, customer billing templates, provider-cost isolation and Nuxt contract: `docs/design/shipping-service-collection-data-contract.md`
- Customer shipping quote plans and price-lock architecture: `docs/design/shipping-quote-plan-architecture.md`
- Yanwen small-packet cross-border logistics implementation specification: `docs/design/yanwen/yanwen-logistics-hub-integration-architecture.md`
- 4PX service catalog and gateway integration specification: `docs/design/4px/4px-logistics-hub-integration-architecture.md`
- Customer service workbench deep interaction bugs and remediation spec: `docs/design/customer-service-workbench-deep-bugs-and-interaction-spec.md`
- Admin dashboard command center and operational intelligence architecture: `docs/design/admin-dashboard-command-center-architecture.md`
- Nuxt storefront loading, hydration, SSR resource hints and production bundler architecture: [storefront loading architecture](nuxt-i18n/config/storefront/storefront-loading-hydration-and-production-bundler-architecture.md)
- Frontend bundle measurements and optimization history: [bundle analysis report](frontend-bundle-tree-shaking-analysis-and-safe-optimization-guide.md)
- Historical reports: `docs/archive/`

Historical reports are context only. Prefer the current code, this README, and area-specific README files when documents conflict.

## Current Status

What is real today:

- Go backend with customer and admin APIs.
- Nuxt storefront app.
- Vue admin console.
- PostgreSQL and Redis local infrastructure.
- Fixed 20-locale storefront registry with cross-stack checks.
- Focused tests and build/typecheck commands for key packages.

What should not be assumed without verification:

- Production readiness.
- Complete CI/CD coverage.
- Full Kubernetes deployment readiness.
- Benchmark numbers or performance claims.
- Any architecture claim that is not exercised by the current code path.

Last updated: 2026-08-09.
