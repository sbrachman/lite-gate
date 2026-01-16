# LiteGate Testing Plan

## Current State Analysis

### Coverage Summary

| Layer | Coverage | Status |
|-------|----------|--------|
| Backend Services | 100% | Good |
| Backend Engine/Parser | 100% | Good |
| Backend Handlers | 46% | Needs Work |
| Backend Repositories | 0% | Critical Gap |
| Backend Domain Models | 6% | Critical Gap |
| Backend Middleware | 25% | Needs Work |
| Frontend Unit Tests | 0% | Critical Gap |
| Frontend E2E Tests | 29 tests | Good baseline |

### Key Findings

**Strengths:**
- Service layer well-tested with mocks
- Expression engine thoroughly tested
- E2E tests cover critical user flows
- Good mock infrastructure in `testutil/mocks/`

**Critical Gaps:**
- Zero repository (database) tests
- Zero frontend unit tests
- Missing handler tests for core CRUD operations
- Domain validation logic untested
- New features (webhooks, scheduling, rollout) lack comprehensive tests

---

## Testing Strategy

### Test Pyramid Approach

```
        /\
       /  \     E2E Tests (Playwright)
      /----\    - Critical user journeys
     /      \   - Cross-browser testing
    /--------\
   /          \ Integration Tests
  /            \ - API + Database
 /--------------\ - Multi-service flows
/                \
/  Unit Tests     \ - Fast, isolated
/  (Go + Vitest)   \ - Mock dependencies
/--------------------\
```

### Test Categories

1. **Unit Tests** - Fast, isolated, mock dependencies
2. **Integration Tests** - Real database, test API endpoints
3. **E2E Tests** - Browser-based, full stack
4. **Contract Tests** - API schema validation (future)

---

## Phase 1: Critical Infrastructure (Priority: URGENT)

### 1.1 Set Up Frontend Unit Testing

**Install Vitest + React Testing Library:**
```bash
cd ui
npm install -D vitest @testing-library/react @testing-library/jest-dom @testing-library/user-event jsdom @vitejs/plugin-react msw
```

**Create `ui/vitest.config.ts`:**
```typescript
import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.test.{ts,tsx}'],
    coverage: {
      provider: 'v8',
      reporter: ['text', 'html'],
      exclude: ['node_modules/', 'src/test/'],
    },
  },
})
```

**Create `ui/src/test/setup.ts`:**
```typescript
import '@testing-library/jest-dom'
import { afterEach } from 'vitest'
import { cleanup } from '@testing-library/react'

afterEach(() => {
  cleanup()
})
```

**Add to `ui/package.json`:**
```json
{
  "scripts": {
    "test:unit": "vitest",
    "test:unit:coverage": "vitest --coverage",
    "test:unit:ui": "vitest --ui"
  }
}
```

### 1.2 Set Up Backend Integration Test Database

**Create `docker-compose.test.yml`:**
```yaml
version: '3.8'
services:
  postgres-test:
    image: postgres:15-alpine
    environment:
      POSTGRES_USER: litegate_test
      POSTGRES_PASSWORD: litegate_test
      POSTGRES_DB: litegate_test
    ports:
      - "5433:5432"
    tmpfs:
      - /var/lib/postgresql/data
```

**Create `internal/repository/postgres/testutil.go`:**
```go
package postgres

import (
    "context"
    "os"
    "testing"
)

func SetupTestDB(t *testing.T) *DB {
    t.Helper()

    url := os.Getenv("TEST_DATABASE_URL")
    if url == "" {
        url = "postgresql://litegate_test:litegate_test@localhost:5433/litegate_test?sslmode=disable"
    }

    db, err := New(context.Background(), url)
    if err != nil {
        t.Fatalf("Failed to connect to test database: %v", err)
    }

    t.Cleanup(func() {
        db.Close()
    })

    return db
}

func CleanupTestData(t *testing.T, db *DB) {
    t.Helper()
    tables := []string{
        "webhook_deliveries", "webhooks", "scheduled_changes",
        "flag_versions", "rules", "flag_environments", "flags",
        "environments", "project_members", "projects",
        "organization_members", "organizations", "users", "audit_logs",
    }
    for _, table := range tables {
        _, _ = db.Pool.Exec(context.Background(), "TRUNCATE "+table+" CASCADE")
    }
}
```

