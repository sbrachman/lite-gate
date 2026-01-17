package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/stretchr/testify/assert"
)

type mockAuditRepo struct {
	createCalled bool
	lastInput    domain.CreateAuditLogInput
}

func (m *mockAuditRepo) Create(ctx context.Context, input domain.CreateAuditLogInput) (*domain.AuditLog, error) {
	m.createCalled = true
	m.lastInput = input
	return &domain.AuditLog{ID: uuid.New()}, nil
}

func (m *mockAuditRepo) ListByEntity(ctx context.Context, entityType domain.AuditEntityType, entityID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	return nil, nil
}

func (m *mockAuditRepo) ListByProject(ctx context.Context, projectID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	return nil, nil
}

func (m *mockAuditRepo) ListRecent(ctx context.Context, limit int) ([]domain.AuditLog, error) {
	return nil, nil
}

func TestAuditService_LogFlagCreate(t *testing.T) {
	repo := &mockAuditRepo{}
	service := NewAuditService(repo)

	userID := uuid.New()
	projectID := uuid.New()
	flag := &domain.Flag{
		ID:               uuid.New(),
		ProjectID:        projectID,
		Key:              "test-flag",
		Name:             "Test Flag",
		Type:             domain.FlagTypeBoolean,
		DefaultValue:     false,
		HashingAttribute: "userId",
	}

	service.LogFlagCreate(context.Background(), userID, flag)

	assert.True(t, repo.createCalled)
	assert.Equal(t, domain.AuditActionCreate, repo.lastInput.Action)
	assert.Equal(t, domain.AuditEntityFlag, repo.lastInput.EntityType)
	assert.Equal(t, flag.ID, repo.lastInput.EntityID)
	assert.Equal(t, flag.Name, repo.lastInput.EntityName)
	assert.Equal(t, &projectID, repo.lastInput.ProjectID)
	assert.Equal(t, &userID, repo.lastInput.UserID)
}

func TestAuditService_LogFlagUpdate(t *testing.T) {
	repo := &mockAuditRepo{}
	service := NewAuditService(repo)

	userID := uuid.New()
	projectID := uuid.New()
	flagID := uuid.New()

	before := &domain.Flag{
		ID:          flagID,
		ProjectID:   projectID,
		Name:        "Old Name",
		Description: "Old Description",
	}

	after := &domain.Flag{
		ID:          flagID,
		ProjectID:   projectID,
		Name:        "New Name",
		Description: "New Description",
	}

	service.LogFlagUpdate(context.Background(), userID, before, after)

	assert.True(t, repo.createCalled)
	assert.Equal(t, domain.AuditActionUpdate, repo.lastInput.Action)
	assert.Equal(t, domain.AuditEntityFlag, repo.lastInput.EntityType)

	changes, ok := repo.lastInput.Changes.(domain.AuditChanges)
	assert.True(t, ok)
	assert.Len(t, changes, 2)
}

func TestAuditService_LogFlagUpdate_NoChanges(t *testing.T) {
	repo := &mockAuditRepo{}
	service := NewAuditService(repo)

	userID := uuid.New()
	projectID := uuid.New()
	flagID := uuid.New()

	flag := &domain.Flag{
		ID:          flagID,
		ProjectID:   projectID,
		Name:        "Same Name",
		Description: "Same Description",
	}

	// Same before and after - should not create audit log
	service.LogFlagUpdate(context.Background(), userID, flag, flag)

	assert.False(t, repo.createCalled, "Should not create audit log when no changes")
}

func TestAuditService_LogFlagToggle(t *testing.T) {
	repo := &mockAuditRepo{}
	service := NewAuditService(repo)

	userID := uuid.New()
	projectID := uuid.New()
	envID := uuid.New()
	flag := &domain.Flag{
		ID:        uuid.New(),
		ProjectID: projectID,
		Name:      "Test Flag",
	}

	service.LogFlagToggle(context.Background(), userID, flag, envID, "production", true)

	assert.True(t, repo.createCalled)
	assert.Equal(t, domain.AuditActionToggle, repo.lastInput.Action)
	assert.NotNil(t, repo.lastInput.Metadata)
	assert.Equal(t, envID.String(), repo.lastInput.Metadata["environmentId"])
	assert.Equal(t, "production", repo.lastInput.Metadata["environmentName"])
}

