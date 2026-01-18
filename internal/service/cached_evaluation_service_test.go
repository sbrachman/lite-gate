package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/cache"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/evaluation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// mockEvaluationService mocks the IEvaluationService interface
type mockEvaluationService struct {
	mock.Mock
}

func (m *mockEvaluationService) EvaluateFlag(ctx context.Context, envID uuid.UUID, flagKey string, evalCtx *evaluation.EvaluationContext) (*domain.FlagEvaluation, error) {
	args := m.Called(ctx, envID, flagKey, evalCtx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.FlagEvaluation), args.Error(1)
}

func (m *mockEvaluationService) EvaluateAllFlags(ctx context.Context, envID uuid.UUID, evalCtx *evaluation.EvaluationContext) (map[string]*domain.FlagEvaluation, error) {
	args := m.Called(ctx, envID, evalCtx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]*domain.FlagEvaluation), args.Error(1)
}

func (m *mockEvaluationService) EvaluateSegmentByID(ctx context.Context, segmentID uuid.UUID, evalCtx *evaluation.EvaluationContext) (bool, error) {
	args := m.Called(ctx, segmentID, evalCtx)
	return args.Bool(0), args.Error(1)
}

func (m *mockEvaluationService) GetDefinitions(ctx context.Context, envID uuid.UUID) (interface{}, error) {
	args := m.Called(ctx, envID)
	return args.Get(0), args.Error(1)
}

func TestCachedEvaluationService_GetDefinitions_CacheHit(t *testing.T) {
	ctx := context.Background()
	mockDelegate := new(mockEvaluationService)
	memCache := cache.NewMemoryCache()
	defer memCache.Close()

	service := NewCachedEvaluationService(mockDelegate, memCache, WithCacheTTL(5*time.Minute))

	envID := uuid.New()
	expectedDefs := []map[string]interface{}{
		{"key": "flag1", "value": true},
		{"key": "flag2", "value": "variant-a"},
	}

	// First call - cache miss, should call delegate
	mockDelegate.On("GetDefinitions", ctx, envID).Return(expectedDefs, nil).Once()

	result1, err := service.GetDefinitions(ctx, envID)
	assert.NoError(t, err)
	assert.Equal(t, expectedDefs, result1)
	mockDelegate.AssertExpectations(t)

	// Second call - cache hit, should NOT call delegate
	result2, err := service.GetDefinitions(ctx, envID)
	assert.NoError(t, err)
	assert.Equal(t, expectedDefs, result2)

	// Verify delegate was only called once
	mockDelegate.AssertNumberOfCalls(t, "GetDefinitions", 1)
}

func TestCachedEvaluationService_GetDefinitions_CacheMiss(t *testing.T) {
	ctx := context.Background()
	mockDelegate := new(mockEvaluationService)
	memCache := cache.NewMemoryCache()
	defer memCache.Close()

	service := NewCachedEvaluationService(mockDelegate, memCache, WithCacheTTL(50*time.Millisecond))

	envID := uuid.New()
	expectedDefs := []map[string]interface{}{
		{"key": "flag1", "value": true},
	}

	// First call
	mockDelegate.On("GetDefinitions", ctx, envID).Return(expectedDefs, nil).Once()
	result1, err := service.GetDefinitions(ctx, envID)
	assert.NoError(t, err)
	assert.Equal(t, expectedDefs, result1)

	// Wait for cache expiration
	time.Sleep(60 * time.Millisecond)

	// Second call - cache expired, should call delegate again
	mockDelegate.On("GetDefinitions", ctx, envID).Return(expectedDefs, nil).Once()
	result2, err := service.GetDefinitions(ctx, envID)
	assert.NoError(t, err)
	assert.Equal(t, expectedDefs, result2)

	mockDelegate.AssertNumberOfCalls(t, "GetDefinitions", 2)
}

