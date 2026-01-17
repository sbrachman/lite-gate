package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/logger"
	"github.com/litegate/lite-gate/internal/repository"
)

// SchedulerService handles scheduled flag changes
type SchedulerService struct {
	scheduleRepo repository.ScheduledChangeRepository
	flagRepo     repository.FlagRepository
	auditSvc     *AuditService
}

// NewSchedulerService creates a new scheduler service
func NewSchedulerService(
	scheduleRepo repository.ScheduledChangeRepository,
	flagRepo repository.FlagRepository,
	auditSvc *AuditService,
) *SchedulerService {
	return &SchedulerService{
		scheduleRepo: scheduleRepo,
		flagRepo:     flagRepo,
		auditSvc:     auditSvc,
	}
}

// CreateScheduledChange creates a new scheduled change
func (s *SchedulerService) CreateScheduledChange(ctx context.Context, input domain.CreateScheduledChangeInput) (*domain.ScheduledChange, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	change, err := s.scheduleRepo.Create(ctx, input)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to create scheduled change",
			"error", err,
			"flagId", input.FlagID,
			"changeType", input.ChangeType,
		)
		return nil, err
	}

	logger.InfoContext(ctx, "Created scheduled change",
		"changeId", change.ID,
		"flagId", change.FlagID,
		"changeType", change.ChangeType,
		"scheduledAt", change.ScheduledAt,
	)

	return change, nil
}

// GetScheduledChange returns a scheduled change by ID
func (s *SchedulerService) GetScheduledChange(ctx context.Context, id uuid.UUID) (*domain.ScheduledChange, error) {
	return s.scheduleRepo.GetByID(ctx, id)
}

// ListScheduledChanges returns scheduled changes for a flag
func (s *SchedulerService) ListScheduledChanges(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.ScheduledChange, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return s.scheduleRepo.ListByFlag(ctx, flagID, limit)
}

// CancelScheduledChange cancels a pending scheduled change
func (s *SchedulerService) CancelScheduledChange(ctx context.Context, id uuid.UUID) error {
	err := s.scheduleRepo.Cancel(ctx, id)
	if err != nil {
		return err
	}

	logger.InfoContext(ctx, "Cancelled scheduled change", "changeId", id)
	return nil
}

// ProcessPendingChanges processes all pending scheduled changes that are due
func (s *SchedulerService) ProcessPendingChanges(ctx context.Context) error {
	changes, err := s.scheduleRepo.ListPending(ctx, time.Now())
	if err != nil {
		return err
	}

	for _, change := range changes {
		if err := s.executeChange(ctx, &change); err != nil {
			logger.ErrorContext(ctx, "Failed to execute scheduled change",
				"error", err,
				"changeId", change.ID,
				"flagId", change.FlagID,
			)
			if markErr := s.scheduleRepo.MarkFailed(ctx, change.ID, err.Error()); markErr != nil {
				logger.ErrorContext(ctx, "Failed to mark change as failed",
					"error", markErr,
					"changeId", change.ID,
				)
			}
		} else {
			if markErr := s.scheduleRepo.MarkExecuted(ctx, change.ID); markErr != nil {
				logger.ErrorContext(ctx, "Failed to mark change as executed",
					"error", markErr,
					"changeId", change.ID,
				)
			}
			logger.InfoContext(ctx, "Executed scheduled change",
				"changeId", change.ID,
				"flagId", change.FlagID,
				"changeType", change.ChangeType,
			)
		}
	}

	return nil
}

func (s *SchedulerService) executeChange(ctx context.Context, change *domain.ScheduledChange) error {
	// Fetch flag for audit logging
	flag, err := s.flagRepo.GetByID(ctx, change.FlagID)
	if err != nil {
		return err
	}

	var executeErr error
	switch change.ChangeType {
	case domain.ScheduledChangeEnable:
		executeErr = s.flagRepo.SetFlagEnabled(ctx, change.FlagID, change.EnvironmentID, true)
		if executeErr == nil && change.CreatedBy != nil && s.auditSvc != nil {
			s.auditSvc.LogFlagToggle(ctx, *change.CreatedBy, flag, change.EnvironmentID, change.EnvironmentID.String(), true)
		}

	case domain.ScheduledChangeDisable:
		executeErr = s.flagRepo.SetFlagEnabled(ctx, change.FlagID, change.EnvironmentID, false)
		if executeErr == nil && change.CreatedBy != nil && s.auditSvc != nil {
			s.auditSvc.LogFlagToggle(ctx, *change.CreatedBy, flag, change.EnvironmentID, change.EnvironmentID.String(), false)
		}

	case domain.ScheduledChangeRollout:
		var rolloutValue domain.RolloutChangeValue
		if err := json.Unmarshal(change.ChangeValue, &rolloutValue); err != nil {
			return err
		}
		executeErr = s.flagRepo.SetRolloutPercentage(ctx, change.FlagID, change.EnvironmentID, &rolloutValue.Percentage)
		if executeErr == nil && change.CreatedBy != nil && s.auditSvc != nil {
			s.auditSvc.LogFlagRollout(ctx, *change.CreatedBy, flag, change.EnvironmentID, change.EnvironmentID.String(), &rolloutValue.Percentage)
		}

	default:
		return domain.ErrInvalidChangeType
	}

	return executeErr
}

// StartBackgroundProcessor starts a background goroutine to process scheduled changes
func (s *SchedulerService) StartBackgroundProcessor(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				logger.InfoContext(ctx, "Scheduler background processor stopped")
				return
			case <-ticker.C:
				if err := s.ProcessPendingChanges(ctx); err != nil {
					logger.ErrorContext(ctx, "Error processing pending changes", "error", err)
				}
			}
		}
	}()

	logger.InfoContext(ctx, "Scheduler background processor started", "interval", interval)
}
