# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

LiteGate is an enterprise-grade feature flag management platform with:
- **Backend**: Go (Chi router, PostgreSQL with pgx/v5, Redis for caching)
- **Frontend**: React/TypeScript (Vite, TailwindCSS, Headless UI)
- **SDKs**: JavaScript/TypeScript, Python, Go
- **Architecture**: Multi-tenant with Organizations, event-driven, plugin-extensible

## Common Commands

### Quick Start
```bash
make up                 # Start everything (docker + migrations + servers)
```

### Backend
```bash
make build              # Build the server binary
make dev                # Run with hot reload (requires air)
./bin/litegate          # Run the built server

# Database
DATABASE_URL="postgresql://litegate:litegate@localhost:5432/litegate?sslmode=disable" make migrate-up
DATABASE_URL="..." make migrate-down

# Docker
docker-compose up -d postgres   # Start PostgreSQL only
docker-compose up -d redis      # Start Redis only
make docker-up                  # Start all services
```

### Frontend
```bash
cd ui
npm install
npm run dev             # Development server (port 5173)
npm run build           # Production build
```

### Testing
```bash
make test                                           # Run all backend tests
go test ./internal/...                              # Run specific package tests
go test -v ./internal/service/... -run TestEvaluation  # Single test

# Frontend tests
cd ui
npm run test            # Vitest unit tests
npm run test:e2e        # Playwright E2E tests
```

## Architecture

