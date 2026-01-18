package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/stretchr/testify/assert"
)

type mockAuditRepository struct {
	logs []domain.AuditLog
	err  error
}

func (m *mockAuditRepository) Create(ctx context.Context, input domain.CreateAuditLogInput) (*domain.AuditLog, error) {
	return nil, nil
}

func (m *mockAuditRepository) ListByEntity(ctx context.Context, entityType domain.AuditEntityType, entityID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	if m.err != nil {
		return nil, m.err
	}
	if limit > len(m.logs) {
		return m.logs, nil
	}
	return m.logs[:limit], nil
}

func (m *mockAuditRepository) ListByFlag(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	if m.err != nil {
		return nil, m.err
	}
	// Filter by flag ID (simplified for mock, just returning logs as setup in test)
	// In real tests we construct logs specifically for the test case
	if limit > 0 && limit < len(m.logs) {
		return m.logs[:limit], nil
	}
	return m.logs, nil
}

func (m *mockAuditRepository) ListByProject(ctx context.Context, projectID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	if m.err != nil {
		return nil, m.err
	}
	if limit > len(m.logs) {
		return m.logs, nil
	}
	return m.logs[:limit], nil
}

func (m *mockAuditRepository) ListRecent(ctx context.Context, limit int) ([]domain.AuditLog, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.logs, nil
}

func TestAuditHandler_ListByProject(t *testing.T) {
	projectID := uuid.New()
	userID := uuid.New()

	logs := []domain.AuditLog{
		{
			ID:         uuid.New(),
			ProjectID:  &projectID,
			UserID:     &userID,
			Action:     domain.AuditActionCreate,
			EntityType: domain.AuditEntityFlag,
			EntityID:   uuid.New(),
			EntityName: "Test Flag",
			CreatedAt:  time.Now(),
		},
		{
			ID:         uuid.New(),
			ProjectID:  &projectID,
			UserID:     &userID,
			Action:     domain.AuditActionUpdate,
			EntityType: domain.AuditEntityFlag,
			EntityID:   uuid.New(),
			EntityName: "Another Flag",
			CreatedAt:  time.Now().Add(-time.Hour),
		},
	}

	repo := &mockAuditRepository{logs: logs}
	handler := NewAuditHandler(repo)

	req := httptest.NewRequest("GET", "/projects/"+projectID.String()+"/audit", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListByProject(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.AuditLog
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestAuditHandler_ListByProject_WithLimit(t *testing.T) {
	projectID := uuid.New()

	logs := make([]domain.AuditLog, 10)
	for i := range logs {
		logs[i] = domain.AuditLog{
			ID:         uuid.New(),
			ProjectID:  &projectID,
			Action:     domain.AuditActionCreate,
			EntityType: domain.AuditEntityFlag,
			EntityID:   uuid.New(),
			EntityName: "Flag",
			CreatedAt:  time.Now(),
		}
	}

	repo := &mockAuditRepository{logs: logs}
	handler := NewAuditHandler(repo)

	req := httptest.NewRequest("GET", "/projects/"+projectID.String()+"/audit?limit=5", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", projectID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListByProject(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.AuditLog
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Len(t, result, 5)
}

func TestAuditHandler_ListByFlag(t *testing.T) {
	flagID := uuid.New()

	logs := []domain.AuditLog{
		{
			ID:         uuid.New(),
			Action:     domain.AuditActionCreate,
			EntityType: domain.AuditEntityFlag,
			EntityID:   flagID,
			EntityName: "Test Flag",
			CreatedAt:  time.Now(),
		},
	}

	repo := &mockAuditRepository{logs: logs}
	handler := NewAuditHandler(repo)

	req := httptest.NewRequest("GET", "/flags/"+flagID.String()+"/audit", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", flagID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListByFlag(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.AuditLog
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, flagID, result[0].EntityID)
}

func TestAuditHandler_ListByFlag_InvalidID(t *testing.T) {
	repo := &mockAuditRepository{}
	handler := NewAuditHandler(repo)

	req := httptest.NewRequest("GET", "/flags/invalid-uuid/audit", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "invalid-uuid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListByFlag(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuditHandler_ListByRule(t *testing.T) {
	ruleID := uuid.New()

	logs := []domain.AuditLog{
		{
			ID:         uuid.New(),
			Action:     domain.AuditActionCreate,
			EntityType: domain.AuditEntityRule,
			EntityID:   ruleID,
			EntityName: "Test Rule",
			CreatedAt:  time.Now(),
		},
	}

	repo := &mockAuditRepository{logs: logs}
	handler := NewAuditHandler(repo)

	req := httptest.NewRequest("GET", "/rules/"+ruleID.String()+"/audit", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", ruleID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListByRule(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuditHandler_ListBySegment(t *testing.T) {
	segmentID := uuid.New()

	logs := []domain.AuditLog{
		{
			ID:         uuid.New(),
			Action:     domain.AuditActionCreate,
			EntityType: domain.AuditEntitySegment,
			EntityID:   segmentID,
			EntityName: "Beta Users",
			CreatedAt:  time.Now(),
		},
	}

	repo := &mockAuditRepository{logs: logs}
	handler := NewAuditHandler(repo)

	req := httptest.NewRequest("GET", "/segments/"+segmentID.String()+"/audit", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", segmentID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListBySegment(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetLimit(t *testing.T) {
	tests := []struct {
		name         string
		queryParam   string
		defaultLimit int
		expected     int
	}{
		{"empty param uses default", "", 50, 50},
		{"valid limit", "25", 50, 25},
		{"exceeds max returns 100", "150", 50, 100},
		{"invalid returns default", "abc", 50, 50},
		{"zero returns default", "0", 50, 50},
		{"negative returns default", "-5", 50, 50},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/test"
			if tt.queryParam != "" {
				url += "?limit=" + tt.queryParam
			}
			req := httptest.NewRequest("GET", url, nil)
			result := getLimit(req, tt.defaultLimit)
			assert.Equal(t, tt.expected, result)
		})
	}
}