func TestCachedEvaluationService_EvaluateFlag_DelegatesToUnderlying(t *testing.T) {
	ctx := context.Background()
	mockDelegate := new(mockEvaluationService)
	memCache := cache.NewMemoryCache()
	defer memCache.Close()

	service := NewCachedEvaluationService(mockDelegate, memCache)

	envID := uuid.New()
	evalCtx := &evaluation.EvaluationContext{}
	expectedResult := &domain.FlagEvaluation{
		FlagKey: "test-flag",
		Value:   true,
		Reason:  "rule_match",
	}

	mockDelegate.On("EvaluateFlag", ctx, envID, "test-flag", evalCtx).Return(expectedResult, nil)

	result, err := service.EvaluateFlag(ctx, envID, "test-flag", evalCtx)
	assert.NoError(t, err)
	assert.Equal(t, expectedResult, result)
	mockDelegate.AssertExpectations(t)
}

func TestCachedEvaluationService_EvaluateAllFlags_DelegatesToUnderlying(t *testing.T) {
	ctx := context.Background()
	mockDelegate := new(mockEvaluationService)
	memCache := cache.NewMemoryCache()
	defer memCache.Close()

	service := NewCachedEvaluationService(mockDelegate, memCache)

	envID := uuid.New()
	evalCtx := &evaluation.EvaluationContext{}
	expectedResults := map[string]*domain.FlagEvaluation{
		"flag1": {FlagKey: "flag1", Value: true, Reason: "rule_match"},
		"flag2": {FlagKey: "flag2", Value: "A", Reason: "default"},
	}

	mockDelegate.On("EvaluateAllFlags", ctx, envID, evalCtx).Return(expectedResults, nil)

	results, err := service.EvaluateAllFlags(ctx, envID, evalCtx)
	assert.NoError(t, err)
	assert.Equal(t, expectedResults, results)
	mockDelegate.AssertExpectations(t)
}

func TestCachedEvaluationService_InvalidateEnvironment(t *testing.T) {
	ctx := context.Background()
	mockDelegate := new(mockEvaluationService)
	memCache := cache.NewMemoryCache()
	defer memCache.Close()

	service := NewCachedEvaluationService(mockDelegate, memCache, WithCacheTTL(5*time.Minute))

	envID := uuid.New()
	expectedDefs := []map[string]interface{}{
		{"key": "flag1", "value": true},
	}

	// First call - populate cache
	mockDelegate.On("GetDefinitions", ctx, envID).Return(expectedDefs, nil).Once()
	_, err := service.GetDefinitions(ctx, envID)
	assert.NoError(t, err)

	// Invalidate cache
	err = service.InvalidateEnvironment(ctx, envID)
	assert.NoError(t, err)

	// Next call should hit delegate again
	mockDelegate.On("GetDefinitions", ctx, envID).Return(expectedDefs, nil).Once()
	_, err = service.GetDefinitions(ctx, envID)
	assert.NoError(t, err)

	mockDelegate.AssertNumberOfCalls(t, "GetDefinitions", 2)
}

func TestCachedEvaluationService_InvalidateAll(t *testing.T) {
	ctx := context.Background()
	mockDelegate := new(mockEvaluationService)
	memCache := cache.NewMemoryCache()
	defer memCache.Close()

	service := NewCachedEvaluationService(mockDelegate, memCache, WithCacheTTL(5*time.Minute))

	envID1 := uuid.New()
	envID2 := uuid.New()
	expectedDefs := []map[string]interface{}{{"key": "flag1"}}

	// Populate cache for two environments
	mockDelegate.On("GetDefinitions", ctx, envID1).Return(expectedDefs, nil).Once()
	mockDelegate.On("GetDefinitions", ctx, envID2).Return(expectedDefs, nil).Once()
	_, _ = service.GetDefinitions(ctx, envID1)
	_, _ = service.GetDefinitions(ctx, envID2)

	// Invalidate all
	err := service.InvalidateAll(ctx)
	assert.NoError(t, err)

	// Both should hit delegate again
	mockDelegate.On("GetDefinitions", ctx, envID1).Return(expectedDefs, nil).Once()
	mockDelegate.On("GetDefinitions", ctx, envID2).Return(expectedDefs, nil).Once()
	_, _ = service.GetDefinitions(ctx, envID1)
	_, _ = service.GetDefinitions(ctx, envID2)

	mockDelegate.AssertNumberOfCalls(t, "GetDefinitions", 4)
}
