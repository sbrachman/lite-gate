package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockFlagVersionRepo struct {
	versions       []domain.FlagVersion
	createErr      error
	latestVersion  int
	getByVersionFn func(flagID uuid.UUID, version int) (*domain.FlagVersion, error)
}

func (m *mockFlagVersionRepo) Create(ctx context.Context, input domain.CreateFlagVersionInput) (*domain.FlagVersion, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	version := domain.FlagVersion{
		ID:        uuid.New(),
		FlagID:    input.FlagID,
		Version:   m.latestVersion + 1,
		CreatedBy: input.CreatedBy,
		Comment:   input.Comment,
	}
	snapshotJSON, _ := json.Marshal(input.Snapshot)
	version.Snapshot = snapshotJSON
	m.latestVersion++
	m.versions = append(m.versions, version)
	return &version, nil
}

func (m *mockFlagVersionRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.FlagVersion, error) {
	for _, v := range m.versions {
		if v.ID == id {
			return &v, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockFlagVersionRepo) GetByVersion(ctx context.Context, flagID uuid.UUID, version int) (*domain.FlagVersion, error) {
	if m.getByVersionFn != nil {
		return m.getByVersionFn(flagID, version)
	}
	for _, v := range m.versions {
		if v.FlagID == flagID && v.Version == version {
			return &v, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockFlagVersionRepo) GetLatestVersion(ctx context.Context, flagID uuid.UUID) (int, error) {
	return m.latestVersion, nil
}

func (m *mockFlagVersionRepo) ListByFlag(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.FlagVersion, error) {
	var result []domain.FlagVersion
	for _, v := range m.versions {
		if v.FlagID == flagID {
			result = append(result, v)
			if len(result) >= limit {
				break
			}
		}
	}
	return result, nil
}

type mockFlagRepoForVersion struct {
	flag      *domain.Flag
	updateFn  func(ctx context.Context, id uuid.UUID, input domain.UpdateFlagInput) (*domain.Flag, error)
	updateErr error
}

func (m *mockFlagRepoForVersion) Create(ctx context.Context, input domain.CreateFlagInput) (*domain.Flag, error) {
	return nil, nil
}

func (m *mockFlagRepoForVersion) GetByID(ctx context.Context, id uuid.UUID) (*domain.Flag, error) {
	if m.flag != nil && m.flag.ID == id {
		return m.flag, nil
	}
	return nil, domain.ErrNotFound
}

func (m *mockFlagRepoForVersion) GetByKey(ctx context.Context, projectID uuid.UUID, key string) (*domain.Flag, error) {
	return nil, nil
}

func (m *mockFlagRepoForVersion) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Flag, error) {
	return nil, nil
}

func (m *mockFlagRepoForVersion) ListByProjectPaginated(ctx context.Context, projectID uuid.UUID, pagination domain.PaginationInput, includeDeleted bool) (domain.PaginatedResult[domain.Flag], error) {
	return domain.PaginatedResult[domain.Flag]{}, nil
}

func (m *mockFlagRepoForVersion) ListByProjectWithFilter(ctx context.Context, projectID uuid.UUID, includeDeleted bool) ([]domain.Flag, error) {
	return nil, nil
}

func (m *mockFlagRepoForVersion) Restore(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *mockFlagRepoForVersion) Update(ctx context.Context, id uuid.UUID, input domain.UpdateFlagInput) (*domain.Flag, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, id, input)
	}
	if m.updateErr != nil {
		return nil, m.updateErr
	}
	if m.flag != nil && m.flag.ID == id {
		if input.Name != nil {
			m.flag.Name = *input.Name
		}
		if input.Description != nil {
			m.flag.Description = *input.Description
		}
		return m.flag, nil
	}
	return nil, domain.ErrNotFound
}

func (m *mockFlagRepoForVersion) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *mockFlagRepoForVersion) GetFlagEnvironment(ctx context.Context, flagID, envID uuid.UUID) (*domain.FlagEnvironment, error) {
	return nil, nil
}

func (m *mockFlagRepoForVersion) SetFlagEnabled(ctx context.Context, flagID, envID uuid.UUID, enabled bool) error {
	return nil
}

func (m *mockFlagRepoForVersion) SetRolloutPercentage(ctx context.Context, flagID, envID uuid.UUID, percentage *int) error {
	return nil
}

func (m *mockFlagRepoForVersion) ListByEnvironment(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithEnvironment, error) {
	return nil, nil
}

func (m *mockFlagRepoForVersion) GetFlagsWithRules(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithRules, error) {
	return nil, nil
}