---

## Phase 2: Backend Repository Tests (Priority: HIGH)

### 2.1 Repository Test Files to Create

| File | Priority | Complexity |
|------|----------|------------|
| `users_test.go` | High | Medium |
| `projects_test.go` | High | Medium |
| `environments_test.go` | High | Medium |
| `flags_test.go` | Critical | High |
| `rules_test.go` | Critical | High |
| `webhooks_test.go` | High | Medium |
| `scheduled_changes_test.go` | High | Medium |
| `audit_test.go` | Medium | Low |
| `segments_test.go` | Medium | Medium |
| `organizations_test.go` | Medium | Medium |
| `permissions_test.go` | Medium | High |
| `flag_versions_test.go` | Medium | Low |

### 2.2 Example: `flags_test.go`

```go
package postgres

import (
    "context"
    "testing"

    "github.com/google/uuid"
    "github.com/litegate/lite-gate/internal/domain"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestFlagRepository_Create(t *testing.T) {
    db := SetupTestDB(t)
    defer CleanupTestData(t, db)

    repo := NewFlagRepository(db)
    ctx := context.Background()

    // Setup: Create project first
    projectID := createTestProject(t, db)

    tests := []struct {
        name    string
        input   domain.CreateFlagInput
        wantErr bool
    }{
        {
            name: "valid boolean flag",
            input: domain.CreateFlagInput{
                ProjectID:    projectID,
                Key:          "test-flag",
                Name:         "Test Flag",
                Type:         domain.FlagTypeBoolean,
                DefaultValue: []byte("true"),
            },
            wantErr: false,
        },
        {
            name: "duplicate key fails",
            input: domain.CreateFlagInput{
                ProjectID:    projectID,
                Key:          "test-flag", // same as above
                Name:         "Another Flag",
                Type:         domain.FlagTypeBoolean,
                DefaultValue: []byte("false"),
            },
            wantErr: true,
        },
        {
            name: "invalid project ID fails",
            input: domain.CreateFlagInput{
                ProjectID:    uuid.New(), // non-existent
                Key:          "orphan-flag",
                Name:         "Orphan Flag",
                Type:         domain.FlagTypeBoolean,
                DefaultValue: []byte("true"),
            },
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            flag, err := repo.Create(ctx, tt.input)
            if tt.wantErr {
                assert.Error(t, err)
                return
            }
            require.NoError(t, err)
            assert.Equal(t, tt.input.Key, flag.Key)
            assert.Equal(t, tt.input.Name, flag.Name)
        })
    }
}

func TestFlagRepository_SetRolloutPercentage(t *testing.T) {
    db := SetupTestDB(t)
    defer CleanupTestData(t, db)

    repo := NewFlagRepository(db)
    ctx := context.Background()

    // Setup
    projectID := createTestProject(t, db)
    envID := createTestEnvironment(t, db, projectID)
    flag := createTestFlag(t, db, projectID)

    tests := []struct {
        name       string
        percentage *int
        wantErr    bool
    }{
        {"set to 50%", intPtr(50), false},
        {"set to 0%", intPtr(0), false},
        {"set to 100%", intPtr(100), false},
        {"set to nil (full rollout)", nil, false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := repo.SetRolloutPercentage(ctx, flag.ID, envID, tt.percentage)
            if tt.wantErr {
                assert.Error(t, err)
                return
            }
            require.NoError(t, err)

            // Verify
            env, err := repo.GetFlagEnvironment(ctx, flag.ID, envID)
            require.NoError(t, err)
            assert.Equal(t, tt.percentage, env.RolloutPercentage)
        })
    }
}

func intPtr(i int) *int { return &i }
```

