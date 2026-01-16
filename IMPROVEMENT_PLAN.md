# LiteGate Backend Improvement Plan

## Overall Assessment: Good Foundation with Room for Improvement

The codebase demonstrates solid engineering principles and is better than average. However, there are several areas that need attention to reach expert-level quality.

---

## Strengths

1. **Clean Layered Architecture** - Clear separation: handlers → services → repositories → domain
2. **Interface-Based Design** - Repositories defined as interfaces enabling testability
3. **Proper Transaction Handling** - Explicit commits
4. **Type Safety** - Strong typing with UUIDs, enums, custom types
5. **Security-Conscious** - bcrypt, JWT, RBAC, CSRF protection
6. **Consistent Error Mapping** - Centralized in `response/response.go`

---

## Issues Requiring Attention

### Critical Issues

| Issue | Location | Impact |
|-------|----------|--------|
| No structured logging | Entire codebase | Hard to debug in production |
| Expression cache unbounded | `engine/engine.go:16-17` | Memory leak potential |
| Silent error swallowing | `evaluation_service.go:84-88` | Evaluation failures hidden |
| N+1 queries | `flags.go:207-214`, `flags.go:371-378` | Poor performance at scale |
| No pagination | All List methods | Memory/performance issues |

### Medium Issues

| Issue | Location | Impact |
|-------|----------|--------|
| Duplicate code patterns | Multiple middleware functions | Maintenance burden |
| Hardcoded magic values | `middleware/auth.go:85,88` | Scattered constants |
| No request size limits | `router.go` | DoS vulnerability |
| Missing error context/wrapping | Throughout | Difficult debugging |
| Inconsistent UUID parsing | Handlers use both `GetUUIDParam` and direct parsing | Code inconsistency |

### Minor Issues

| Issue | Location | Impact |
|-------|----------|--------|
| Weak password validation | Only length check | Security gap |
| Duplicated org creation logic | `auth.go:131-146`, `auth.go:281-299` | DRY violation |
| Missing Content-Type validation | All endpoints | Loose input handling |

---

## Phase 1: Critical Infrastructure (High Priority)

### 1.1 Add Structured Logging
Create a proper logging package with context propagation:
- Use `slog` (Go 1.21+) or `zerolog`
- Log request IDs, user IDs, operation names
- Include timing information
- Add log levels (debug, info, warn, error)

**Files affected**: New `internal/logger/logger.go`, all handlers, middleware, services

### 1.2 Bounded Expression Cache (LRU)
Replace unbounded map with LRU cache:
- Use `github.com/hashicorp/golang-lru/v2`
- Set configurable max size (e.g., 10,000 entries)

**Files affected**: `internal/engine/engine.go`

### 1.3 Fix N+1 Queries
Refactor repository methods to use JOINs or batch queries:
- `ListByProject` - fetch variations in single query
- `ListByEnvironment` - fetch variations with flags

**Files affected**: `internal/repository/postgres/flags.go`

### 1.4 Add Pagination
Add offset/limit support to all list endpoints:
- Create `domain.PaginationInput` and `domain.PaginatedResult[T]`
- Update repository interfaces
- Add query params to handlers

**Files affected**: All repositories, handlers with List methods

---

## Phase 2: Robustness Improvements (Medium Priority)

### 2.1 Extract Middleware Helpers
Create reusable middleware building blocks:
- Generic resource access checker
- Consolidate UUID parsing
- Reduce code duplication

**Files affected**: `internal/api/middleware/auth.go`, new `internal/api/middleware/helpers.go`

### 2.2 Add Error Wrapping with Context
Use `fmt.Errorf("%w")` pattern consistently:
- Wrap errors at each layer
- Include operation context
- Create error chain for debugging

**Files affected**: All repository, service, handler files

### 2.3 Extract Constants
Create constants file for magic values:
- SDK key prefixes (`sdk_`, `pk_`)
- Default environments
- Cookie names
- Timeouts

**Files affected**: New `internal/constants/constants.go`, references throughout

### 2.4 Add Request Validation Middleware
- Max body size limit
- Content-Type enforcement
- Rate limiting for SDK endpoints

**Files affected**: `internal/api/router.go`, new middleware

### 2.5 Fix Silent Error Handling in Batch Evaluation
Return partial results with errors:
```go
type BatchEvaluationResult struct {
    Results map[string]*FlagEvaluation
    Errors  map[string]error
}
```

**Files affected**: `internal/service/evaluation_service.go`, `internal/domain/flag.go`

---

## Phase 3: Code Quality & DRY (Lower Priority)

### 3.1 Extract Personal Organization Creation
Create service method to avoid duplication:
- `UserService.CreateWithPersonalOrg()`
- Single source of truth for org creation logic

**Files affected**: `internal/api/handlers/auth.go`, new `internal/service/user_service.go`

### 3.2 Consistent UUID Parsing in Handlers
Standardize on `GetUUIDParam` helper everywhere:
- Remove direct `chi.URLParam` + `uuid.Parse` patterns
- Consistent error responses

**Files affected**: `internal/api/handlers/flags.go`, `rules.go`, others

### 3.3 Enhanced Password Validation
Add complexity requirements:
- Minimum length (configurable)
- Character class requirements (optional)
- Common password check (optional)

**Files affected**: `internal/domain/user.go`

### 3.4 Repository Unit Tests
Add direct repository tests with test database:
- Transaction behavior
- Error cases
- Constraint violations

**Files affected**: New test files in `internal/repository/postgres/`

---

## Phase 4: Advanced Improvements (Future)

### 4.1 API Documentation
- OpenAPI/Swagger spec generation
- Consider `swaggo/swag` for auto-generation

### 4.2 Metrics & Observability
- Prometheus metrics for SDK endpoints
- Request latency histograms
- Flag evaluation counters

### 4.3 Graceful Shutdown
- Handle SIGTERM properly
- Drain in-flight requests
- Close database connections cleanly

### 4.4 Health Check Enhancement
- Database connectivity check
- Dependency health status
- Readiness vs liveness probes

---

## Summary Priority Matrix

| Priority | Improvement | Estimated Effort |
|----------|------------|------------------|
| **P0** | Structured Logging | Medium |
| **P0** | Bounded LRU Cache | Small |
| **P0** | Fix N+1 Queries | Medium |
| **P1** | Add Pagination | Large |
| **P1** | Request Validation Middleware | Small |
| **P1** | Error Wrapping | Medium |
| **P2** | Extract Constants | Small |
| **P2** | Fix Batch Evaluation Errors | Small |
| **P2** | Consolidate Middleware | Medium |
| **P3** | DRY Refactors | Small |
| **P3** | Password Validation | Small |
| **P3** | Repository Tests | Medium |
