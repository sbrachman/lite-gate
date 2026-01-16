# LiteGate Product Roadmap

## Goal: Production-Ready Feature Flag Platform for Startups

Current State: ~40% complete for MVP
Target: Viable LaunchDarkly/Statsig alternative for small-medium companies

---

## Phase 1: Code Quality & Stability (COMPLETED)

Foundation work before adding features. Prevents technical debt accumulation.

### 1.1 Structured Logging
- [x] Add `slog` logging package (internal/logger/logger.go)
- [x] Log all API requests with request ID, user ID, duration (middleware/logging.go)
- [x] Log flag evaluations (flag key, result, rule matched)
- [x] Add log levels configurable via environment

### 1.2 Performance Fixes
- [x] Replace unbounded expression cache with LRU (max 10k entries) (engine/engine.go)
- [x] Fix N+1 queries in `ListByProject` and `ListByEnvironment` (repository/postgres/flags.go)
- [x] Add database query logging in development mode

### 1.3 API Hardening
- [x] Add request body size limits (1MB default) (middleware/security.go)
- [x] Add rate limiting middleware for SDK endpoints (middleware/security.go)
- [x] Add Content-Type validation (middleware/security.go RequireJSON)
- [ ] Add graceful shutdown handling (future)

### 1.4 Pagination
- [x] Create `PaginationInput` and `PaginatedResult` types (domain/pagination.go)
- [x] Add pagination to List endpoints (ListByProjectPaginated)
- [ ] Update UI to handle paginated responses (frontend work)

---

## Phase 2: Audit & History (COMPLETED)

Critical for trust and debugging. Required for any serious adoption.

### 2.1 Enhanced Audit Logging
- [x] Log all flag changes (create, update, delete, toggle) (service/audit_service.go)
- [x] Log rule changes with before/after values (diffRules, diffFlags, diffSegments)
- [x] Log user actions (who, what, when) (CreateAuditLogInput with UserID)
- [x] Store audit logs with retention policy (migration 006_audit_enhancements)

### 2.2 Flag Versioning
- [x] Store flag snapshots on each change (domain/flag_version.go)
- [x] Create `flag_versions` table with full state (migration 007_flag_versions)
- [x] API endpoint: `GET /flags/{id}/versions` (handlers/flag_version.go)
- [x] API endpoint: `POST /flags/{id}/versions/restore` (handlers/flag_version.go)
- [x] Service for creating/restoring versions (service/flag_version_service.go)

### 2.3 Audit Log API
- [x] API endpoints for audit logs (handlers/audit.go)
- [x] List by project, flag, rule, segment
- [x] Activity feed on flag detail page (FlagDetail.tsx)
- [ ] Global activity log page (future)

---

## Phase 3: Advanced Targeting (IN PROGRESS)

Makes the platform actually useful for real rollouts.

### 3.1 Percentage Rollouts Enhancement (COMPLETED)
- [x] Add `rolloutPercentage` field to flag_environments (migration 008)
- [x] Sticky bucketing using deterministic hashing (evaluation/evaluator.go)
- [x] API endpoint to set rollout: `PUT /flags/{id}/rollout/{envId}`
- [x] Evaluation service checks flag-level rollout before rules
- [x] UI slider for percentage (0-100%) (FlagDetail.tsx)
- [ ] Show current rollout status in flag list (future)

### 3.2 User Targeting UI (COMPLETED)
- [x] Visual rule builder in UI (not just raw expressions)
- [x] Common templates: "Email contains", "User ID in list", "Country equals"
- [x] Segment picker in rule creation
- [ ] Test targeting with sample user context (Next)

### 3.3 Segments Enhancement (COMPLETED)
- [x] UI for creating/editing segments
- [ ] Segment membership preview (test if user matches)
- [x] Reusable segments across flags
- [ ] Segment sync status indicator (future)

---

## Phase 4: JavaScript/React SDK (Week 4-5)

**Critical for adoption.** No one uses raw HTTP.

### 4.1 Core JS SDK (`@litegate/js-sdk`)
- [ ] Initialize with client key
- [ ] `getFlag(key, defaultValue)` method
- [ ] `getAllFlags()` method
- [ ] Automatic polling for updates (configurable interval)
- [ ] Event emitter for flag changes
- [ ] LocalStorage caching for offline/fast init
- [ ] TypeScript support

### 4.2 React SDK (`@litegate/react-sdk`)
- [ ] `<LiteGateProvider>` context provider
- [ ] `useFlag(key, defaultValue)` hook
- [ ] `useFlags()` hook for all flags
- [ ] `<Feature flag="key">` component
- [ ] SSR support (initial values prop)
- [ ] Suspense support (optional)

### 4.3 SDK Infrastructure
- [ ] SDK bootstrapping endpoint (all flags in one call)
- [ ] ETag support for conditional requests
- [ ] Streaming updates (SSE) - optional v2

---

## Phase 5: Node.js/Server SDK (Week 5-6)

For backend feature flags.

### 5.1 Node.js SDK (`@litegate/node-sdk`)
- [ ] Initialize with server SDK key
- [ ] `evaluate(flagKey, context)` method
- [ ] `getAllFlags(context)` method
- [ ] Local evaluation mode (fetch definitions, evaluate locally)
- [ ] Caching with configurable TTL
- [ ] Graceful degradation (return defaults on error)

