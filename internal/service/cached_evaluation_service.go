package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/cache"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/evaluation"
)

// CachedEvaluationService wraps EvaluationService with caching support.
type CachedEvaluationService struct {
	delegate  IEvaluationService
	cache     cache.Cache
	ttl       time.Duration
	enableTTL time.Duration // Shorter TTL for flag enabled state
}

// CachedEvaluationOption configures the cached evaluation service.
type CachedEvaluationOption func(*CachedEvaluationService)

// WithCacheTTL sets the TTL for cached flag definitions.
func WithCacheTTL(ttl time.Duration) CachedEvaluationOption {
	return func(s *CachedEvaluationService) {
		s.ttl = ttl
	}
}

// WithEnableTTL sets the TTL for cached flag enabled state.
func WithEnableTTL(ttl time.Duration) CachedEvaluationOption {
	return func(s *CachedEvaluationService) {
		s.enableTTL = ttl
	}
}

// NewCachedEvaluationService creates a new cached evaluation service.
func NewCachedEvaluationService(
	delegate IEvaluationService,
	c cache.Cache,
	opts ...CachedEvaluationOption,
) *CachedEvaluationService {
	s := &CachedEvaluationService{
		delegate:  delegate,
		cache:     c,
		ttl:       5 * time.Minute,  // Default: 5 minute cache
		enableTTL: 30 * time.Second, // Default: 30 second cache for enable state
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

// EvaluateFlag evaluates a single flag (delegates to wrapped service).
// Individual flag evaluation doesn't benefit much from caching since
// the rules need to be evaluated dynamically based on context.
func (s *CachedEvaluationService) EvaluateFlag(
	ctx context.Context,
	envID uuid.UUID,
	flagKey string,
	evalCtx *evaluation.EvaluationContext,
) (*domain.FlagEvaluation, error) {
	// Evaluation results are context-dependent, so we don't cache them.
	// However, the underlying GetDefinitions (flag data) will be cached.
	return s.delegate.EvaluateFlag(ctx, envID, flagKey, evalCtx)
}

// EvaluateAllFlags evaluates all flags for an environment.
func (s *CachedEvaluationService) EvaluateAllFlags(
	ctx context.Context,
	envID uuid.UUID,
	evalCtx *evaluation.EvaluationContext,
) (map[string]*domain.FlagEvaluation, error) {
	// Same as EvaluateFlag - evaluation is context-dependent
	return s.delegate.EvaluateAllFlags(ctx, envID, evalCtx)
}

// EvaluateSegmentByID evaluates a context against a single segment.
func (s *CachedEvaluationService) EvaluateSegmentByID(
	ctx context.Context,
	segmentID uuid.UUID,
	evalCtx *evaluation.EvaluationContext,
) (bool, error) {
	return s.delegate.EvaluateSegmentByID(ctx, segmentID, evalCtx)
}

// GetDefinitions returns all flag and rule definitions for an environment.
// This is the main method that benefits from caching since SDK clients
// poll this endpoint for local evaluation.
func (s *CachedEvaluationService) GetDefinitions(ctx context.Context, envID uuid.UUID) (interface{}, error) {
	cacheKey := cache.FlagDefinitionsKey(envID.String())

	// Try cache first
	if cached, ok := s.cache.Get(ctx, cacheKey); ok {
		return cached, nil
	}

	// Cache miss - fetch from delegate
	definitions, err := s.delegate.GetDefinitions(ctx, envID)
	if err != nil {
		return nil, err
	}

	// Store in cache
	_ = s.cache.Set(ctx, cacheKey, definitions, s.ttl)

	return definitions, nil
}

// InvalidateEnvironment invalidates all cached data for an environment.
func (s *CachedEvaluationService) InvalidateEnvironment(ctx context.Context, envID uuid.UUID) error {
	cacheKey := cache.FlagDefinitionsKey(envID.String())
	return s.cache.Delete(ctx, cacheKey)
}

// InvalidateAll invalidates all cached data.
func (s *CachedEvaluationService) InvalidateAll(ctx context.Context) error {
	return s.cache.DeletePrefix(ctx, cache.PrefixFlagDefinitions)
}

// Cache returns the underlying cache for direct access if needed.
func (s *CachedEvaluationService) Cache() cache.Cache {
	return s.cache
}

// Delegate returns the underlying evaluation service.
func (s *CachedEvaluationService) Delegate() IEvaluationService {
	return s.delegate
}