### Backend Structure (`internal/`)
- **api/handlers/** - HTTP handlers for each resource (flags, rules, segments, webhooks, etc.)
- **api/middleware/** - Auth (JWT), CORS, permissions, rate limiting, request ID
- **api/response/** - Standardized JSON responses and error handling
- **auth/** - JWT manager, OAuth providers (Google, GitHub), password hashing
- **cache/** - Multi-level caching system (memory LRU + Redis)
- **config/** - Environment configuration
- **domain/** - Domain models and validation (User, Organization, Project, Flag, Rule, Segment)
- **engine/** - CEL expression parser and evaluator
- **evaluation/** - Flag evaluation logic shared with SDKs
- **events/** - Event bus with pub/sub for cache invalidation and streaming
- **logger/** - Structured logging
- **plugin/** - Plugin architecture (auth, storage, notifications, metrics)
- **repository/postgres/** - PostgreSQL implementations
- **service/** - Business logic (evaluation, audit, scheduling, webhooks)

### SDK Structure
- **pkg/sdk/** - Go SDK with local evaluation
- **sdks/javascript/** - TypeScript SDK with React hooks (`useFlag`)
- **sdks/python/** - Python SDK with sync/async support

### Database Schema
Key relationships:
- **Organizations** → Projects → Environments, Flags, Segments
- **Flags** have **Variations** (possible values) and **Rules** per environment
- **flag_environments** - enabled/disabled state + rollout percentage per flag+environment
- **Rules** - targeting conditions with priority ordering, can reference Segments
- **Segments** - reusable user groups with CEL-based membership rules
- **audit_logs** - complete change history with diffs
- **scheduled_changes** - time-based flag automation
- **webhooks** + **webhook_deliveries** - CI/CD integration

### Flag Evaluation Flow
1. SDK sends context (user attributes) to `/sdk/v1/evaluate`
2. `CachedEvaluationService` checks L1 (memory) then L2 (Redis) cache
3. On cache miss, `EvaluationService` loads flag + rules for the environment
4. Flag-level rollout percentage checked (deterministic hashing)
5. Rules evaluated in priority order using CEL expressions
6. First matching rule determines the variation served
7. Result cached and returned with metadata (rule ID, reason)

### Event System
- `EventBus` in `internal/events/` provides pub/sub
- Events: `FlagCreated`, `FlagUpdated`, `FlagToggled`, `RuleCreated`, `SegmentUpdated`, etc.
- Cache invalidation handlers automatically clear stale entries
- SSE streaming handler pushes updates to connected SDKs

### Caching Architecture
- **L1 (Memory)**: LRU cache with TTL, per-instance
- **L2 (Redis)**: Distributed cache for multi-instance deployments
- **Write-through**: Updates go to both layers
- **Event-driven invalidation**: Changes trigger cache purges

### Plugin System
Extensible via `internal/plugin/`:
- Auth providers (custom OAuth, LDAP)
- Storage backends
- Notification channels (Slack, email)
- Metrics exporters (Prometheus, StatsD)
- Audit destinations
- Evaluation hooks

### Authentication
- JWT tokens (7-day expiry) stored in localStorage and httpOnly cookies
- OAuth callbacks redirect to frontend with token in query param
- Email/password auth with bcrypt (cost 10)
- Auto-creates personal organization on registration

### Multi-Tenancy
- Organization-level roles: owner, admin, member
- Project-level roles: admin, editor, viewer
- Org admins/owners bypass project-level checks
- Projects require organizationId in create requests

## API Routes

### Protected Routes (`/api/v1` - JWT required)
- `/organizations` - Organization CRUD and member management
- `/projects` - Project CRUD with nested environments, flags, segments
- `/flags/{id}` - Flag CRUD, toggle, rollout, versions, schedules
- `/flags/{id}/environments/{envId}/rules` - Targeting rules management
- `/segments` - Segment CRUD with CEL-based membership
- `/webhooks` - Webhook configuration
- `/audit` - Audit log queries

### SDK Routes (`/sdk/v1` - SDK key required)
- `GET /definitions` - Get all flag definitions for local evaluation
- `POST /evaluate` - Evaluate single flag
- `POST /evaluate/batch` - Batch flag evaluation
- `GET /stream` - SSE endpoint for real-time updates

## Key Files

- `cmd/server/main.go` - Entry point, config loading, graceful shutdown
- `internal/api/router.go` - All routes and middleware wiring
- `internal/service/evaluation.go` - Core flag evaluation logic
- `internal/cache/memory.go` - LRU cache implementation
- `internal/cache/redis.go` - Redis cache implementation
- `internal/events/bus.go` - Event bus implementation
- `internal/engine/parser.go` - CEL expression parser
- `internal/domain/errors.go` - All domain errors (add new ones here)
- `migrations/*.sql` - Database schema (28 migrations, use golang-migrate)

### Frontend Key Files
- `ui/src/App.tsx` - Main routing
- `ui/src/components/Layout.tsx` - Navigation and layout wrapper
- `ui/src/contexts/ProjectContext.tsx` - Global project/environment state
- `ui/src/pages/FlagDetail.tsx` - Complex flag management (rules, rollout, scheduling)
- `ui/src/pages/Playground.tsx` - Flag/segment testing with custom contexts
- `ui/src/pages/Insights.tsx` - Analytics dashboard
- `ui/src/components/ConditionBuilder.tsx` - Visual CEL expression builder

## Environment Variables

### Required
- `DATABASE_URL` - PostgreSQL connection string
- `JWT_SECRET` - Secret for JWT signing
- `FRONTEND_URL` - Frontend URL for CORS and OAuth redirects

### Optional - Redis
- `REDIS_URL` - Redis connection string (e.g., `redis://localhost:6379`)
- `REDIS_PASSWORD` - Redis password if required

### Optional - Cache
- `CACHE_TTL` - Cache TTL in seconds (default: 300)
- `CACHE_MAX_ITEMS` - Max items in memory cache (default: 10000)

### Optional - OAuth
- `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_REDIRECT_URL` - Google OAuth
- `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`, `GITHUB_REDIRECT_URL` - GitHub OAuth

### Optional - Logging
- `LOG_LEVEL` - Log level (debug, info, warn, error)
- `LOG_FORMAT` - Log format (json, text)

## Test Credentials

```
Email: test@example.com
Password: password123
```

Test organization "Test Organization" with "Demo Project" containing development and production environments.

## SDK Usage

### JavaScript/TypeScript
```typescript
import { LiteGateClient } from '@litegate/sdk';

const client = new LiteGateClient({
  clientKey: 'your-sdk-key',
  baseURL: 'http://localhost:8080',
  enableStreaming: true,
});

await client.start();

const enabled = client.boolValue('my-flag', false, {
  key: 'user-123',
  attributes: { plan: 'premium' }
});
```

### React
```tsx
import { LiteGateProvider, useFlag } from '@litegate/sdk/react';

// In App
<LiteGateProvider config={{ clientKey: 'key', baseURL: 'http://localhost:8080' }}>
  <MyComponent />
</LiteGateProvider>

// In component
const showFeature = useFlag('new-feature', false);
```

### Python
```python
from litegate import LiteGateClient, Context

client = LiteGateClient("your-sdk-key", base_url="http://localhost:8080")
ctx = Context(user_key="user-123", attributes={"role": "admin"})

if client.bool_value("feature-flag", default=False, context=ctx):
    # Feature enabled
```

### Go
```go
import "github.com/litegate/lite-gate/pkg/sdk"

client := sdk.NewClient("your-sdk-key", sdk.WithBaseURL("http://localhost:8080"))
ctx := sdk.NewContext("user-123").WithAttribute("plan", "enterprise")

if client.BoolValue("feature-flag", false, ctx) {
    // Feature enabled
}
```
