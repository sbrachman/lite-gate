package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockScheduledChangeRepo struct {
	changes      []domain.ScheduledChange
	createErr    error
	cancelErr    error
	executedIDs  []uuid.UUID
	failedIDs    []uuid.UUID
	failedErrors map[uuid.UUID]string
}

func (m *mockScheduledChangeRepo) Create(ctx context.Context, input domain.CreateScheduledChangeInput) (*domain.ScheduledChange, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}

	var changeValueJSON json.RawMessage
	if input.ChangeValue != nil {
		changeValueJSON, _ = json.Marshal(input.ChangeValue)
	}

	change := domain.ScheduledChange{
		ID:            uuid.New(),
		FlagID:        input.FlagID,
		EnvironmentID: input.EnvironmentID,
		ChangeType:    input.ChangeType,
		ChangeValue:   changeValueJSON,
		ScheduledAt:   input.ScheduledAt,
		Status:        domain.ScheduledStatusPending,
		CreatedBy:     input.CreatedBy,
		CreatedAt:     time.Now(),
	}
	m.changes = append(m.changes, change)
	return &change, nil
}

func (m *mockScheduledChangeRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.ScheduledChange, error) {
	for _, c := range m.changes {
		if c.ID == id {
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockScheduledChangeRepo) ListByFlag(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.ScheduledChange, error) {
	var result []domain.ScheduledChange
	for _, c := range m.changes {
		if c.FlagID == flagID {
			result = append(result, c)
			if len(result) >= limit {
				break
			}
		}
	}
	return result, nil
}

func (m *mockScheduledChangeRepo) ListPending(ctx context.Context, before time.Time) ([]domain.ScheduledChange, error) {
	var result []domain.ScheduledChange
	for _, c := range m.changes {
		if c.Status == domain.ScheduledStatusPending && !c.ScheduledAt.After(before) {
			result = append(result, c)
		}
	}
	return result, nil
}

func (m *mockScheduledChangeRepo) Cancel(ctx context.Context, id uuid.UUID) error {
	if m.cancelErr != nil {
		return m.cancelErr
	}
	for i, c := range m.changes {
		if c.ID == id && c.Status == domain.ScheduledStatusPending {
			m.changes[i].Status = domain.ScheduledStatusCancelled
			return nil
		}
	}
	return domain.ErrNotFound
}

func (m *mockScheduledChangeRepo) MarkExecuted(ctx context.Context, id uuid.UUID) error {
	m.executedIDs = append(m.executedIDs, id)
	for i, c := range m.changes {
		if c.ID == id {
			m.changes[i].Status = domain.ScheduledStatusExecuted
			now := time.Now()
			m.changes[i].ExecutedAt = &now
			return nil
		}
	}
	return nil
}

func (m *mockScheduledChangeRepo) MarkFailed(ctx context.Context, id uuid.UUID, errorMsg string) error {
	m.failedIDs = append(m.failedIDs, id)
	if m.failedErrors == nil {
		m.failedErrors = make(map[uuid.UUID]string)
	}
	m.failedErrors[id] = errorMsg
	for i, c := range m.changes {
		if c.ID == id {
			m.changes[i].Status = domain.ScheduledStatusFailed
			m.changes[i].ErrorMessage = &errorMsg
			return nil
		}
	}
	return nil
}

type mockFlagRepoForScheduler struct {
	enabledFlags    map[string]bool
	rolloutPercents map[string]*int
	setEnabledErr   error
	setRolloutErr   error
}

func (m *mockFlagRepoForScheduler) Create(ctx context.Context, input domain.CreateFlagInput) (*domain.Flag, error) {
	return nil, nil
}
func (m *mockFlagRepoForScheduler) GetByID(ctx context.Context, id uuid.UUID) (*domain.Flag, error) {
	return nil, nil
}
func (m *mockFlagRepoForScheduler) GetByKey(ctx context.Context, projectID uuid.UUID, key string) (*domain.Flag, error) {
	return nil, nil
}
func (m *mockFlagRepoForScheduler) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Flag, error) {
	return nil, nil
}
func (m *mockFlagRepoForScheduler) ListByProjectPaginated(ctx context.Context, projectID uuid.UUID, pagination domain.PaginationInput, includeDeleted bool) (domain.PaginatedResult[domain.Flag], error) {
	return domain.PaginatedResult[domain.Flag]{}, nil
}
func (m *mockFlagRepoForScheduler) Update(ctx context.Context, id uuid.UUID, input domain.UpdateFlagInput) (*domain.Flag, error) {
	return nil, nil
}
func (m *mockFlagRepoForScheduler) Delete(ctx context.Context, id uuid.UUID) error { return nil }
func (m *mockFlagRepoForScheduler) GetFlagEnvironment(ctx context.Context, flagID, envID uuid.UUID) (*domain.FlagEnvironment, error) {
	return nil, nil
}
func (m *mockFlagRepoForScheduler) SetFlagEnabled(ctx context.Context, flagID, envID uuid.UUID, enabled bool) error {
	if m.setEnabledErr != nil {
		return m.setEnabledErr
	}
	if m.enabledFlags == nil {
		m.enabledFlags = make(map[string]bool)
	}
	key := flagID.String() + ":" + envID.String()
	m.enabledFlags[key] = enabled
	return nil
}
func (m *mockFlagRepoForScheduler) SetRolloutPercentage(ctx context.Context, flagID, envID uuid.UUID, percentage *int) error {
	if m.setRolloutErr != nil {
		return m.setRolloutErr
	}
	if m.rolloutPercents == nil {
		m.rolloutPercents = make(map[string]*int)
	}
	key := flagID.String() + ":" + envID.String()
	m.rolloutPercents[key] = percentage
	return nil
}
func (m *mockFlagRepoForScheduler) ListByEnvironment(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithEnvironment, error) {
	return nil, nil
}
func (m *mockFlagRepoForScheduler) Restore(ctx context.Context, id uuid.UUID) error { return nil }
func (m *mockFlagRepoForScheduler) ListByProjectWithFilter(ctx context.Context, projectID uuid.UUID, includeDeleted bool) ([]domain.Flag, error) {
	return nil, nil
}
func (m *mockFlagRepoForScheduler) GetFlagsWithRules(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithRules, error) {
	return nil, nil
}

func TestSchedulerService_CreateScheduledChange(t *testing.T) {
	scheduleRepo := &mockScheduledChangeRepo{}
	flagRepo := &mockFlagRepoForScheduler{}
	svc := NewSchedulerService(scheduleRepo, flagRepo, nil)

	flagID := uuid.New()
	envID := uuid.New()
	userID := uuid.New()
	scheduledAt := time.Now().Add(time.Hour)

	input := domain.CreateScheduledChangeInput{
		FlagID:        flagID,
		EnvironmentID: envID,
		ChangeType:    domain.ScheduledChangeEnable,
		ScheduledAt:   scheduledAt,
		CreatedBy:     &userID,
	}

	change, err := svc.CreateScheduledChange(context.Background(), input)

	require.NoError(t, err)
	assert.NotNil(t, change)
	assert.Equal(t, flagID, change.FlagID)
	assert.Equal(t, envID, change.EnvironmentID)
	assert.Equal(t, domain.ScheduledChangeEnable, change.ChangeType)
	assert.Equal(t, domain.ScheduledStatusPending, change.Status)
}

func TestSchedulerService_CreateScheduledChange_ValidationError(t *testing.T) {
	scheduleRepo := &mockScheduledChangeRepo{}
	flagRepo := &mockFlagRepoForScheduler{}
	svc := NewSchedulerService(scheduleRepo, flagRepo, nil)

	// Test past scheduled time
	input := domain.CreateScheduledChangeInput{
		FlagID:        uuid.New(),
		EnvironmentID: uuid.New(),
		ChangeType:    domain.ScheduledChangeEnable,
		ScheduledAt:   time.Now().Add(-time.Hour), // In the past
	}

	_, err := svc.CreateScheduledChange(context.Background(), input)
	assert.Error(t, err)
	assert.Equal(t, domain.ErrScheduledTimeInPast, err)
}

func TestSchedulerService_CancelScheduledChange(t *testing.T) {
	flagID := uuid.New()
	envID := uuid.New()
	changeID := uuid.New()

	scheduleRepo := &mockScheduledChangeRepo{
		changes: []domain.ScheduledChange{
			{
				ID:            changeID,
				FlagID:        flagID,
				EnvironmentID: envID,
				ChangeType:    domain.ScheduledChangeEnable,
				Status:        domain.ScheduledStatusPending,
			},
		},
	}
	svc := NewSchedulerService(scheduleRepo, nil, nil)

	err := svc.CancelScheduledChange(context.Background(), changeID)

	assert.NoError(t, err)
	assert.Equal(t, domain.ScheduledStatusCancelled, scheduleRepo.changes[0].Status)
}

func TestSchedulerService_ProcessPendingChanges_Enable(t *testing.T) {
	flagID := uuid.New()
	envID := uuid.New()
	changeID := uuid.New()

	scheduleRepo := &mockScheduledChangeRepo{
		changes: []domain.ScheduledChange{
			{
				ID:            changeID,
				FlagID:        flagID,
				EnvironmentID: envID,
				ChangeType:    domain.ScheduledChangeEnable,
				ScheduledAt:   time.Now().Add(-time.Minute), // Due
				Status:        domain.ScheduledStatusPending,
			},
		},
	}
	flagRepo := &mockFlagRepoForScheduler{}
	svc := NewSchedulerService(scheduleRepo, flagRepo, nil)

	err := svc.ProcessPendingChanges(context.Background())

	assert.NoError(t, err)
	assert.Contains(t, scheduleRepo.executedIDs, changeID)

	key := flagID.String() + ":" + envID.String()
	assert.True(t, flagRepo.enabledFlags[key])
}

func TestSchedulerService_ProcessPendingChanges_Disable(t *testing.T) {
	flagID := uuid.New()
	envID := uuid.New()
	changeID := uuid.New()

	scheduleRepo := &mockScheduledChangeRepo{
		changes: []domain.ScheduledChange{
			{
				ID:            changeID,
				FlagID:        flagID,
				EnvironmentID: envID,
				ChangeType:    domain.ScheduledChangeDisable,
				ScheduledAt:   time.Now().Add(-time.Minute),
				Status:        domain.ScheduledStatusPending,
			},
		},
	}
	flagRepo := &mockFlagRepoForScheduler{}
	svc := NewSchedulerService(scheduleRepo, flagRepo, nil)

	err := svc.ProcessPendingChanges(context.Background())

	assert.NoError(t, err)
	assert.Contains(t, scheduleRepo.executedIDs, changeID)

	key := flagID.String() + ":" + envID.String()
	assert.False(t, flagRepo.enabledFlags[key])
}

func TestSchedulerService_ProcessPendingChanges_Rollout(t *testing.T) {
	flagID := uuid.New()
	envID := uuid.New()
	changeID := uuid.New()

	rolloutValue := domain.RolloutChangeValue{Percentage: 50}
	rolloutJSON, _ := json.Marshal(rolloutValue)

	scheduleRepo := &mockScheduledChangeRepo{
		changes: []domain.ScheduledChange{
			{
				ID:            changeID,
				FlagID:        flagID,
				EnvironmentID: envID,
				ChangeType:    domain.ScheduledChangeRollout,
				ChangeValue:   rolloutJSON,
				ScheduledAt:   time.Now().Add(-time.Minute),
				Status:        domain.ScheduledStatusPending,
			},
		},
	}
	flagRepo := &mockFlagRepoForScheduler{}
	svc := NewSchedulerService(scheduleRepo, flagRepo, nil)

	err := svc.ProcessPendingChanges(context.Background())

	assert.NoError(t, err)
	assert.Contains(t, scheduleRepo.executedIDs, changeID)

	key := flagID.String() + ":" + envID.String()
	assert.NotNil(t, flagRepo.rolloutPercents[key])
	assert.Equal(t, 50, *flagRepo.rolloutPercents[key])
}

func TestSchedulerService_ProcessPendingChanges_FailedChange(t *testing.T) {
	flagID := uuid.New()
	envID := uuid.New()
	changeID := uuid.New()

	scheduleRepo := &mockScheduledChangeRepo{
		changes: []domain.ScheduledChange{
			{
				ID:            changeID,
				FlagID:        flagID,
				EnvironmentID: envID,
				ChangeType:    domain.ScheduledChangeEnable,
				ScheduledAt:   time.Now().Add(-time.Minute),
				Status:        domain.ScheduledStatusPending,
			},
		},
	}
	flagRepo := &mockFlagRepoForScheduler{
		setEnabledErr: domain.ErrNotFound,
	}
	svc := NewSchedulerService(scheduleRepo, flagRepo, nil)

	err := svc.ProcessPendingChanges(context.Background())

	assert.NoError(t, err) // Process continues even if individual changes fail
	assert.Contains(t, scheduleRepo.failedIDs, changeID)
	assert.NotEmpty(t, scheduleRepo.failedErrors[changeID])
}
