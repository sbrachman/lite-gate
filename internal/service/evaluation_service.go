package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/engine"
	"github.com/litegate/lite-gate/internal/evaluation"
	"github.com/litegate/lite-gate/internal/logger"
	"github.com/litegate/lite-gate/internal/repository"
)

// IEvaluationService defines the interface for flag evaluation
type IEvaluationService interface {
	EvaluateFlag(ctx context.Context, envID uuid.UUID, flagKey string, evalCtx *evaluation.EvaluationContext) (*domain.FlagEvaluation, error)
	EvaluateAllFlags(ctx context.Context, envID uuid.UUID, evalCtx *evaluation.EvaluationContext) (map[string]*domain.FlagEvaluation, error)
	EvaluateSegmentByID(ctx context.Context, segmentID uuid.UUID, evalCtx *evaluation.EvaluationContext) (bool, error)
	GetDefinitions(ctx context.Context, envID uuid.UUID) (interface{}, error)
}

// EvaluationService handles flag evaluation logic
type EvaluationService struct {
	flagRepo    repository.FlagRepository
	ruleRepo    repository.RuleRepository
	segmentRepo repository.SegmentRepository
	evaluator   *evaluation.Evaluator
}

// NewEvaluationService creates a new evaluation service
func NewEvaluationService(
	flagRepo repository.FlagRepository,
	ruleRepo repository.RuleRepository,
	segmentRepo repository.SegmentRepository,
) *EvaluationService {
	return &EvaluationService{
		flagRepo:    flagRepo,
		ruleRepo:    ruleRepo,
		segmentRepo: segmentRepo,
		evaluator:   evaluation.NewEvaluator(engine.New()),
	}
}

// EvaluateFlag evaluates a single flag
func (s *EvaluationService) EvaluateFlag(
	ctx context.Context,
	envID uuid.UUID,
	flagKey string,
	evalCtx *evaluation.EvaluationContext,
) (*domain.FlagEvaluation, error) {
	// Get the environment to find the project
	flags, err := s.flagRepo.ListByEnvironment(ctx, envID)
	if err != nil {
		return nil, err
	}

	// Find the flag by key
	var flag *domain.FlagWithEnvironment
	for i := range flags {
		if flags[i].Key == flagKey {
			flag = &flags[i]
			break
		}
	}

	if flag == nil {
		return nil, domain.ErrNotFound
	}

	return s.evaluateFlagInternal(ctx, flag, envID, evalCtx)
}

// EvaluateAllFlags evaluates all flags for an environment
func (s *EvaluationService) EvaluateAllFlags(
	ctx context.Context,
	envID uuid.UUID,
	evalCtx *evaluation.EvaluationContext,
) (map[string]*domain.FlagEvaluation, error) {
	flags, err := s.flagRepo.ListByEnvironment(ctx, envID)
	if err != nil {
		return nil, err
	}

	results := make(map[string]*domain.FlagEvaluation)
	for i := range flags {
		eval, err := s.evaluateFlagInternal(ctx, &flags[i], envID, evalCtx)
		if err != nil {
			// Log error but continue evaluating other flags
			logger.ErrorContext(ctx, "Failed to evaluate flag",
				"flagKey", flags[i].Key,
				"flagID", flags[i].ID,
				"envID", envID,
				"error", err,
			)
			// Return default value for failed flag
			results[flags[i].Key] = &domain.FlagEvaluation{
				FlagID:  flags[i].ID,
				FlagKey: flags[i].Key,
				Value:   flags[i].DefaultValue,
				Reason:  "error",
			}
			continue
		}
		results[flags[i].Key] = eval
	}

	return results, nil
}

// GetDefinitions returns all flag and rule definitions for an environment
func (s *EvaluationService) GetDefinitions(ctx context.Context, envID uuid.UUID) (interface{}, error) {
	flagsRules, err := s.flagRepo.GetFlagsWithRules(ctx, envID)
	if err != nil {
		return nil, err
	}

	definitions := make([]evaluation.FlagDefinition, len(flagsRules))
	for i, fr := range flagsRules {
		definitions[i] = evaluation.FlagDefinition{
			FlagWithEnvironment: domain.FlagWithEnvironment{
				Flag: fr.Flag,
				Environments: map[string]domain.FlagEnvironment{
					fr.EnvironmentID.String(): {
						ID:                fr.FlagEnvironmentID,
						FlagID:            fr.Flag.ID,
						EnvironmentID:     fr.EnvironmentID,
						Enabled:           fr.Enabled,
						RolloutPercentage: fr.RolloutPercentage,
						Rules:             fr.Rules,
					},
				},
			},
			Rules: fr.Rules,
		}
	}

	return definitions, nil
}

