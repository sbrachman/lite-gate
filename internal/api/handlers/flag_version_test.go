package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/service"
	"github.com/stretchr/testify/assert"
)

type mockFlagVersionRepoForHandler struct {
	versions      []domain.FlagVersion
	latestVersion int
}

func (m *mockFlagVersionRepoForHandler) Create(ctx context.Context, input domain.CreateFlagVersionInput) (*domain.FlagVersion, error) {
	version := domain.FlagVersion{
		ID:        uuid.New(),
		FlagID:    input.FlagID,
		Version:   m.latestVersion + 1,
		CreatedBy: input.CreatedBy,
		Comment:   input.Comment,
		CreatedAt: time.Now(),
	}
	snapshotJSON, _ := json.Marshal(input.Snapshot)
	version.Snapshot = snapshotJSON
	m.latestVersion++
	m.versions = append(m.versions, version)
	return &version, nil
}

func (m *mockFlagVersionRepoForHandler) GetByID(ctx context.Context, id uuid.UUID) (*domain.FlagVersion, error) {
	for _, v := range m.versions {
		if v.ID == id {
			return &v, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockFlagVersionRepoForHandler) GetByVersion(ctx context.Context, flagID uuid.UUID, version int) (*domain.FlagVersion, error) {
	for _, v := range m.versions {
		if v.FlagID == flagID && v.Version == version {
			return &v, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockFlagVersionRepoForHandler) GetLatestVersion(ctx context.Context, flagID uuid.UUID) (int, error) {
	return m.latestVersion, nil
}

func (m *mockFlagVersionRepoForHandler) ListByFlag(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.FlagVersion, error) {
	var result []domain.FlagVersion
	for _, v := range m.versions {
		if v.FlagID == flagID {
			result = append(result, v)
			if len(result) >= limit {
				break
			}
		}
	}
	return result, nil
}

type mockFlagRepoForHandler struct {
	flag *domain.Flag
}

func (m *mockFlagRepoForHandler) Create(ctx context.Context, input domain.CreateFlagInput) (*domain.Flag, error) {
	return nil, nil
}

func (m *mockFlagRepoForHandler) GetByID(ctx context.Context, id uuid.UUID) (*domain.Flag, error) {
	if m.flag != nil && m.flag.ID == id {
		return m.flag, nil
	}
	return nil, domain.ErrNotFound
}

func (m *mockFlagRepoForHandler) GetByKey(ctx context.Context, projectID uuid.UUID, key string) (*domain.Flag, error) {
	return nil, nil
}

func (m *mockFlagRepoForHandler) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Flag, error) {
	return nil, nil
}

func (m *mockFlagRepoForHandler) ListByProjectPaginated(ctx context.Context, projectID uuid.UUID, pagination domain.PaginationInput, includeDeleted bool) (domain.PaginatedResult[domain.Flag], error) {
	return domain.PaginatedResult[domain.Flag]{}, nil
}

func (m *mockFlagRepoForHandler) ListByProjectWithFilter(ctx context.Context, projectID uuid.UUID, includeDeleted bool) ([]domain.Flag, error) {
	return nil, nil
}

func (m *mockFlagRepoForHandler) Restore(ctx context.Context, id uuid.UUID) error { return nil }

func (m *mockFlagRepoForHandler) Update(ctx context.Context, id uuid.UUID, input domain.UpdateFlagInput) (*domain.Flag, error) {
	if m.flag != nil && m.flag.ID == id {
		if input.Name != nil {
			m.flag.Name = *input.Name
		}
		if input.Description != nil {
			m.flag.Description = *input.Description
		}
		return m.flag, nil
	}
	return nil, domain.ErrNotFound
}

func (m *mockFlagRepoForHandler) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *mockFlagRepoForHandler) GetFlagEnvironment(ctx context.Context, flagID, envID uuid.UUID) (*domain.FlagEnvironment, error) {
	return nil, nil
}

func (m *mockFlagRepoForHandler) SetFlagEnabled(ctx context.Context, flagID, envID uuid.UUID, enabled bool) error {
	return nil
}

func (m *mockFlagRepoForHandler) SetRolloutPercentage(ctx context.Context, flagID, envID uuid.UUID, percentage *int) error {
	return nil
}

func (m *mockFlagRepoForHandler) ListByEnvironment(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithEnvironment, error) {
	return nil, nil
}

func (m *mockFlagRepoForHandler) GetFlagsWithRules(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithRules, error) {
	return nil, nil
}

func TestFlagVersionHandler_ListVersions(t *testing.T) {
	flagID := uuid.New()
	versions := []domain.FlagVersion{
		{ID: uuid.New(), FlagID: flagID, Version: 1, CreatedAt: time.Now()},
		{ID: uuid.New(), FlagID: flagID, Version: 2, CreatedAt: time.Now()},
	}

	versionRepo := &mockFlagVersionRepoForHandler{versions: versions, latestVersion: 2}
	flagRepo := &mockFlagRepoForHandler{}
	svc := service.NewFlagVersionService(versionRepo, flagRepo, nil)
	handler := NewFlagVersionHandler(svc)

	req := httptest.NewRequest("GET", "/flags/"+flagID.String()+"/versions", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", flagID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListVersions(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.FlagVersion
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestFlagVersionHandler_GetVersion(t *testing.T) {
	flagID := uuid.New()
	snapshot := domain.FlagSnapshot{
		Key:  "test-flag",
		Name: "Test Flag",
	}
	snapshotJSON, _ := json.Marshal(snapshot)

	versions := []domain.FlagVersion{
		{ID: uuid.New(), FlagID: flagID, Version: 1, Snapshot: snapshotJSON, CreatedAt: time.Now()},
	}

	versionRepo := &mockFlagVersionRepoForHandler{versions: versions, latestVersion: 1}
	flagRepo := &mockFlagRepoForHandler{}
	svc := service.NewFlagVersionService(versionRepo, flagRepo, nil)
	handler := NewFlagVersionHandler(svc)

	req := httptest.NewRequest("GET", "/flags/"+flagID.String()+"/versions/1", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", flagID.String())
	rctx.URLParams.Add("version", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.GetVersion(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.FlagVersion
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, 1, result.Version)
}

func TestFlagVersionHandler_GetVersion_InvalidVersion(t *testing.T) {
	handler := NewFlagVersionHandler(nil)

	req := httptest.NewRequest("GET", "/flags/"+uuid.New().String()+"/versions/abc", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", uuid.New().String())
	rctx.URLParams.Add("version", "abc")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.GetVersion(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestFlagVersionHandler_CreateVersion(t *testing.T) {
	flagID := uuid.New()
	userID := uuid.New()
	projectID := uuid.New()

	flag := &domain.Flag{
		ID:        flagID,
		ProjectID: projectID,
		Key:       "test-flag",
		Name:      "Test Flag",
		Type:      domain.FlagTypeBoolean,
	}

	versionRepo := &mockFlagVersionRepoForHandler{}
	flagRepo := &mockFlagRepoForHandler{flag: flag}
	svc := service.NewFlagVersionService(versionRepo, flagRepo, nil)
	handler := NewFlagVersionHandler(svc)

	body := CreateVersionRequest{Comment: "Test version"}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/flags/"+flagID.String()+"/versions", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", flagID.String())
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, rctx)
	ctx = context.WithValue(ctx, middleware.UserIDKey, userID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.CreateVersion(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var result domain.FlagVersion
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, flagID, result.FlagID)
	assert.Equal(t, 1, result.Version)
	assert.Equal(t, "Test version", result.Comment)
}

func TestFlagVersionHandler_RestoreVersion_InvalidVersion(t *testing.T) {
	handler := NewFlagVersionHandler(nil)

	body := RestoreVersionRequest{Version: 0}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/flags/"+uuid.New().String()+"/versions/restore", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", uuid.New().String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.RestoreVersion(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
