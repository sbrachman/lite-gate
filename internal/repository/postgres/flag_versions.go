package postgres

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
)

// FlagVersionRepository implements repository.FlagVersionRepository
type FlagVersionRepository struct {
	db *DB
}

// NewFlagVersionRepository creates a new flag version repository
func NewFlagVersionRepository(db *DB) *FlagVersionRepository {
	return &FlagVersionRepository{db: db}
}

// Create creates a new flag version
func (r *FlagVersionRepository) Create(ctx context.Context, input domain.CreateFlagVersionInput) (*domain.FlagVersion, error) {
	// Get the next version number
	nextVersion, err := r.GetLatestVersion(ctx, input.FlagID)
	if err != nil {
		return nil, err
	}
	nextVersion++

	// Marshal the snapshot
	snapshotJSON, err := json.Marshal(input.Snapshot)
	if err != nil {
		return nil, err
	}

	query := `
		INSERT INTO flag_versions (flag_id, version, snapshot, created_by, comment)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, flag_id, version, snapshot, created_by, created_at, comment
	`

	var version domain.FlagVersion
	err = r.db.Pool.QueryRow(ctx, query,
		input.FlagID,
		nextVersion,
		snapshotJSON,
		input.CreatedBy,
		input.Comment,
	).Scan(
		&version.ID,
		&version.FlagID,
		&version.Version,
		&version.Snapshot,
		&version.CreatedBy,
		&version.CreatedAt,
		&version.Comment,
	)
	if err != nil {
		return nil, err
	}

	return &version, nil
}

// GetByID retrieves a flag version by ID
func (r *FlagVersionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.FlagVersion, error) {
	query := `
		SELECT fv.id, fv.flag_id, fv.version, fv.snapshot, fv.created_by, fv.created_at, fv.comment,
		       u.id, u.email, u.name
		FROM flag_versions fv
		LEFT JOIN users u ON fv.created_by = u.id
		WHERE fv.id = $1
	`

	var version domain.FlagVersion
	var userID *uuid.UUID
	var userEmail, userName *string

	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&version.ID,
		&version.FlagID,
		&version.Version,
		&version.Snapshot,
		&version.CreatedBy,
		&version.CreatedAt,
		&version.Comment,
		&userID,
		&userEmail,
		&userName,
	)
	if err != nil {
		return nil, err
	}

	if userID != nil {
		version.User = &domain.User{
			ID:    *userID,
			Email: *userEmail,
			Name:  *userName,
		}
	}

	return &version, nil
}

// GetByVersion retrieves a specific version of a flag
func (r *FlagVersionRepository) GetByVersion(ctx context.Context, flagID uuid.UUID, versionNum int) (*domain.FlagVersion, error) {
	query := `
		SELECT fv.id, fv.flag_id, fv.version, fv.snapshot, fv.created_by, fv.created_at, fv.comment,
		       u.id, u.email, u.name
		FROM flag_versions fv
		LEFT JOIN users u ON fv.created_by = u.id
		WHERE fv.flag_id = $1 AND fv.version = $2
	`

	var version domain.FlagVersion
	var userID *uuid.UUID
	var userEmail, userName *string

	err := r.db.Pool.QueryRow(ctx, query, flagID, versionNum).Scan(
		&version.ID,
		&version.FlagID,
		&version.Version,
		&version.Snapshot,
		&version.CreatedBy,
		&version.CreatedAt,
		&version.Comment,
		&userID,
		&userEmail,
		&userName,
	)
	if err != nil {
		return nil, err
	}

	if userID != nil {
		version.User = &domain.User{
			ID:    *userID,
			Email: *userEmail,
			Name:  *userName,
		}
	}

	return &version, nil
}

// GetLatestVersion returns the latest version number for a flag (0 if none exist)
func (r *FlagVersionRepository) GetLatestVersion(ctx context.Context, flagID uuid.UUID) (int, error) {
	query := `SELECT COALESCE(MAX(version), 0) FROM flag_versions WHERE flag_id = $1`

	var version int
	err := r.db.Pool.QueryRow(ctx, query, flagID).Scan(&version)
	if err != nil {
		return 0, err
	}

	return version, nil
}

// ListByFlag returns all versions for a flag, ordered by version descending
func (r *FlagVersionRepository) ListByFlag(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.FlagVersion, error) {
	query := `
		SELECT fv.id, fv.flag_id, fv.version, fv.snapshot, fv.created_by, fv.created_at, fv.comment,
		       u.id, u.email, u.name
		FROM flag_versions fv
		LEFT JOIN users u ON fv.created_by = u.id
		WHERE fv.flag_id = $1
		ORDER BY fv.version DESC
		LIMIT $2
	`

	rows, err := r.db.Pool.Query(ctx, query, flagID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var versions []domain.FlagVersion
	for rows.Next() {
		var version domain.FlagVersion
		var userID *uuid.UUID
		var userEmail, userName *string

		err := rows.Scan(
			&version.ID,
			&version.FlagID,
			&version.Version,
			&version.Snapshot,
			&version.CreatedBy,
			&version.CreatedAt,
			&version.Comment,
			&userID,
			&userEmail,
			&userName,
		)
		if err != nil {
			return nil, err
		}

		if userID != nil {
			version.User = &domain.User{
				ID:    *userID,
				Email: *userEmail,
				Name:  *userName,
			}
		}

		versions = append(versions, version)
	}

	return versions, nil
}