### 2.3 Test Cases Required per Repository

**FlagRepository (Critical):**
- [ ] Create flag with all types (boolean, string, number, json)
- [ ] Create flag with variations
- [ ] Get flag by ID
- [ ] Get flag by key
- [ ] List flags by project (with pagination)
- [ ] Update flag
- [ ] Delete flag (cascade to rules)
- [ ] Set/Get flag environment state
- [ ] Set rollout percentage
- [ ] List by environment (for SDK)

**WebhookRepository:**
- [ ] Create webhook
- [ ] Get by ID
- [ ] List by project
- [ ] List by project and event type
- [ ] Update webhook (partial updates)
- [ ] Delete webhook (cascade to deliveries)
- [ ] Create delivery record
- [ ] Update delivery with response
- [ ] List deliveries with limit

**ScheduledChangeRepository:**
- [ ] Create scheduled change
- [ ] Get by ID
- [ ] List by flag
- [ ] List pending (before time)
- [ ] Cancel change
- [ ] Mark executed
- [ ] Mark failed with error

---

## Phase 3: Backend Handler Tests (Priority: HIGH)

### 3.1 Handler Test Files to Create

| File | Priority | Tests Needed |
|------|----------|--------------|
| `webhook_test.go` | High | 8-10 tests |
| `schedule_test.go` | High | 6-8 tests |
| `environments_test.go` | High | 6-8 tests |
| `projects_test.go` | Medium | 6-8 tests |
| `organizations_test.go` | Medium | 8-10 tests |
| `segments_test.go` | Medium | 6-8 tests |

### 3.2 Example: `webhook_test.go`

```go
package handlers

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/go-chi/chi/v5"
    "github.com/google/uuid"
    "github.com/litegate/lite-gate/internal/domain"
    "github.com/litegate/lite-gate/internal/service"
    "github.com/litegate/lite-gate/testutil/mocks"
    "github.com/stretchr/testify/assert"
)

func TestWebhookHandler_CreateWebhook(t *testing.T) {
    tests := []struct {
        name       string
        projectID  string
        body       map[string]interface{}
        mockSetup  func(*mocks.MockWebhookRepository)
        wantStatus int
    }{
        {
            name:      "valid webhook",
            projectID: uuid.New().String(),
            body: map[string]interface{}{
                "name":   "Test Webhook",
                "url":    "https://example.com/webhook",
                "events": []string{"flag.created", "flag.updated"},
            },
            mockSetup: func(m *mocks.MockWebhookRepository) {
                m.CreateFunc = func(ctx context.Context, input domain.CreateWebhookInput) (*domain.Webhook, error) {
                    return &domain.Webhook{
                        ID:      uuid.New(),
                        Name:    input.Name,
                        URL:     input.URL,
                        Events:  input.Events,
                        Enabled: true,
                    }, nil
                }
            },
            wantStatus: http.StatusCreated,
        },
        {
            name:      "missing name",
            projectID: uuid.New().String(),
            body: map[string]interface{}{
                "url":    "https://example.com/webhook",
                "events": []string{"flag.created"},
            },
            mockSetup:  func(m *mocks.MockWebhookRepository) {},
            wantStatus: http.StatusBadRequest,
        },
        {
            name:      "missing events",
            projectID: uuid.New().String(),
            body: map[string]interface{}{
                "name": "Test Webhook",
                "url":  "https://example.com/webhook",
            },
            mockSetup:  func(m *mocks.MockWebhookRepository) {},
            wantStatus: http.StatusBadRequest,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            mockRepo := &mocks.MockWebhookRepository{}
            tt.mockSetup(mockRepo)

            svc := service.NewWebhookService(mockRepo)
            handler := NewWebhookHandler(svc)

            body, _ := json.Marshal(tt.body)
            req := httptest.NewRequest("POST", "/", bytes.NewReader(body))
            req.Header.Set("Content-Type", "application/json")

            // Add chi URL params
            rctx := chi.NewRouteContext()
            rctx.URLParams.Add("projectId", tt.projectID)
            req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

            w := httptest.NewRecorder()
            handler.CreateWebhook(w, req)

            assert.Equal(t, tt.wantStatus, w.Code)
        })
    }
}

func TestWebhookHandler_ListDeliveries(t *testing.T) {
    // Test delivery history listing
}

func TestWebhookHandler_SecretMasking(t *testing.T) {
    // Verify secrets are masked in responses
}
```

