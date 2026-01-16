package evaluation

import (
	"context"
	"crypto/md5"
	"encoding/binary"
	"fmt"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/engine"
)

// EvaluationContext represents the context for flag evaluation
type EvaluationContext struct {
	// Entities is a map of context kind (e.g., "user", "tenant", "device") to context data
	Entities map[string]EntityContext `json:"entities"`
}

// EntityContext represents a single entity in the evaluation context
type EntityContext struct {
	Key        string                 `json:"key"`
	Attributes map[string]interface{} `json:"attributes,omitempty"`
}

// FlagDefinition represents a flag and its rules for evaluation
// Shared by SDK and Service response
type FlagDefinition struct {
	domain.FlagWithEnvironment
	Rules []domain.Rule `json:"rules"`
}

// Evaluator handles core flag evaluation logic
type Evaluator struct {
	engine *engine.Engine
}

func NewEvaluator(e *engine.Engine) *Evaluator {
	return &Evaluator{engine: e}
}

// BuildAttributes flattens the evaluation context into a map compatible with the engine
func (e *Evaluator) BuildAttributes(evalCtx *EvaluationContext) map[string]interface{} {
	attributes := make(map[string]interface{})

	if evalCtx == nil || evalCtx.Entities == nil {
		return attributes
	}

	for kind, entity := range evalCtx.Entities {
		entityAttrs := make(map[string]interface{})
		entityAttrs["key"] = entity.Key

		// Merge custom attributes
		for k, v := range entity.Attributes {
			entityAttrs[k] = v
		}

		attributes[kind] = entityAttrs
	}

	return attributes
}

// DeterministicHashing calculates a rollout score (0.0 - 100.0)
func (e *Evaluator) DeterministicHashing(flagKey, hashInput string) float64 {
	data := fmt.Sprintf("%s:%s", flagKey, hashInput)
	hash := md5.Sum([]byte(data))
	// Use first 8 bytes of hash as a uint64
	val := binary.BigEndian.Uint64(hash[:8])
	return float64(val%10000) / 100.0
}

// SegmentEvaluator interface allows injecting segment logic (Repo-based or In-Memory)
type SegmentEvaluator interface {
	EvaluateSegment(ctx context.Context, segmentIDs []uuid.UUID, attributes map[string]interface{}) (bool, error)
}

// EvaluateCondition exposes the engine's evaluate method for simple boolean expressions
func (e *Evaluator) EvaluateCondition(expression string, attributes map[string]interface{}) (bool, error) {
	return e.engine.Evaluate(expression, attributes)
}

// GetHashInput evaluates the dynamic hashing attribute against the context
func (e *Evaluator) GetHashInput(hashingAttribute string, attributes map[string]interface{}) string {
	if hashingAttribute == "" {
		hashingAttribute = "user.key"
	}

	hashInput := ""
	val, err := e.engine.EvaluateValue(hashingAttribute, attributes)
	if err == nil && val != nil {
		hashInput = fmt.Sprintf("%v", val)
	}

	// Fallback to user.key if specific attribute expression failed or yielded nil
	if hashInput == "" {
		if userVal, err := e.engine.EvaluateValue("user.key", attributes); err == nil && userVal != nil {
			hashInput = fmt.Sprintf("%v", userVal)
		}
	}
	return hashInput
}

// EvaluateRule set against the attributes
func (e *Evaluator) EvaluateRules(
	ctx context.Context,
	flagKey string,
	hashingAttribute string,
	rules []domain.Rule,
	attributes map[string]interface{},
	segmentEval SegmentEvaluator,
) (*domain.Rule, error) {
	for i := range rules {
		rule := &rules[i]

		// 1. Check Segment Membership
		if len(rule.SegmentIDs) > 0 {
			if segmentEval == nil {
				// If no segment evaluator provided but segments required, skip rule
				continue
			}
			match, err := segmentEval.EvaluateSegment(ctx, rule.SegmentIDs, attributes)
			if err != nil || !match {
				continue
			}
		}

		// 2. Evaluate Condition
		if rule.Condition != "" && rule.Condition != "true" {
			match, err := e.engine.Evaluate(rule.Condition, attributes)
			if err != nil || !match {
				continue
			}
		}

		// 3. Rollout Check
		if rule.RolloutPercent != nil {
			hashInput := e.GetHashInput(hashingAttribute, attributes)
			score := e.DeterministicHashing(flagKey, hashInput)
			if score > float64(*rule.RolloutPercent) {
				continue
			}
		}

		// Match found
		return rule, nil
	}
	return nil, nil // No match
}
