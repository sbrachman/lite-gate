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
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/service"
	"github.com/litegate/lite-gate/testutil/mocks"
	"github.com/stretchr/testify/assert"
)

func TestScheduleHandler_ListScheduledChanges(t *testing.T) {
	flagID := uuid.New()
	envID := uuid.New()
	changes := []domain.ScheduledChange{
		{
			ID:            uuid.New(),
			FlagID:        flagID,
			EnvironmentID: envID,
			ChangeType:    domain.ScheduledChangeEnable,
			ScheduledAt:   time.Now().Add(time.Hour),
			Status:        domain.ScheduledStatusPending,
			CreatedAt:     time.Now(),
		},
		{
			ID:            uuid.New(),
			FlagID:        flagID,
			EnvironmentID: envID,
			ChangeType:    domain.ScheduledChangeDisable,
			ScheduledAt:   time.Now().Add(2 * time.Hour),
			Status:        domain.ScheduledStatusPending,
			CreatedAt:     time.Now(),
		},
	}

	scheduleRepo := &mocks.MockScheduledChangeRepository{
		ListByFlagFunc: func(ctx context.Context, fID uuid.UUID, limit int) ([]domain.ScheduledChange, error) {
			assert.Equal(t, flagID, fID)
			assert.Equal(t, 20, limit) // Default limit
			return changes, nil
		},
	}
	flagRepo := &mocks.MockFlagRepository{}
	svc := service.NewSchedulerService(scheduleRepo, flagRepo, nil)
	handler := NewScheduleHandler(svc)

	req := httptest.NewRequest("GET", "/flags/"+flagID.String()+"/schedules", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", flagID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListScheduledChanges(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.ScheduledChange
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestScheduleHandler_ListScheduledChanges_InvalidFlagID(t *testing.T) {
	scheduleRepo := &mocks.MockScheduledChangeRepository{}
	flagRepo := &mocks.MockFlagRepository{}
	svc := service.NewSchedulerService(scheduleRepo, flagRepo, nil)
	handler := NewScheduleHandler(svc)

	req := httptest.NewRequest("GET", "/flags/invalid-uuid/schedules", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "invalid-uuid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.ListScheduledChanges(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestScheduleHandler_CreateScheduledChange(t *testing.T) {
	flagID := uuid.New()
	envID := uuid.New()
	changeID := uuid.New()
	scheduledAt := time.Now().Add(time.Hour)

	scheduleRepo := &mocks.MockScheduledChangeRepository{
		CreateFunc: func(ctx context.Context, input domain.CreateScheduledChangeInput) (*domain.ScheduledChange, error) {
			return &domain.ScheduledChange{
				ID:            changeID,
				FlagID:        input.FlagID,
				EnvironmentID: input.EnvironmentID,
				ChangeType:    input.ChangeType,
				ScheduledAt:   input.ScheduledAt,
				Status:        domain.ScheduledStatusPending,
				CreatedAt:     time.Now(),
			}, nil
		},
	}
	flagRepo := &mocks.MockFlagRepository{}
	svc := service.NewSchedulerService(scheduleRepo, flagRepo, nil)
	handler := NewScheduleHandler(svc)

	body := CreateScheduledChangeRequest{
		EnvironmentID: envID.String(),
		ChangeType:    domain.ScheduledChangeEnable,
		ScheduledAt:   scheduledAt,
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/flags/"+flagID.String()+"/schedules", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", flagID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.CreateScheduledChange(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var result domain.ScheduledChange
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, changeID, result.ID)
	assert.Equal(t, domain.ScheduledChangeEnable, result.ChangeType)
	assert.Equal(t, domain.ScheduledStatusPending, result.Status)
}

func TestScheduleHandler_CreateScheduledChange_InvalidJSON(t *testing.T) {
	scheduleRepo := &mocks.MockScheduledChangeRepository{}
	flagRepo := &mocks.MockFlagRepository{}
	svc := service.NewSchedulerService(scheduleRepo, flagRepo, nil)
	handler := NewScheduleHandler(svc)

	req := httptest.NewRequest("POST", "/flags/"+uuid.New().String()+"/schedules", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", uuid.New().String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.CreateScheduledChange(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestScheduleHandler_CreateScheduledChange_InvalidEnvironmentID(t *testing.T) {
	flagID := uuid.New()

	scheduleRepo := &mocks.MockScheduledChangeRepository{}
	flagRepo := &mocks.MockFlagRepository{}
	svc := service.NewSchedulerService(scheduleRepo, flagRepo, nil)
	handler := NewScheduleHandler(svc)

	body := CreateScheduledChangeRequest{
		EnvironmentID: "invalid-uuid",
		ChangeType:    domain.ScheduledChangeEnable,
		ScheduledAt:   time.Now().Add(time.Hour),
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/flags/"+flagID.String()+"/schedules", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", flagID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.CreateScheduledChange(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestScheduleHandler_CreateScheduledChange_ValidationError(t *testing.T) {
	flagID := uuid.New()
	envID := uuid.New()

	scheduleRepo := &mocks.MockScheduledChangeRepository{
		CreateFunc: func(ctx context.Context, input domain.CreateScheduledChangeInput) (*domain.ScheduledChange, error) {
			return nil, domain.ErrScheduledTimeInPast
		},
	}
	flagRepo := &mocks.MockFlagRepository{}
	svc := service.NewSchedulerService(scheduleRepo, flagRepo, nil)
	handler := NewScheduleHandler(svc)

	// Schedule in the past
	body := CreateScheduledChangeRequest{
		EnvironmentID: envID.String(),
		ChangeType:    domain.ScheduledChangeEnable,
		ScheduledAt:   time.Now().Add(-time.Hour),
	}
	bodyJSON, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/flags/"+flagID.String()+"/schedules", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", flagID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.CreateScheduledChange(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestScheduleHandler_GetScheduledChange(t *testing.T) {
	changeID := uuid.New()
	flagID := uuid.New()
	envID := uuid.New()

	scheduleRepo := &mocks.MockScheduledChangeRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.ScheduledChange, error) {
			return &domain.ScheduledChange{
				ID:            changeID,
				FlagID:        flagID,
				EnvironmentID: envID,
				ChangeType:    domain.ScheduledChangeEnable,
				ScheduledAt:   time.Now().Add(time.Hour),
				Status:        domain.ScheduledStatusPending,
				CreatedAt:     time.Now(),
			}, nil
		},
	}
	flagRepo := &mocks.MockFlagRepository{}
	svc := service.NewSchedulerService(scheduleRepo, flagRepo, nil)
	handler := NewScheduleHandler(svc)

	req := httptest.NewRequest("GET", "/schedules/"+changeID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("changeId", changeID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.GetScheduledChange(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.ScheduledChange
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, changeID, result.ID)
}

func TestScheduleHandler_GetScheduledChange_NotFound(t *testing.T) {
	changeID := uuid.New()

	scheduleRepo := &mocks.MockScheduledChangeRepository{
		GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*domain.ScheduledChange, error) {
			return nil, domain.ErrNotFound
		},
	}
	flagRepo := &mocks.MockFlagRepository{}
	svc := service.NewSchedulerService(scheduleRepo, flagRepo, nil)
	handler := NewScheduleHandler(svc)

	req := httptest.NewRequest("GET", "/schedules/"+changeID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("changeId", changeID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.GetScheduledChange(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestScheduleHandler_GetScheduledChange_InvalidID(t *testing.T) {
	scheduleRepo := &mocks.MockScheduledChangeRepository{}
	flagRepo := &mocks.MockFlagRepository{}
	svc := service.NewSchedulerService(scheduleRepo, flagRepo, nil)
	handler := NewScheduleHandler(svc)

	req := httptest.NewRequest("GET", "/schedules/invalid-uuid", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("changeId", "invalid-uuid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.GetScheduledChange(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestScheduleHandler_CancelScheduledChange(t *testing.T) {
	changeID := uuid.New()
	cancelCalled := false

	scheduleRepo := &mocks.MockScheduledChangeRepository{
		CancelFunc: func(ctx context.Context, id uuid.UUID) error {
			assert.Equal(t, changeID, id)
			cancelCalled = true
			return nil
		},
	}
	flagRepo := &mocks.MockFlagRepository{}
	svc := service.NewSchedulerService(scheduleRepo, flagRepo, nil)
	handler := NewScheduleHandler(svc)

	req := httptest.NewRequest("DELETE", "/schedules/"+changeID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("changeId", changeID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.CancelScheduledChange(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, cancelCalled)

	var result map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, "cancelled", result["status"])
}

func TestScheduleHandler_CancelScheduledChange_NotFound(t *testing.T) {
	changeID := uuid.New()

	scheduleRepo := &mocks.MockScheduledChangeRepository{
		CancelFunc: func(ctx context.Context, id uuid.UUID) error {
			return domain.ErrNotFound
		},
	}
	flagRepo := &mocks.MockFlagRepository{}
	svc := service.NewSchedulerService(scheduleRepo, flagRepo, nil)
	handler := NewScheduleHandler(svc)

	req := httptest.NewRequest("DELETE", "/schedules/"+changeID.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("changeId", changeID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.CancelScheduledChange(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestScheduleHandler_CancelScheduledChange_InvalidID(t *testing.T) {
	scheduleRepo := &mocks.MockScheduledChangeRepository{}
	flagRepo := &mocks.MockFlagRepository{}
	svc := service.NewSchedulerService(scheduleRepo, flagRepo, nil)
	handler := NewScheduleHandler(svc)

	req := httptest.NewRequest("DELETE", "/schedules/invalid-uuid", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("changeId", "invalid-uuid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	handler.CancelScheduledChange(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