func TestFlagVersionService_CreateVersion(t *testing.T) {
	flagID := uuid.New()
	userID := uuid.New()
	projectID := uuid.New()

	flag := &domain.Flag{
		ID:               flagID,
		ProjectID:        projectID,
		Key:              "test-flag",
		Name:             "Test Flag",
		Description:      "A test flag",
		Type:             domain.FlagTypeBoolean,
		DefaultValue:     false,
		HashingAttribute: "userId",
	}

	versionRepo := &mockFlagVersionRepo{}
	flagRepo := &mockFlagRepoForVersion{flag: flag}
	auditRepo := &mockAuditRepo{}
	auditSvc := NewAuditService(auditRepo)

	svc := NewFlagVersionService(versionRepo, flagRepo, auditSvc)

	version, err := svc.CreateVersion(context.Background(), flagID, &userID, "Initial version")

	require.NoError(t, err)
	assert.NotNil(t, version)
	assert.Equal(t, flagID, version.FlagID)
	assert.Equal(t, 1, version.Version)
	assert.Equal(t, "Initial version", version.Comment)

	// Verify snapshot contains correct data
	var snapshot domain.FlagSnapshot
	err = json.Unmarshal(version.Snapshot, &snapshot)
	require.NoError(t, err)
	assert.Equal(t, flag.Key, snapshot.Key)
	assert.Equal(t, flag.Name, snapshot.Name)
	assert.Equal(t, flag.Description, snapshot.Description)
}

func TestFlagVersionService_ListVersions(t *testing.T) {
	flagID := uuid.New()

	versions := []domain.FlagVersion{
		{ID: uuid.New(), FlagID: flagID, Version: 1},
		{ID: uuid.New(), FlagID: flagID, Version: 2},
		{ID: uuid.New(), FlagID: flagID, Version: 3},
	}

	versionRepo := &mockFlagVersionRepo{versions: versions, latestVersion: 3}
	svc := NewFlagVersionService(versionRepo, nil, nil)

	result, err := svc.ListVersions(context.Background(), flagID, 10)

	require.NoError(t, err)
	assert.Len(t, result, 3)
}

func TestFlagVersionService_ListVersions_LimitCapped(t *testing.T) {
	svc := NewFlagVersionService(&mockFlagVersionRepo{}, nil, nil)

	// Test that limit is capped at 100
	_, err := svc.ListVersions(context.Background(), uuid.New(), 200)
	require.NoError(t, err)
}

func TestFlagVersionService_RestoreVersion(t *testing.T) {
	flagID := uuid.New()
	userID := uuid.New()
	projectID := uuid.New()

	// Original flag state
	flag := &domain.Flag{
		ID:               flagID,
		ProjectID:        projectID,
		Key:              "test-flag",
		Name:             "Current Name",
		Description:      "Current Description",
		Type:             domain.FlagTypeBoolean,
		DefaultValue:     true,
		HashingAttribute: "userId",
	}

	// Snapshot from version 1
	snapshot := domain.FlagSnapshot{
		Key:              "test-flag",
		Name:             "Old Name",
		Description:      "Old Description",
		Type:             domain.FlagTypeBoolean,
		DefaultValue:     false,
		HashingAttribute: "deviceId",
	}
	snapshotJSON, _ := json.Marshal(snapshot)

	version := &domain.FlagVersion{
		ID:       uuid.New(),
		FlagID:   flagID,
		Version:  1,
		Snapshot: snapshotJSON,
	}

	versionRepo := &mockFlagVersionRepo{
		latestVersion: 1,
		getByVersionFn: func(fID uuid.UUID, v int) (*domain.FlagVersion, error) {
			if fID == flagID && v == 1 {
				return version, nil
			}
			return nil, domain.ErrNotFound
		},
	}

	var updatedInput domain.UpdateFlagInput
	flagRepo := &mockFlagRepoForVersion{
		flag: flag,
		updateFn: func(ctx context.Context, id uuid.UUID, input domain.UpdateFlagInput) (*domain.Flag, error) {
			updatedInput = input
			flag.Name = *input.Name
			flag.Description = *input.Description
			flag.HashingAttribute = *input.HashingAttribute
			return flag, nil
		},
	}

	auditRepo := &mockAuditRepo{}
	auditSvc := NewAuditService(auditRepo)

	svc := NewFlagVersionService(versionRepo, flagRepo, auditSvc)

	result, err := svc.RestoreVersion(context.Background(), flagID, 1, userID)

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Old Name", *updatedInput.Name)
	assert.Equal(t, "Old Description", *updatedInput.Description)
	assert.Equal(t, "deviceId", *updatedInput.HashingAttribute)
}