---

## Phase 4: Frontend Unit Tests (Priority: HIGH)

### 4.1 Component Tests to Create

| Component | Priority | Test Cases |
|-----------|----------|------------|
| `useAuth.ts` | Critical | 6-8 tests |
| `api.ts` | Critical | 10-15 tests |
| `ConditionBuilder.tsx` | High | 8-10 tests |
| `Button.tsx` | Medium | 4-6 tests |
| `Toggle.tsx` | Medium | 3-4 tests |
| `Input.tsx` | Medium | 4-6 tests |

### 4.2 Example: `useAuth.test.ts`

```typescript
import { renderHook, act, waitFor } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { useAuth } from './useAuth'
import { auth } from '../services/api'

// Mock the API
vi.mock('../services/api', () => ({
  auth: {
    me: vi.fn(),
    logout: vi.fn(),
  },
}))

// Mock localStorage
const localStorageMock = {
  getItem: vi.fn(),
  setItem: vi.fn(),
  removeItem: vi.fn(),
}
Object.defineProperty(window, 'localStorage', { value: localStorageMock })

describe('useAuth', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorageMock.getItem.mockReturnValue(null)
  })

  it('should start with loading state', () => {
    const { result } = renderHook(() => useAuth())
    expect(result.current.loading).toBe(true)
    expect(result.current.user).toBe(null)
  })

  it('should load user when token exists', async () => {
    const mockUser = { id: '1', email: 'test@example.com', name: 'Test' }
    localStorageMock.getItem.mockReturnValue('valid-token')
    vi.mocked(auth.me).mockResolvedValue(mockUser)

    const { result } = renderHook(() => useAuth())

    await waitFor(() => {
      expect(result.current.loading).toBe(false)
    })

    expect(result.current.user).toEqual(mockUser)
  })

  it('should clear state on logout', async () => {
    const mockUser = { id: '1', email: 'test@example.com', name: 'Test' }
    localStorageMock.getItem.mockReturnValue('valid-token')
    vi.mocked(auth.me).mockResolvedValue(mockUser)
    vi.mocked(auth.logout).mockResolvedValue(undefined)

    const { result } = renderHook(() => useAuth())

    await waitFor(() => {
      expect(result.current.user).toEqual(mockUser)
    })

    await act(async () => {
      await result.current.logout()
    })

    expect(localStorageMock.removeItem).toHaveBeenCalledWith('token')
    expect(result.current.user).toBe(null)
  })

  it('should handle token from URL query params (OAuth callback)', async () => {
    // Test OAuth callback flow
  })

  it('should handle API errors gracefully', async () => {
    localStorageMock.getItem.mockReturnValue('invalid-token')
    vi.mocked(auth.me).mockRejectedValue(new Error('Unauthorized'))

    const { result } = renderHook(() => useAuth())

    await waitFor(() => {
      expect(result.current.loading).toBe(false)
    })

    expect(result.current.user).toBe(null)
    expect(localStorageMock.removeItem).toHaveBeenCalledWith('token')
  })
})
```

### 4.3 Example: `api.test.ts`

