package postgres

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSegmentRepository_CRUD(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available")
	}

	ctx := context.Background()
	repo := NewSegmentRepository(testDB)

	projectID, _ := setupTestProject(t, ctx)

	t.Run("Create and Get Segment", func(t *testing.T) {
		input := domain.CreateSegmentInput{
			ProjectID:   projectID,
			Name:        "Test Segment",
			Key:         "test-segment-" + uuid.NewString()[:8],
			Description: "Test Description",
		}

		created, err := repo.Create(ctx, input)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, created.ID)
		assert.Equal(t, input.Name, created.Name)
		assert.Equal(t, input.Key, created.Key)

		found, err := repo.GetByID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, created.ID, found.ID)
		assert.Equal(t, created.Name, found.Name)
	})

	t.Run("Update Segment", func(t *testing.T) {
		input := domain.CreateSegmentInput{
			ProjectID: projectID,
			Name:      "Segment to Update",
			Key:       "update-seg-" + uuid.NewString()[:8],
		}
		created, _ := repo.Create(ctx, input)

		newName := "Updated Segment Name"
		updated, err := repo.Update(ctx, created.ID, domain.UpdateSegmentInput{
			Name: &newName,
		})
		require.NoError(t, err)
		assert.Equal(t, newName, updated.Name)
	})

	t.Run("Delete Segment", func(t *testing.T) {
		input := domain.CreateSegmentInput{
			ProjectID: projectID,
			Name:      "Segment to Delete",
			Key:       "delete-seg-" + uuid.NewString()[:8],
		}
		created, _ := repo.Create(ctx, input)

		err := repo.Delete(ctx, created.ID)
		require.NoError(t, err)

		_, err = repo.GetByID(ctx, created.ID)
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("List Segments by Project", func(t *testing.T) {
		for i := 0; i < 3; i++ {
			repo.Create(ctx, domain.CreateSegmentInput{
				ProjectID: projectID,
				Name:      fmt.Sprintf("Listed Segment %d", i),
				Key:       fmt.Sprintf("list-seg-%d-%s", i, uuid.NewString()[:4]),
			})
		}

		segments, err := repo.ListByProject(ctx, projectID)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(segments), 3)
	})
}

func TestSegmentRepository_Rules(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available")
	}

	ctx := context.Background()
	repo := NewSegmentRepository(testDB)

	projectID, _ := setupTestProject(t, ctx)

	t.Run("Create segment with rules", func(t *testing.T) {
		input := domain.CreateSegmentInput{
			ProjectID: projectID,
			Name:      "Rule Segment",
			Key:       "rule-segment-" + uuid.NewString()[:8],
			Rules: []domain.SegmentRuleInput{
				{Condition: "user.email.endsWith(\"@example.com\")"},
			},
		}
		segment, err := repo.Create(ctx, input)
		require.NoError(t, err)
		assert.Len(t, segment.Rules, 1)
		assert.Equal(t, input.Rules[0].Condition, segment.Rules[0].Condition)

		found, _ := repo.GetByID(ctx, segment.ID)
		assert.Len(t, found.Rules, 1)
	})

	t.Run("Update segment rules", func(t *testing.T) {
		input := domain.CreateSegmentInput{
			ProjectID: projectID,
			Name:      "Segment to Update Rules",
			Key:       "update-rules-" + uuid.NewString()[:8],
		}
		segment, _ := repo.Create(ctx, input)

		newRules := []domain.SegmentRuleInput{
			{Condition: "user.attr == \"val\""},
		}
		updated, err := repo.Update(ctx, segment.ID, domain.UpdateSegmentInput{
			Rules: newRules,
		})
		require.NoError(t, err)
		assert.Len(t, updated.Rules, 1)
		assert.Equal(t, "user.attr == \"val\"", updated.Rules[0].Condition)
	})
}

func TestSegmentRepository_GetByIDs(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available")
	}

	ctx := context.Background()
	repo := NewSegmentRepository(testDB)

	projectID, _ := setupTestProject(t, ctx)

	ids := []uuid.UUID{}
	for i := 0; i < 2; i++ {
		s, _ := repo.Create(ctx, domain.CreateSegmentInput{
			ProjectID: projectID,
			Name:      fmt.Sprintf("Segment %d", i),
			Key:       fmt.Sprintf("seg-ids-%d-%s", i, uuid.NewString()[:4]),
		})
		ids = append(ids, s.ID)
	}

	segments, err := repo.GetByIDs(ctx, ids)
	require.NoError(t, err)
	assert.Len(t, segments, 2)
}
