# LiteGate Roadmap

> Feature flag management platform for startups and enterprises.
> Target: Production-ready alternative to LaunchDarkly/Unleash.

---

## Status Overview

| Phase | Status | Description |
|-------|--------|-------------|
| Core Platform | COMPLETE | Flags, rules, segments, multi-tenancy |
| Code Quality | COMPLETE | Logging, caching, pagination, rate limiting |
| Audit & History | COMPLETE | Audit logs, flag versioning, activity feed |
| Scheduling & Webhooks | COMPLETE | Scheduled changes, webhook delivery |
| SDKs | COMPLETE | Go, JavaScript, Python SDKs |
| Production Readiness | IN PROGRESS | Deployment, observability, hardening |
| Adoption & DX | PLANNED | CLI, Terraform, OpenAPI, examples |

---

## Completed Features

### Core Platform
- [x] Feature flags with boolean, string, number, JSON types
- [x] Flag variations and default values
- [x] Targeting rules with CEL expressions
- [x] User segments with membership conditions
- [x] Percentage rollouts with deterministic hashing (sticky bucketing)
- [x] Multi-environment support (dev/staging/prod)
- [x] Multi-tenant organizations and projects
- [x] Role-based access control (owner/admin/member, project-level editor/viewer)

### API & Backend
- [x] RESTful API with Chi router
- [x] JWT authentication (7-day tokens)
- [x] OAuth integration (Google, GitHub)
- [x] Rate limiting (1000 req/min)
- [x] Request body size limits (1MB)
- [x] Content-Type validation
- [x] CORS configuration
- [x] Graceful shutdown handling

### Performance & Reliability
- [x] Structured logging with slog (levels, JSON/text format)
- [x] L1 cache (in-memory LRU, 10k entries)
- [x] L2 cache (Redis distributed)
- [x] Multi-level cache with write-through
- [x] Event-driven cache invalidation
- [x] N+1 query fixes in repositories
- [x] Pagination for list endpoints

### Audit & Compliance
- [x] Comprehensive audit logging (who, what, when)
- [x] Before/after diffs for all changes
- [x] Flag version history with snapshots
- [x] Version restore capability
- [x] Activity feed in UI

### Scheduling & Automation
- [x] Scheduled flag enable/disable
- [x] Scheduled rollout percentage changes
- [x] Background scheduler processor
- [x] Webhooks with HMAC signatures
- [x] Webhook delivery tracking with retries
- [x] Webhook management UI

### SDKs
- [x] **Go SDK**: Local evaluation, streaming (SSE), polling
- [x] **JavaScript SDK**: Browser client, React hooks (`useFlag`)
- [x] **Python SDK**: Sync/async clients, SSE support

### Frontend
- [x] React/TypeScript with Vite
- [x] Visual rule builder (CEL expression UI)
- [x] Segment management
- [x] Flag detail with targeting, rollout, scheduling
- [x] Webhooks configuration
- [x] Playground for testing evaluations
- [x] Insights dashboard
- [x] Global search

### Testing
- [x] Backend unit tests (services, engine, parser)
- [x] Integration tests with testcontainers
- [x] E2E tests with Playwright
- [x] SDK test suites
- [x] CI pipeline (GitHub Actions)

---

## In Progress: Production Readiness

### Observability (Priority: HIGH)

| Task | Status | Notes |
|------|--------|-------|
| Prometheus metrics endpoint | TODO | Plugin interface exists, needs implementation |
| Request latency histograms | TODO | |
| Flag evaluation counters | TODO | Per-flag, per-environment |
| Cache hit/miss rates | TODO | |
| OpenTelemetry tracing | TODO | Dependencies imported, not wired |
| Grafana dashboard templates | TODO | |

### Security Hardening (Priority: HIGH)

| Task | Status | Notes |
|------|--------|-------|
| Hash SDK keys in database | TODO | Currently stored plain |
| API key rotation endpoint | TODO | |
| Email verification on signup | TODO | |
| Password complexity rules | TODO | Currently only length check |
| MFA/2FA support | TODO | Enterprise requirement |
| Security scanning in CI | TODO | Add Snyk/Dependabot |

### Deployment (Priority: HIGH)