```typescript
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { webhooks, flags, scheduledChanges } from './api'

const server = setupServer()

beforeAll(() => server.listen())
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

describe('webhooks API', () => {
  it('should create a webhook', async () => {
    const mockWebhook = {
      id: '123',
      name: 'Test Webhook',
      url: 'https://example.com',
      events: ['flag.created'],
      enabled: true,
    }

    server.use(
      http.post('/api/v1/projects/:projectId/webhooks', () => {
        return HttpResponse.json(mockWebhook, { status: 201 })
      })
    )

    const result = await webhooks.create('project-1', {
      name: 'Test Webhook',
      url: 'https://example.com',
      events: ['flag.created'],
    })

    expect(result).toEqual(mockWebhook)
  })

  it('should mask secrets in webhook response', async () => {
    server.use(
      http.get('/api/v1/webhooks/:id', () => {
        return HttpResponse.json({
          id: '123',
          secret: '********', // Backend masks this
        })
      })
    )

    const result = await webhooks.get('123')
    expect(result.secret).toBe('********')
  })

  it('should handle API errors', async () => {
    server.use(
      http.post('/api/v1/projects/:projectId/webhooks', () => {
        return HttpResponse.json({ error: 'Validation failed' }, { status: 400 })
      })
    )

    await expect(
      webhooks.create('project-1', { name: '', url: '', events: [] })
    ).rejects.toThrow('Validation failed')
  })
})

describe('scheduledChanges API', () => {
  it('should create a scheduled change', async () => {
    // Test scheduling
  })

  it('should cancel a scheduled change', async () => {
    // Test cancellation
  })
})
```

### 4.4 Example: `ConditionBuilder.test.tsx`

```typescript
import { render, screen, fireEvent } from '@testing-library/react'
import { describe, it, expect, vi } from 'vitest'
import ConditionBuilder, { groupsToCEL } from './ConditionBuilder'

describe('ConditionBuilder', () => {
  it('renders initial empty state', () => {
    const onChange = vi.fn()
    render(<ConditionBuilder onChange={onChange} />)

    expect(screen.getByText('Add Condition')).toBeInTheDocument()
  })

  it('adds a condition when clicking add button', () => {
    const onChange = vi.fn()
    render(<ConditionBuilder onChange={onChange} />)

    fireEvent.click(screen.getByText('Add Condition'))

    expect(screen.getByRole('combobox')).toBeInTheDocument() // attribute selector
  })

  it('generates correct CEL expression for equals', () => {
    const groups = [{
      logicOperator: 'AND',
      conditions: [{
        attribute: 'user.country',
        operator: 'equals',
        value: 'US',
        valueType: 'string',
      }],
    }]

    const cel = groupsToCEL(groups)
    expect(cel).toBe('user.country == "US"')
  })

  it('generates correct CEL for contains operator', () => {
    const groups = [{
      logicOperator: 'AND',
      conditions: [{
        attribute: 'user.email',
        operator: 'contains',
        value: '@example.com',
        valueType: 'string',
      }],
    }]

    const cel = groupsToCEL(groups)
    expect(cel).toBe('user.email.contains("@example.com")')
  })

  it('handles multiple conditions with AND', () => {
    // Test AND logic
  })

  it('handles OR between groups', () => {
    // Test OR logic
  })
})
```

---

## Phase 5: Domain Validation Tests (Priority: MEDIUM)

### 5.1 Domain Test Files to Create

```go
// internal/domain/webhook_test.go
package domain

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestCreateWebhookInput_Validate(t *testing.T) {
    tests := []struct {
        name    string
        input   CreateWebhookInput
        wantErr error
    }{
        {
            name: "valid input",
            input: CreateWebhookInput{
                Name:   "Test Webhook",
                URL:    "https://example.com/webhook",
                Events: []WebhookEventType{WebhookEventFlagCreated},
            },
            wantErr: nil,
        },
        {
            name: "missing name",
            input: CreateWebhookInput{
                URL:    "https://example.com/webhook",
                Events: []WebhookEventType{WebhookEventFlagCreated},
            },
            wantErr: ErrNameRequired,
        },
        {
            name: "missing URL",
            input: CreateWebhookInput{
                Name:   "Test Webhook",
                Events: []WebhookEventType{WebhookEventFlagCreated},
            },
            wantErr: ErrWebhookURLRequired,
        },
        {
            name: "empty events",
            input: CreateWebhookInput{
                Name:   "Test Webhook",
                URL:    "https://example.com/webhook",
                Events: []WebhookEventType{},
            },
            wantErr: ErrWebhookEventsRequired,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.input.Validate()
            assert.Equal(t, tt.wantErr, err)
        })
    }
}

func TestScheduledChangeInput_Validate(t *testing.T) {
    // Test scheduled change validation
}
```

