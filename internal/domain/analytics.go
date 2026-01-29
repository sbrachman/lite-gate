package domain

import (
	"time"

	"github.com/google/uuid"
)

// EvaluationReason describes why a particular variation was served.
type EvaluationReason string

const (
	ReasonRuleMatch EvaluationReason = "rule_match"
	ReasonDefault   EvaluationReason = "default"
	ReasonRollout   EvaluationReason = "rollout"
	ReasonDisabled  EvaluationReason = "disabled"
)

// EvaluationEvent represents a single flag evaluation event.
type EvaluationEvent struct {
	ID             uuid.UUID        `json:"id"`
	FlagID         uuid.UUID        `json:"flagId"`
	EnvironmentID  uuid.UUID        `json:"environmentId"`
	UserKey        string           `json:"userKey"`
	VariationValue interface{}      `json:"variationValue"`
	RuleID         *uuid.UUID       `json:"ruleId,omitempty"`
	Reason         EvaluationReason `json:"reason"`
	EvaluatedAt    time.Time        `json:"evaluatedAt"`
	FlagKey        string           `json:"flagKey"`
	EnvironmentKey string           `json:"environmentKey"`
}

// RecordEvaluationInput represents input for recording an evaluation.
type RecordEvaluationInput struct {
	FlagID         uuid.UUID
	FlagKey        string
	EnvironmentID  uuid.UUID
	EnvironmentKey string
	UserKey        string
	VariationValue interface{}
	RuleID         *uuid.UUID
	Reason         EvaluationReason
}

// PeriodType defines the aggregation period for stats.
type PeriodType string

const (
	PeriodHour PeriodType = "hour"
	PeriodDay  PeriodType = "day"
	PeriodWeek PeriodType = "week"
)

// EvaluationStats represents aggregated evaluation statistics.
type EvaluationStats struct {
	ID               uuid.UUID        `json:"id"`
	FlagID           uuid.UUID        `json:"flagId"`
	EnvironmentID    uuid.UUID        `json:"environmentId"`
	PeriodStart      time.Time        `json:"periodStart"`
	PeriodType       PeriodType       `json:"periodType"`
	TotalEvaluations int64            `json:"totalEvaluations"`
	UniqueUsers      int64            `json:"uniqueUsers"`
	VariationCounts  map[string]int64 `json:"variationCounts"`
	ReasonCounts     map[string]int64 `json:"reasonCounts"`
	CreatedAt        time.Time        `json:"createdAt"`
	UpdatedAt        time.Time        `json:"updatedAt"`
}

// SummaryRow represents a single row for aggregation in evaluation_summaries table.
type SummaryRow struct {
	FlagID           uuid.UUID
	EnvironmentID    uuid.UUID
	PeriodStart      time.Time
	PeriodType       PeriodType
	TotalEvaluations int64
	UniqueUsers      int64
	VariationCounts  map[string]int64
	ReasonCounts     map[string]int64
}

// FlagInsights represents analytics insights for a flag.
type FlagInsights struct {
	FlagID              uuid.UUID         `json:"flagId"`
	FlagKey             string            `json:"flagKey"`
	FlagName            string            `json:"flagName"`
	TotalEvaluations    int64             `json:"totalEvaluations"`
	UniqueUsers         int64             `json:"uniqueUsers"`
	VariationCounts     map[string]int64  `json:"variationCounts"`
	EvaluationsOverTime []TimeSeriesPoint `json:"evaluationsOverTime"`
}

// TimeSeriesPoint represents a single point in a time series.
type TimeSeriesPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     int64     `json:"value"`
}

// AnalyticsQuery represents query parameters for analytics.
type AnalyticsQuery struct {
	FlagID        *uuid.UUID
	EnvironmentID *uuid.UUID
	ProjectID     *uuid.UUID
	StartTime     time.Time
	EndTime       time.Time
	Granularity   PeriodType
	Limit         int
}

// AnalyticsSummary represents a high-level summary of analytics.
type AnalyticsSummary struct {
	TotalEvaluations    int64             `json:"totalEvaluations"`
	UniqueUsers         int64             `json:"uniqueUsers"`
	ActiveFlags         int64             `json:"activeFlags"`
	EvaluationsPerFlag  map[string]int64  `json:"evaluationsPerFlag"`
	TopFlags            []FlagUsage       `json:"topFlags"`
	EvaluationsOverTime []TimeSeriesPoint `json:"evaluationsOverTime"`
}

// FlagUsage represents usage statistics for a single flag.
type FlagUsage struct {
	FlagID          uuid.UUID        `json:"flagId"`
	FlagKey         string           `json:"flagKey"`
	FlagName        string           `json:"flagName"`
	Evaluations     int64            `json:"evaluations"`
	UniqueUsers     int64            `json:"uniqueUsers"`
	VariationCounts map[string]int64 `json:"variationCounts"`
}

// SDKEvaluationEvent represents a single flag evaluation event from an SDK.
type SDKEvaluationEvent struct {
	FlagKey   string    `json:"flagKey"`
	UserKey   string    `json:"userKey"`
	Variation string    `json:"variation"`
	Reason    string    `json:"reason"`
	Timestamp time.Time `json:"timestamp"`
}

// Validation constants for SDK events
const (
	MaxFlagKeyLength   = 255
	MaxUserKeyLength   = 255
	MaxVariationLength = 1000
	MaxReasonLength    = 100
	MaxTimestampAge    = 7 * 24 * time.Hour // Events older than 7 days are rejected
	MaxTimestampFuture = 1 * time.Hour      // Events more than 1 hour in the future are rejected
)

// Validate checks that the event has valid field lengths and timestamp.
func (e *SDKEvaluationEvent) Validate() error {
	if e.FlagKey == "" {
		return NewValidationError("flagKey is required")
	}
	if len(e.FlagKey) > MaxFlagKeyLength {
		return NewValidationError("flagKey exceeds maximum length of 255 characters")
	}
	if len(e.UserKey) > MaxUserKeyLength {
		return NewValidationError("userKey exceeds maximum length of 255 characters")
	}
	if len(e.Variation) > MaxVariationLength {
		return NewValidationError("variation exceeds maximum length of 1000 characters")
	}
	if len(e.Reason) > MaxReasonLength {
		return NewValidationError("reason exceeds maximum length of 100 characters")
	}

	now := time.Now()
	if e.Timestamp.Before(now.Add(-MaxTimestampAge)) {
		return NewValidationError("timestamp is too old (older than 7 days)")
	}
	if e.Timestamp.After(now.Add(MaxTimestampFuture)) {
		return NewValidationError("timestamp is too far in the future")
	}

	return nil
}

// SDKEventBatch represents a batch of evaluation events from an SDK.
type SDKEventBatch struct {
	Events []SDKEvaluationEvent `json:"events"`
}

// Validate validates all events in the batch.
func (b *SDKEventBatch) Validate() error {
	for i, event := range b.Events {
		if err := event.Validate(); err != nil {
			return NewValidationErrorf("event %d: %s", i, err.Error())
		}
	}
	return nil
}