func TestAuditService_LogFlagRollout(t *testing.T) {
	repo := &mockAuditRepo{}
	service := NewAuditService(repo)

	userID := uuid.New()
	projectID := uuid.New()
	envID := uuid.New()
	flag := &domain.Flag{
		ID:        uuid.New(),
		ProjectID: projectID,
		Name:      "Test Flag",
	}

	percentage := 50
	service.LogFlagRollout(context.Background(), userID, flag, envID, "production", &percentage)

	assert.True(t, repo.createCalled)
	assert.Equal(t, domain.AuditActionRollout, repo.lastInput.Action)
	assert.Equal(t, &percentage, repo.lastInput.Changes.(map[string]interface{})["rolloutPercentage"])
	assert.Equal(t, envID.String(), repo.lastInput.Metadata["environmentId"])
}

func TestAuditService_LogFlagDelete(t *testing.T) {
	repo := &mockAuditRepo{}
	service := NewAuditService(repo)

	userID := uuid.New()
	projectID := uuid.New()
	flag := &domain.Flag{
		ID:        uuid.New(),
		ProjectID: projectID,
		Key:       "test-flag",
		Name:      "Test Flag",
	}

	service.LogFlagDelete(context.Background(), userID, flag)

	assert.True(t, repo.createCalled)
	assert.Equal(t, domain.AuditActionDelete, repo.lastInput.Action)
	assert.Equal(t, domain.AuditEntityFlag, repo.lastInput.EntityType)
}

func TestAuditService_LogRuleCreate(t *testing.T) {
	repo := &mockAuditRepo{}
	service := NewAuditService(repo)

	userID := uuid.New()
	projectID := uuid.New()
	rollout := 100
	rule := &domain.Rule{
		ID:             uuid.New(),
		FlagID:         uuid.New(),
		EnvironmentID:  uuid.New(),
		Name:           "Test Rule",
		Condition:      "user.plan == 'premium'",
		RolloutPercent: &rollout,
		Priority:       1,
	}

	service.LogRuleCreate(context.Background(), userID, projectID, rule)

	assert.True(t, repo.createCalled)
	assert.Equal(t, domain.AuditActionCreate, repo.lastInput.Action)
	assert.Equal(t, domain.AuditEntityRule, repo.lastInput.EntityType)
	assert.Equal(t, &projectID, repo.lastInput.ProjectID)
}

func TestAuditService_LogRulesReordered(t *testing.T) {
	repo := &mockAuditRepo{}
	service := NewAuditService(repo)

	userID := uuid.New()
	projectID := uuid.New()
	flag := &domain.Flag{
		ID:        uuid.New(),
		ProjectID: projectID,
		Name:      "Test Flag",
	}
	envID := uuid.New()

	service.LogRulesReordered(context.Background(), userID, flag, envID, "production")

	assert.True(t, repo.createCalled)
	assert.Equal(t, domain.AuditActionReorder, repo.lastInput.Action)
	assert.Equal(t, flag.ID, repo.lastInput.EntityID)
	assert.Equal(t, envID.String(), repo.lastInput.Metadata["environmentId"])
}

func TestAuditService_LogRuleUpdate(t *testing.T) {
	repo := &mockAuditRepo{}
	service := NewAuditService(repo)

	userID := uuid.New()
	projectID := uuid.New()
	ruleID := uuid.New()
	flagID := uuid.New()
	envID := uuid.New()

	rolloutBefore := 50
	rolloutAfter := 100
	before := &domain.Rule{
		ID:             ruleID,
		FlagID:         flagID,
		EnvironmentID:  envID,
		Name:           "Old Name",
		Condition:      "user.plan == 'free'",
		RolloutPercent: &rolloutBefore,
	}

	after := &domain.Rule{
		ID:             ruleID,
		FlagID:         flagID,
		EnvironmentID:  envID,
		Name:           "New Name",
		Condition:      "user.plan == 'premium'",
		RolloutPercent: &rolloutAfter,
	}

	service.LogRuleUpdate(context.Background(), userID, projectID, before, after)

	assert.True(t, repo.createCalled)
	assert.Equal(t, domain.AuditActionUpdate, repo.lastInput.Action)

	changes, ok := repo.lastInput.Changes.(domain.AuditChanges)
	assert.True(t, ok)
	assert.Len(t, changes, 3) // name, condition, rolloutPercentage
}

