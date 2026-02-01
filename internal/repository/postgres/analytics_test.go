package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnalyticsRepository_GetFlagStats_NoData(t *testing.T) {
	ctx := context.Background()
	repo := NewAnalyticsRepository(testDB)

	// Create random IDs to ensure no data exists
	projectID := uuid.New()
	envID := uuid.New()
	flagID := uuid.New()

	// 1. Test GetFlagStats with no data
	startTime := time.Now().Add(-24 * time.Hour)
	endTime := time.Now()

	t.Run("GetFlagStats returns empty valid object when no data exists", func(t *testing.T) {
		stats, err := repo.GetFlagStats(ctx, flagID, envID, startTime, endTime)
		require.NoError(t, err)
		require.NotNil(t, stats)
		assert.Equal(t, int64(0), stats.TotalEvaluations)
		assert.Equal(t, int64(0), stats.UniqueUsers)
		assert.NotNil(t, stats.VariationCounts, "VariationCounts map should be initialized")
		assert.NotNil(t, stats.ReasonCounts, "ReasonCounts map should be initialized")
		assert.Empty(t, stats.VariationCounts)
		assert.Empty(t, stats.ReasonCounts)
	})

	t.Run("GetProjectSummary returns valid object when no data exists", func(t *testing.T) {
		summary, err := repo.GetProjectSummary(ctx, projectID, &envID, startTime, endTime)
		require.NoError(t, err)
		require.NotNil(t, summary)
		assert.Equal(t, int64(0), summary.TotalEvaluations)
		assert.Equal(t, int64(0), summary.UniqueUsers)
		assert.NotNil(t, summary.TopFlags)
		assert.Empty(t, summary.TopFlags)
	})
}
