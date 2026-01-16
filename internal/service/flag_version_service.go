package service

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/logger"
	"github.com/litegate/lite-gate/internal/repository"
)

// FlagVersionService handles flag versioning operations
type FlagVersionService struct {
	versionRepo repository.FlagVersionRepository
	flagRepo    repository.FlagRepository
	auditSvc    *AuditService
}

// NewFlagVersionService creates a new flag version service
func NewFlagVersionService(
	versionRepo repository.FlagVersionRepository,
	flagRepo repository.FlagRepository,
	auditSvc *AuditService,
) *FlagVersionService {
	return &FlagVersionService{
		versionRepo: versionRepo,
		flagRepo:    flagRepo,
		auditSvc:    auditSvc,
	}
}

// CreateVersion creates a snapshot of the current flag state
func (s *FlagVersionService) CreateVersion(ctx context.Context, flagID uuid.UUID, userID *uuid.UUID, comment string) (*domain.FlagVersion, error) {
	// Get current flag state
	flag, err := s.flagRepo.GetByID(ctx, flagID)
	if err != nil {
		return nil, err
	}

	// Create snapshot
	snapshot := domain.NewFlagSnapshot(flag)

	// Create version
	version, err := s.versionRepo.Create(ctx, domain.CreateFlagVersionInput{
		FlagID:    flagID,
		Snapshot:  snapshot,
		CreatedBy: userID,
		Comment:   comment,
	})
	if err != nil {
		logger.ErrorContext(ctx, "Failed to create flag version",
			"error", err,
			"flagId", flagID,
		)
		return nil, err
	}

	logger.InfoContext(ctx, "Created flag version",
		"flagId", flagID,
		"version", version.Version,
	)

	return version, nil
}

// ListVersions returns versions for a flag
func (s *FlagVersionService) ListVersions(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.FlagVersion, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	return s.versionRepo.ListByFlag(ctx, flagID, limit)
}

// GetVersion returns a specific version
func (s *FlagVersionService) GetVersion(ctx context.Context, flagID uuid.UUID, versionNum int) (*domain.FlagVersion, error) {
	return s.versionRepo.GetByVersion(ctx, flagID, versionNum)
}

// RestoreVersion restores a flag to a previous version
func (s *FlagVersionService) RestoreVersion(ctx context.Context, flagID uuid.UUID, versionNum int, userID uuid.UUID) (*domain.Flag, error) {
	// Get the version to restore
	version, err := s.versionRepo.GetByVersion(ctx, flagID, versionNum)
	if err != nil {
		return nil, err
	}

	// Parse the snapshot
	var snapshot domain.FlagSnapshot
	if err := json.Unmarshal(version.Snapshot, &snapshot); err != nil {
		return nil, err
	}

	// Get current flag state for audit
	before, err := s.flagRepo.GetByID(ctx, flagID)
	if err != nil {
		return nil, err
	}

	// Create a new version of the current state before restoring
	_, err = s.CreateVersion(ctx, flagID, &userID, "Auto-snapshot before rollback to version "+string(rune(versionNum+'0')))
	if err != nil {
		logger.ErrorContext(ctx, "Failed to create auto-snapshot before rollback",
			"error", err,
			"flagId", flagID,
		)
		// Continue anyway - we don't want to block the rollback
	}

	// Update the flag with the snapshot values
	// Note: DefaultValue and Variations are stored in snapshot but require separate updates
	updatedFlag, err := s.flagRepo.Update(ctx, flagID, domain.UpdateFlagInput{
		Name:             &snapshot.Name,
		Description:      &snapshot.Description,
		HashingAttribute: &snapshot.HashingAttribute,
	})
	if err != nil {
		return nil, err
	}

	// Log the restore action
	if s.auditSvc != nil {
		s.auditSvc.LogFlagUpdate(ctx, userID, before, updatedFlag)
	}

	logger.InfoContext(ctx, "Restored flag to version",
		"flagId", flagID,
		"version", versionNum,
	)

	return updatedFlag, nil
}