func TestAuditService_LogSegmentCreate(t *testing.T) {
	repo := &mockAuditRepo{}
	service := NewAuditService(repo)

	userID := uuid.New()
	projectID := uuid.New()
	segment := &domain.Segment{
		ID:          uuid.New(),
		ProjectID:   projectID,
		Key:         "beta-users",
		Name:        "Beta Users",
		Description: "Users in the beta program",
	}

	service.LogSegmentCreate(context.Background(), userID, segment)

	assert.True(t, repo.createCalled)
	assert.Equal(t, domain.AuditActionCreate, repo.lastInput.Action)
	assert.Equal(t, domain.AuditEntitySegment, repo.lastInput.EntityType)
}

func TestDiffFlags(t *testing.T) {
	service := &AuditService{}

	before := &domain.Flag{
		Name:             "Old Name",
		Description:      "Old Description",
		HashingAttribute: "userId",
		DefaultValue:     false,
	}

	after := &domain.Flag{
		Name:             "New Name",
		Description:      "Old Description", // unchanged
		HashingAttribute: "deviceId",
		DefaultValue:     true,
	}

	changes := service.diffFlags(before, after)

	assert.Len(t, changes, 3)

	// Check that name change is recorded
	var foundName, foundHashing, foundDefault bool
	for _, c := range changes {
		switch c.Field {
		case "name":
			foundName = true
			assert.Equal(t, "Old Name", c.OldValue)
			assert.Equal(t, "New Name", c.NewValue)
		case "hashingAttribute":
			foundHashing = true
		case "defaultValue":
			foundDefault = true
		}
	}

	assert.True(t, foundName)
	assert.True(t, foundHashing)
	assert.True(t, foundDefault)
}

func TestDiffRules(t *testing.T) {
	service := &AuditService{}

	varID1 := uuid.New()
	varID2 := uuid.New()
	rolloutBefore := 50
	rolloutAfter := 100

	before := &domain.Rule{
		Name:           "Rule 1",
		Condition:      "user.plan == 'free'",
		RolloutPercent: &rolloutBefore,
		VariationID:    varID1,
		Priority:       1,
	}

	after := &domain.Rule{
		Name:           "Rule 1", // unchanged
		Condition:      "user.plan == 'premium'",
		RolloutPercent: &rolloutAfter,
		VariationID:    varID2,
		Priority:       1, // unchanged
	}

	changes := service.diffRules(before, after)

	assert.Len(t, changes, 3) // condition, rolloutPercent, variationId
}

func TestDiffRules_SegmentIDs(t *testing.T) {
	service := &AuditService{}

	seg1 := uuid.New()
	seg2 := uuid.New()

	before := &domain.Rule{
		SegmentIDs: []uuid.UUID{seg1},
	}

	after := &domain.Rule{
		SegmentIDs: []uuid.UUID{seg1, seg2},
	}

	changes := service.diffRules(before, after)

	assert.Len(t, changes, 1)
	assert.Equal(t, "segmentIds", changes[0].Field)
}

func TestDiffSegments_Rules(t *testing.T) {
	service := &AuditService{}

	rule1 := domain.SegmentRule{ID: uuid.New(), Condition: "user.attr == 'A'"}

	before := &domain.Segment{
		Rules: []domain.SegmentRule{rule1},
	}

	after := &domain.Segment{
		Rules: []domain.SegmentRule{
			rule1,
			{ID: uuid.New(), Condition: "user.attr == 'B'"},
		},
	}

	changes := service.diffSegments(before, after)

	assert.Len(t, changes, 1)
	assert.Equal(t, "rules", changes[0].Field)
}