---

## Phase 6: E2E Test Improvements (Priority: MEDIUM)

### 6.1 Fix Failing E2E Tests

Current failing tests:
- [ ] "Flag Targeting Rules: should add multiple conditions"
- [ ] "Data Isolation: User data between different users"
- [ ] "Settings: Projects: should create a new project"
- [ ] "Flag Targeting Rules: Condition using visual builder"

### 6.2 Add Missing E2E Tests

| Feature | Tests Needed |
|---------|--------------|
| Webhooks | Create, edit, delete, toggle, view deliveries |
| Scheduling | Create schedule, cancel, verify execution |
| Rollout | Set percentage, verify slider, save |
| Activity Feed | View logs, expand changes |
| Flag Versions | List versions, restore |

### 6.3 Example: `webhooks.spec.ts`

```typescript
import { test, expect } from '@playwright/test'

test.describe('Webhooks', () => {
  test.beforeEach(async ({ page }) => {
    // Login
    await page.goto('/login')
    await page.fill('input[type="email"]', 'test@example.com')
    await page.fill('input[type="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('/')

    // Navigate to webhooks
    await page.click('text=Webhooks')
    await page.waitForURL('/webhooks')
  })

  test('should create a new webhook', async ({ page }) => {
    await page.click('text=Add Webhook')

    await page.fill('input[placeholder*="Slack"]', 'Test Webhook')
    await page.fill('input[type="url"]', 'https://httpbin.org/post')

    // Select events
    await page.click('text=Flag Created')
    await page.click('text=Flag Toggled')

    await page.click('button:has-text("Create")')

    await expect(page.locator('text=Test Webhook')).toBeVisible()
  })

  test('should toggle webhook enabled state', async ({ page }) => {
    // Find existing webhook and toggle
    const toggle = page.locator('[role="switch"]').first()
    await toggle.click()

    await expect(page.locator('text=Webhook disabled')).toBeVisible()
  })

  test('should delete a webhook', async ({ page }) => {
    await page.click('button:has-text("Delete")').first()
    await page.click('text=Confirm') // If there's a confirmation

    await expect(page.locator('text=Webhook deleted')).toBeVisible()
  })
})
```

---

## Phase 7: Integration Tests (Priority: MEDIUM)

### 7.1 API Integration Tests

```go
// internal/api/webhook_integration_test.go
//go:build integration

package api

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/stretchr/testify/require"
)

func TestWebhookAPI_Integration(t *testing.T) {
    // Setup test server with real database
    server, cleanup := setupTestServer(t)
    defer cleanup()

    // Get auth token
    token := loginTestUser(t, server)

    t.Run("full webhook lifecycle", func(t *testing.T) {
        // Create webhook
        createResp := makeRequest(t, server, "POST", "/api/v1/projects/"+testProjectID+"/webhooks",
            map[string]interface{}{
                "name": "Integration Test Webhook",
                "url": "https://httpbin.org/post",
                "events": []string{"flag.created"},
            }, token)
        require.Equal(t, http.StatusCreated, createResp.Code)

        var webhook map[string]interface{}
        json.Unmarshal(createResp.Body.Bytes(), &webhook)
        webhookID := webhook["id"].(string)

        // Update webhook
        updateResp := makeRequest(t, server, "PUT", "/api/v1/webhooks/"+webhookID,
            map[string]interface{}{
                "name": "Updated Webhook",
            }, token)
        require.Equal(t, http.StatusOK, updateResp.Code)

        // Verify update
        getResp := makeRequest(t, server, "GET", "/api/v1/webhooks/"+webhookID, nil, token)
        require.Equal(t, http.StatusOK, getResp.Code)

        var updated map[string]interface{}
        json.Unmarshal(getResp.Body.Bytes(), &updated)
        require.Equal(t, "Updated Webhook", updated["name"])

        // Delete webhook
        deleteResp := makeRequest(t, server, "DELETE", "/api/v1/webhooks/"+webhookID, nil, token)
        require.Equal(t, http.StatusOK, deleteResp.Code)

        // Verify deletion
        getAfterDelete := makeRequest(t, server, "GET", "/api/v1/webhooks/"+webhookID, nil, token)
        require.Equal(t, http.StatusNotFound, getAfterDelete.Code)
    })
}
```

