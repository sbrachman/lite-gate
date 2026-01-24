package postgres

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectRepository_CRUD(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available")
	}

	ctx := context.Background()
	repo := NewProjectRepository(testDB)

	// Setup Org
	orgID := uuid.New()
	slug := "org-" + orgID.String()[:8]
	_, err := testDB.Pool.Exec(ctx, `
		INSERT INTO organizations (id, name, slug, created_at, updated_at)
		VALUES ($1, 'Test Org', $2, NOW(), NOW())
	`, orgID, slug)
	require.NoError(t, err)

	t.Run("Create and Get Project", func(t *testing.T) {
		input := domain.CreateProjectInput{
			OrganizationID: orgID,
			Name:           "Test Project",
			Key:            "test-proj-" + uuid.NewString()[:8],
		}

		created, err := repo.Create(ctx, input)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, created.ID)
		assert.Equal(t, input.Name, created.Name)
		assert.Equal(t, input.Key, created.Key)

		found, err := repo.GetByID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, created.ID, found.ID)

		foundByKey, err := repo.GetByKey(ctx, input.Key)
		require.NoError(t, err)
		assert.Equal(t, created.ID, foundByKey.ID)
	})

	t.Run("List Projects", func(t *testing.T) {
		projects, err := repo.ListByOrganization(ctx, orgID)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(projects), 1)
	})

	t.Run("Delete Project", func(t *testing.T) {
		input := domain.CreateProjectInput{
			OrganizationID: orgID,
			Name:           "To Delete",
			Key:            "delete-proj-" + uuid.NewString()[:8],
		}
		created, _ := repo.Create(ctx, input)

		err := repo.Delete(ctx, created.ID)
		require.NoError(t, err)

		_, err = repo.GetByID(ctx, created.ID)
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})
}

func TestEnvironmentRepository_CRUD(t *testing.T) {
	if testDB == nil {
		t.Skip("Database not available")
	}

	ctx := context.Background()
	projRepo := NewProjectRepository(testDB)
	repo := NewEnvironmentRepository(testDB)

	// Setup prerequisites
	orgID := uuid.New()
	testDB.Pool.Exec(ctx, "INSERT INTO organizations (id, name, slug) VALUES ($1, 'Org', $2)", orgID, "org-"+uuid.NewString()[:8])
	proj, _ := projRepo.Create(ctx, domain.CreateProjectInput{
		OrganizationID: orgID,
		Name:           "Proj for Env",
		Key:            "proj-env-" + uuid.NewString()[:8],
	})

	t.Run("Create and Get Environment", func(t *testing.T) {
		input := domain.CreateEnvironmentInput{
			ProjectID: proj.ID,
			Name:      "Production",
			Key:       "prod-" + uuid.NewString()[:4], // Shorter key to fit in 64 chars
		}

		created, err := repo.Create(ctx, input)
		require.NoError(t, err)
		require.NotNil(t, created)
		assert.NotEqual(t, uuid.Nil, created.ID)
		assert.Equal(t, input.Name, created.Name)
		assert.NotEqual(t, "", created.SDKKey)

		found, err := repo.GetByID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, created.ID, found.ID)

		// Use the raw SDK key for lookup (the hashed key is stored in created.SDKKey)
		foundBySDK, err := repo.GetBySDKKey(ctx, created.RawSDKKey)
		require.NoError(t, err)
		assert.Equal(t, created.ID, foundBySDK.ID)
	})

	t.Run("Rotate SDK Key", func(t *testing.T) {
		input := domain.CreateEnvironmentInput{
			ProjectID: proj.ID,
			Name:      "To Rotate",
			Key:       "rot-" + uuid.NewString()[:4], // Shorter key
		}
		created, err := repo.Create(ctx, input)
		require.NoError(t, err)
		require.NotNil(t, created)
		oldKey := created.SDKKey

		rotated, err := repo.RotateSDKKey(ctx, created.ID)
		require.NoError(t, err)
		assert.NotEqual(t, oldKey, rotated.SDKKey)

		// Use the raw SDK key for lookup
		found, err := repo.GetBySDKKey(ctx, rotated.RawSDKKey)
		require.NoError(t, err)
		assert.Equal(t, rotated.ID, found.ID)
	})

	t.Run("List Environments", func(t *testing.T) {
		envs, err := repo.ListByProject(ctx, proj.ID)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(envs), 1)
	})
}