### 5.2 Server SDK Improvements
- [ ] Batch evaluation endpoint optimization
- [ ] Server-side events tracking endpoint
- [ ] SDK usage analytics (which flags evaluated)

---

## Phase 6: Scheduling & Automation (IN PROGRESS)

Key differentiator for workflows.

### 6.1 Flag Scheduling (COMPLETED)
- [x] Add `scheduled_changes` table (migration 009)
- [x] Schedule enable/disable at specific datetime
- [x] Schedule percentage rollout changes
- [x] Background processor for execution (scheduler_service.go StartBackgroundProcessor)
- [x] API endpoints: GET/POST/DELETE /flags/{id}/schedule
- [x] Tests for scheduler service
- [x] UI: Date/time picker for scheduling (FlagDetail.tsx)
- [ ] Email notification when schedule executes (future)

### 6.2 Webhooks (COMPLETED)
- [x] Add `webhooks` and `webhook_deliveries` tables (migration 010)
- [x] Trigger on: flag.created, flag.updated, flag.toggled, flag.deleted, rule events
- [x] HMAC signature for webhook verification (X-LiteGate-Signature header)
- [x] Webhook delivery logs with response status tracking
- [x] API endpoints for webhook CRUD (handlers/webhook.go)
- [x] Service for webhook delivery (service/webhook_service.go)
- [x] Tests for webhook service
- [x] UI for managing webhooks (pages/Webhooks.tsx)
- [ ] Slack/Discord webhook templates (future)

### 6.3 Kill Switch
- [ ] Global "disable all flags" for environment
- [ ] Per-flag emergency disable (bypasses rules)
- [ ] Prominent UI button with confirmation
- [ ] Audit log entry for kill switch activation

---

## Phase 7: Analytics & Insights (Week 7-8)

Understanding flag usage and impact.

### 7.1 Flag Analytics
- [ ] Track flag evaluation counts per flag/environment
- [ ] Store in time-series (hourly buckets)
- [ ] API endpoint: `GET /flags/{id}/analytics`
- [ ] UI: Evaluation graph on flag detail page

### 7.2 Stale Flag Detection
- [ ] Identify flags not evaluated in X days
- [ ] Identify flags always returning same value
- [ ] "Stale flags" report page
- [ ] Suggest flags for cleanup

### 7.3 SDK Health Dashboard
- [ ] Track SDK connections per environment
- [ ] Last seen timestamp per SDK instance
- [ ] Error rate monitoring
- [ ] UI dashboard for SDK health

---

## Phase 8: Polish & Production Readiness (Week 8-9)

Final touches for production deployment.

### 8.1 Import/Export
- [ ] Export flags as JSON
- [ ] Import flags from JSON
- [ ] LaunchDarkly format import (stretch goal)

### 8.2 Documentation
- [ ] API documentation (OpenAPI/Swagger)
- [ ] SDK documentation with examples
- [ ] Getting started guide
- [ ] Self-hosting guide

### 8.3 Production Infrastructure
- [ ] Redis caching layer for SDK endpoints
- [ ] Health check improvements (DB, Redis)
- [ ] Prometheus metrics endpoint
- [ ] Docker Compose for full stack
- [ ] Kubernetes Helm chart (optional)

---

## Phase 9: Future / Enterprise (Post-MVP)

Not needed for initial launch but good to plan for.

- [ ] SSO/SAML authentication
- [ ] Approval workflows
- [ ] Custom roles and permissions
- [ ] Multi-region support
- [ ] A/B testing with metrics integration
- [ ] Python SDK
- [ ] Go SDK
- [ ] Mobile SDKs (React Native, Flutter)

---

## Milestone Summary

| Milestone | Phases | Outcome |
|-----------|--------|---------|
| **M1: Stable Backend** | 1 | Production-ready API |
| **M2: Audit & Trust** | 2 | Compliance-ready, debuggable |
| **M3: Usable Targeting** | 3 | Real rollout capabilities |
| **M4: Frontend SDK** | 4 | React apps can integrate |
| **M5: Backend SDK** | 5 | Node.js apps can integrate |
| **M6: Automation** | 6 | Scheduling, webhooks, kill switch |
| **M7: Insights** | 7 | Usage analytics, stale detection |
| **M8: Launch Ready** | 8 | Documentation, import/export |

---

## Success Criteria for MVP Launch

- [ ] 2 SDKs working (JS + Node)
- [ ] Flag scheduling functional
- [ ] Audit logs viewable in UI
- [ ] Webhooks working
- [ ] Documentation complete
- [ ] Can demo full workflow: create flag → target users → gradual rollout → monitor → cleanup

---

## Technical Decisions to Make

1. **Background Jobs**: Use goroutines + ticker, or external job queue (Redis-based)?
2. **Real-time Updates**: Polling vs SSE vs WebSocket for SDK updates?
3. **Analytics Storage**: PostgreSQL time-series, or dedicated (TimescaleDB, ClickHouse)?
4. **SDK Packaging**: Monorepo or separate repos per SDK?
5. **Caching**: In-memory only, or Redis required?