| Task | Status | Notes |
|------|--------|-------|
| Kubernetes manifests | TODO | |
| Helm chart | TODO | |
| Production configuration guide | TODO | TLS, secrets, scaling |
| Redis-backed rate limiting | TODO | Current is in-memory only |
| Health check improvements | TODO | Readiness vs liveness probes |
| Backup/restore procedures | TODO | |

---

## Planned: Developer Experience & Adoption

### Documentation (Priority: HIGH)

| Task | Status | Notes |
|------|--------|-------|
| OpenAPI/Swagger spec | TODO | Use swaggo for auto-generation |
| Interactive API explorer | TODO | Host at /api/docs |
| SDK README overhaul | TODO | Each SDK needs comprehensive docs |
| Migration guide from LaunchDarkly | TODO | |
| Self-hosting guide | TODO | |
| Example projects | TODO | React, Node, Python examples |

### Developer Tools (Priority: MEDIUM)

| Task | Status | Notes |
|------|--------|-------|
| CLI tool (`litegate`) | TODO | Flag management from terminal |
| Terraform provider | TODO | Infrastructure as code |
| GitHub Action | TODO | Flag validation in PRs |
| VS Code extension | TODO | Flag key autocomplete |

### Testing Improvements (Priority: MEDIUM)

| Task | Status | Notes |
|------|--------|-------|
| Repository layer tests | TODO | Currently 0% coverage |
| Frontend unit tests | TODO | Vitest setup exists, needs tests |
| Coverage reporting in CI | TODO | Add badges, enforce thresholds |
| Fix flaky E2E tests | TODO | 4 known failing tests |
| Load/performance testing | TODO | |

### Error Handling (Priority: MEDIUM)

| Task | Status | Notes |
|------|--------|-------|
| Error wrapping with context | TODO | Use `fmt.Errorf("%w")` consistently |
| Field-level validation errors | TODO | Structured error responses |
| Fix silent errors in batch evaluation | TODO | Return partial results with errors |

---

## Future: Advanced Features

### Analytics & Insights
- [ ] Flag evaluation time-series (hourly buckets)
- [ ] Stale flag detection (not evaluated in X days)
- [ ] Flags always returning same value detection
- [ ] SDK health dashboard (connections, errors)
- [ ] A/B testing with statistical significance

### Enterprise Features
- [ ] SSO/SAML authentication
- [ ] SCIM user provisioning
- [ ] Approval workflows for flag changes
- [ ] Custom roles and permissions
- [ ] Multi-region support
- [ ] Flag dependencies (flag X requires flag Y)

### Platform Expansion
- [ ] Import/export flags as JSON
- [ ] LaunchDarkly import format
- [ ] Kill switch (global disable all flags)
- [ ] Targeting by IP/geolocation
- [ ] Gradual rollout automation (auto-increase %)
- [ ] Mobile SDKs (React Native, Flutter)
- [ ] Slack/Discord webhook templates

---

## Technical Decisions

### Resolved
- **Background Jobs**: Goroutines + ticker (simple, no external deps)
- **Real-time Updates**: SSE for SDK streaming (simpler than WebSockets)
- **SDK Packaging**: Monorepo (easier cross-SDK consistency)
- **Caching**: Optional Redis L2, memory-only works for single instance

### Open
- **Analytics Storage**: PostgreSQL adequate? Consider TimescaleDB for time-series
- **Metrics Backend**: Prometheus native or support multiple exporters?
- **API Versioning**: URL path (/v1/) or header-based?

---

## Success Criteria for v1.0

### Must Have
- [ ] Production deployment documentation
- [ ] Prometheus metrics endpoint
- [ ] OpenAPI specification
- [ ] SDK keys hashed in database
- [ ] Email verification flow
- [ ] 80%+ backend test coverage

### Should Have
- [ ] Kubernetes Helm chart
- [ ] CLI tool for flag management
- [ ] Migration guide from competitors
- [ ] OpenTelemetry tracing

### Nice to Have
- [ ] Terraform provider
- [ ] GitHub Action for PR validation
- [ ] A/B testing support

---

## Contributing

See [CLAUDE.md](./CLAUDE.md) for development setup and architecture details.

Priority areas for contribution:
1. Prometheus metrics implementation (`internal/plugin/prometheus.go`)
2. SDK documentation improvements
3. Kubernetes deployment manifests
4. Repository layer test coverage
