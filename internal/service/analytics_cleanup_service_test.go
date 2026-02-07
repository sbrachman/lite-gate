package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/litegate/lite-gate/testutil/mocks"
)

func TestCleanupOldData_Success(t *testing.T) {
	ctx := context.Background()
	retentionDays := 90

	var aggregateCalled bool
	var deleteCalled bool
	var deleteCalledAfterAggregate bool

	mockRepo := &mocks.MockAnalyticsRepository{
		AggregateHourlyToDailyFunc: func(ctx context.Context, before time.Time) error {
			aggregateCalled = true
			// Verify the 'before' time is approximately 7 days ago
			expectedBefore := time.Now().AddDate(0, 0, -7)
			diff := expectedBefore.Sub(before).Abs()
			if diff > time.Second {
				t.Errorf("AggregateHourlyToDaily called with incorrect time: got %v, want approximately %v (diff: %v)", before, expectedBefore, diff)
			}
			return nil
		},
		DeleteOldSummariesFunc: func(ctx context.Context, before time.Time) (int64, error) {
			deleteCalled = true
			if !aggregateCalled {
				t.Error("DeleteOldSummaries called before AggregateHourlyToDaily")
			} else {
				deleteCalledAfterAggregate = true
			}
			// Verify the 'before' time is approximately retentionDays ago
			expectedBefore := time.Now().AddDate(0, 0, -retentionDays)
			diff := expectedBefore.Sub(before).Abs()
			if diff > time.Second {
				t.Errorf("DeleteOldSummaries called with incorrect time: got %v, want approximately %v (diff: %v)", before, expectedBefore, diff)
			}
			return 1234, nil
		},
	}

	service := NewAnalyticsService(mockRepo)
	count, err := service.CleanupOldData(ctx, retentionDays)

	if err != nil {
		t.Errorf("CleanupOldData() returned unexpected error: %v", err)
	}

	if count != 1234 {
		t.Errorf("CleanupOldData() returned count = %d, want 1234", count)
	}

	if !aggregateCalled {
		t.Error("AggregateHourlyToDaily was not called")
	}

	if !deleteCalled {
		t.Error("DeleteOldSummaries was not called")
	}

	if !deleteCalledAfterAggregate {
		t.Error("DeleteOldSummaries was not called after AggregateHourlyToDaily")
	}
}

func TestCleanupOldData_ZeroRetention(t *testing.T) {
	ctx := context.Background()
	retentionDays := 0

	var aggregateCalled bool
	var deleteCalled bool

	mockRepo := &mocks.MockAnalyticsRepository{
		AggregateHourlyToDailyFunc: func(ctx context.Context, before time.Time) error {
			aggregateCalled = true
			// Still should aggregate 7 days ago regardless of retention
			expectedBefore := time.Now().AddDate(0, 0, -7)
			diff := expectedBefore.Sub(before).Abs()
			if diff > time.Second {
				t.Errorf("AggregateHourlyToDaily called with incorrect time: got %v, want approximately %v", before, expectedBefore)
			}
			return nil
		},
		DeleteOldSummariesFunc: func(ctx context.Context, before time.Time) (int64, error) {
			deleteCalled = true
			// Should be called with "now" when retentionDays is 0
			expectedBefore := time.Now().AddDate(0, 0, 0)
			diff := expectedBefore.Sub(before).Abs()
			if diff > time.Second {
				t.Errorf("DeleteOldSummaries called with incorrect time: got %v, want approximately %v", before, expectedBefore)
			}
			return 42, nil
		},
	}

	service := NewAnalyticsService(mockRepo)
	count, err := service.CleanupOldData(ctx, retentionDays)

	if err != nil {
		t.Errorf("CleanupOldData() returned unexpected error: %v", err)
	}

	if count != 42 {
		t.Errorf("CleanupOldData() returned count = %d, want 42", count)
	}

	if !aggregateCalled {
		t.Error("AggregateHourlyToDaily was not called")
	}

	if !deleteCalled {
		t.Error("DeleteOldSummaries was not called")
	}
}

func TestCleanupOldData_AggregationFailure(t *testing.T) {
	ctx := context.Background()
	retentionDays := 90

	aggregationErr := errors.New("database connection failed")
	var deleteCalled bool

	mockRepo := &mocks.MockAnalyticsRepository{
		AggregateHourlyToDailyFunc: func(ctx context.Context, before time.Time) error {
			return aggregationErr
		},
		DeleteOldSummariesFunc: func(ctx context.Context, before time.Time) (int64, error) {
			deleteCalled = true
			t.Error("DeleteOldSummaries should not be called when aggregation fails")
			return 0, nil
		},
	}

	service := NewAnalyticsService(mockRepo)
	count, err := service.CleanupOldData(ctx, retentionDays)

	if err == nil {
		t.Error("CleanupOldData() should return an error when aggregation fails")
	}

	if count != 0 {
		t.Errorf("CleanupOldData() returned count = %d, want 0", count)
	}

	if deleteCalled {
		t.Error("DeleteOldSummaries should not have been called after aggregation failure")
	}

	// Verify the error message mentions aggregation failure and data loss prevention
	if err != nil {
		errMsg := err.Error()
		if !contains(errMsg, "aggregation failed") {
			t.Errorf("Error message should mention 'aggregation failed', got: %v", errMsg)
		}
		if !contains(errMsg, "cleanup aborted to prevent data loss") {
			t.Errorf("Error message should mention 'cleanup aborted to prevent data loss', got: %v", errMsg)
		}
	}
}

func TestCleanupOldData_DeleteFailure(t *testing.T) {
	ctx := context.Background()
	retentionDays := 90

	deleteErr := errors.New("disk full")
	var aggregateCalled bool

	mockRepo := &mocks.MockAnalyticsRepository{
		AggregateHourlyToDailyFunc: func(ctx context.Context, before time.Time) error {
			aggregateCalled = true
			return nil
		},
		DeleteOldSummariesFunc: func(ctx context.Context, before time.Time) (int64, error) {
			return 0, deleteErr
		},
	}

	service := NewAnalyticsService(mockRepo)
	count, err := service.CleanupOldData(ctx, retentionDays)

	if err == nil {
		t.Error("CleanupOldData() should return an error when deletion fails")
	}

	if err != deleteErr {
		t.Errorf("CleanupOldData() returned error = %v, want %v", err, deleteErr)
	}

	if count != 0 {
		t.Errorf("CleanupOldData() returned count = %d, want 0", count)
	}

	if !aggregateCalled {
		t.Error("AggregateHourlyToDaily should have been called even though deletion failed")
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && containsHelper(s, substr)))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