---

## Implementation Timeline

### Week 1: Infrastructure & Critical Tests
- [ ] Set up Vitest for frontend
- [ ] Set up test database with Docker
- [ ] Create repository test utilities
- [ ] Write `useAuth` hook tests
- [ ] Write `api.ts` service tests

### Week 2: Repository Tests
- [ ] `flags_test.go` (all methods)
- [ ] `webhooks_test.go`
- [ ] `scheduled_changes_test.go`
- [ ] `environments_test.go`
- [ ] `users_test.go`

### Week 3: Handler & Component Tests
- [ ] `webhook_test.go` handler
- [ ] `schedule_test.go` handler
- [ ] `ConditionBuilder.test.tsx`
- [ ] Other UI component tests

### Week 4: Integration & E2E
- [ ] Fix failing E2E tests
- [ ] Add webhook E2E tests
- [ ] Add scheduling E2E tests
- [ ] API integration tests

### Week 5: Polish & CI/CD
- [ ] Set up coverage reporting
- [ ] Add tests to CI pipeline
- [ ] Coverage gates (e.g., >80%)
- [ ] Documentation

---

## CI/CD Integration

### GitHub Actions Workflow

```yaml
# .github/workflows/test.yml
name: Tests

on: [push, pull_request]

jobs:
  backend-unit:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.21'
      - run: go test ./... -v -race -coverprofile=coverage.out
      - uses: codecov/codecov-action@v3

  backend-integration:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_USER: litegate_test
          POSTGRES_PASSWORD: litegate_test
          POSTGRES_DB: litegate_test
        ports:
          - 5432:5432
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
      - run: go test ./... -tags=integration -v

  frontend-unit:
    runs-on: ubuntu-latest
    defaults:
      run:
        working-directory: ui
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: '20'
      - run: npm ci
      - run: npm run test:unit:coverage

  frontend-e2e:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
      - run: npm ci
        working-directory: ui
      - run: npx playwright install --with-deps
        working-directory: ui
      - run: npm run test
        working-directory: ui
```

---

## Coverage Goals

| Layer | Current | Target |
|-------|---------|--------|
| Backend Services | 100% | 100% |
| Backend Handlers | 46% | 90% |
| Backend Repositories | 0% | 80% |
| Backend Domain | 6% | 90% |
| Frontend Hooks | 0% | 90% |
| Frontend Services | 0% | 85% |
| Frontend Components | 0% | 75% |
| E2E Critical Paths | ~70% | 95% |

---

## Success Criteria

The application will be considered "enterprise-ready" when:

1. **All critical paths have tests** - Auth, flags, rules, webhooks, scheduling
2. **Repository layer tested** - CRUD operations verified with real database
3. **Frontend unit tests exist** - Hooks and API layer covered
4. **E2E tests pass reliably** - No flaky tests
5. **Coverage > 80%** - Measured and enforced in CI
6. **No known bugs** - All GitHub issues addressed
7. **Tests run in CI** - Every PR must pass tests
