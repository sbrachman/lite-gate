package mocks

import (
	"context"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/evaluation"
	"github.com/stretchr/testify/mock"
)

type MockEvaluationService struct {
	mock.Mock
}

func (m *MockEvaluationService) EvaluateFlag(ctx context.Context, envID uuid.UUID, flagKey string, evalCtx *evaluation.EvaluationContext) (*domain.FlagEvaluation, error) {
	args := m.Called(ctx, envID, flagKey, evalCtx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.FlagEvaluation), args.Error(1)
}

func (m *MockEvaluationService) EvaluateAllFlags(ctx context.Context, envID uuid.UUID, evalCtx *evaluation.EvaluationContext) (map[string]*domain.FlagEvaluation, error) {
	args := m.Called(ctx, envID, evalCtx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]*domain.FlagEvaluation), args.Error(1)
}

func (m *MockEvaluationService) GetDefinitions(ctx context.Context, envID uuid.UUID) (interface{}, error) {
	args := m.Called(ctx, envID)
	return args.Get(0), args.Error(1)
}

func (m *MockEvaluationService) EvaluateSegmentByID(ctx context.Context, segmentID uuid.UUID, evalCtx *evaluation.EvaluationContext) (bool, error) {
	args := m.Called(ctx, segmentID, evalCtx)
	return args.Bool(0), args.Error(1)
}
