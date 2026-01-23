package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/testutil/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestSDKHandler_GetAllFlags(t *testing.T) {
	envID := uuid.New()

	t.Run("Success with Client Key", func(t *testing.T) {
		mockService := new(mocks.MockEvaluationService)
		handler := NewSDKHandler(mockService, nil)

		results := map[string]*domain.FlagEvaluation{
			"test-flag": {
				FlagKey: "test-flag",
				Value:   true,
				Reason:  "rule_match",
			},
		}

		mockService.On("EvaluateAllFlags", mock.Anything, envID, mock.Anything).Return(results, nil)

		req, _ := http.NewRequest("POST", "/sdk/v1/flags", bytes.NewBufferString(`{"key": "user-1"}`))

		// Set context values as middleware would
		ctx := req.Context()
		ctx = context.WithValue(ctx, middleware.KeyTypeKey, middleware.KeyTypeClient)
		ctx = context.WithValue(ctx, middleware.EnvIDKey, envID)
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		handler.GetAllFlags(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)

		var resp map[string]*domain.FlagEvaluation
		err := json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Equal(t, results["test-flag"].Value, resp["test-flag"].Value)
		mockService.AssertExpectations(t)
	})

	t.Run("Failure with Server Key", func(t *testing.T) {
		mockService := new(mocks.MockEvaluationService)
		handler := NewSDKHandler(mockService, nil)

		req, _ := http.NewRequest("POST", "/sdk/v1/flags", bytes.NewBufferString(`{"key": "user-1"}`))

		ctx := req.Context()
		ctx = context.WithValue(ctx, middleware.KeyTypeKey, middleware.KeyTypeServer)
		ctx = context.WithValue(ctx, middleware.EnvIDKey, envID)
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		handler.GetAllFlags(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assert.Contains(t, rr.Body.String(), "This endpoint requires a Client Publishable Key")
	})
}

func TestSDKHandler_GetDefinitions(t *testing.T) {
	envID := uuid.New()

	t.Run("Success with Server Key", func(t *testing.T) {
		mockService := new(mocks.MockEvaluationService)
		handler := NewSDKHandler(mockService, nil)

		definitions := []interface{}{
			map[string]interface{}{"key": "flag-1"},
		}

		mockService.On("GetDefinitions", mock.Anything, envID).Return(definitions, nil)

		req, _ := http.NewRequest("GET", "/sdk/v1/definitions", nil)

		ctx := req.Context()
		ctx = context.WithValue(ctx, middleware.KeyTypeKey, middleware.KeyTypeServer)
		ctx = context.WithValue(ctx, middleware.EnvIDKey, envID)
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		handler.GetDefinitions(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("Failure with Client Key", func(t *testing.T) {
		mockService := new(mocks.MockEvaluationService)
		handler := NewSDKHandler(mockService, nil)

		req, _ := http.NewRequest("GET", "/sdk/v1/definitions", nil)

		ctx := req.Context()
		ctx = context.WithValue(ctx, middleware.KeyTypeKey, middleware.KeyTypeClient)
		ctx = context.WithValue(ctx, middleware.EnvIDKey, envID)
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		handler.GetDefinitions(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assert.Contains(t, rr.Body.String(), "This endpoint requires a Server Secret Key")
	})
}