func (s *EvaluationService) evaluateFlagInternal(
	ctx context.Context,
	flag *domain.FlagWithEnvironment,
	envID uuid.UUID,
	evalCtx *evaluation.EvaluationContext,
) (*domain.FlagEvaluation, error) {
	result := &domain.FlagEvaluation{
		FlagID:  flag.ID,
		FlagKey: flag.Key,
		Value:   flag.DefaultValue,
		Reason:  "default",
	}

	// Check if flag is enabled for this environment
	envSettings, ok := flag.Environments[envID.String()]
	if !ok || !envSettings.Enabled {
		result.Reason = "disabled"
		return result, nil
	}

	// Build attributes for hashing
	attributes := s.evaluator.BuildAttributes(evalCtx)

	// Check flag-level rollout percentage (before rule evaluation)
	if envSettings.RolloutPercentage != nil && *envSettings.RolloutPercentage < 100 {
		hashInput := s.evaluator.GetHashInput(flag.HashingAttribute, attributes)
		score := s.evaluator.DeterministicHashing(flag.Key, hashInput)
		if score > float64(*envSettings.RolloutPercentage) {
			result.Reason = "rollout_excluded"
			return result, nil
		}
	}

	// Get rules for this flag and environment
	rules, err := s.ruleRepo.ListByFlagAndEnv(ctx, flag.ID, envID)
	if err != nil {
		return nil, err
	}

	// Evaluate Rules using shared evaluator (attributes already built above)
	matchedRule, err := s.evaluator.EvaluateRules(ctx, flag.Key, flag.HashingAttribute, rules, attributes, s)

	if err != nil {
		return nil, err // Or convert to evaluation error
	}

	if matchedRule != nil {
		result.RuleID = &matchedRule.ID
		if matchedRule.Name != "" {
			result.RuleName = &matchedRule.Name
		}
		result.Reason = "rule_match"

		// ServeValue is the value to return when rule matches
		if matchedRule.ServeValue != nil {
			result.Value = matchedRule.ServeValue
		}
	}

	return result, nil
}

// EvaluateSegmentByID evaluates a context against a single segment (for Playground)
func (s *EvaluationService) EvaluateSegmentByID(ctx context.Context, segmentID uuid.UUID, evalCtx *evaluation.EvaluationContext) (bool, error) {
	segment, err := s.segmentRepo.GetByID(ctx, segmentID)
	if err != nil {
		return false, err
	}

	attributes := s.evaluator.BuildAttributes(evalCtx)

	for _, rule := range segment.Rules {
		match, err := s.evaluator.EvaluateCondition(rule.Condition, attributes)
		if err != nil {
			logger.ErrorContext(ctx, "Failed to evaluate segment rule",
				"segmentID", segmentID,
				"condition", rule.Condition,
				"error", err,
			)
			continue
		}
		if match {
			return true, nil
		}
	}

	return false, nil
}

// EvaluateSegment implements evaluation.SegmentEvaluator for rule-based membership checks
func (s *EvaluationService) EvaluateSegment(ctx context.Context, segmentIDs []uuid.UUID, attributes map[string]interface{}) (bool, error) {
	segments, err := s.segmentRepo.GetByIDs(ctx, segmentIDs)
	if err != nil {
		return false, err
	}

	for _, segment := range segments {
		for _, rule := range segment.Rules {
			match, err := s.evaluator.EvaluateCondition(rule.Condition, attributes)
			if err != nil {
				logger.Error("Failed to evaluate segment rule",
					"segmentID", segment.ID,
					"condition", rule.Condition,
					"error", err,
				)
				continue
			}
			if match {
				return true, nil
			}
		}
	}

	return false, nil
}
