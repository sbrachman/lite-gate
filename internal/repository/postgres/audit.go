package postgres

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
)

type AuditLogRepository struct {
	db *DB
}

func NewAuditLogRepository(db *DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

func (r *AuditLogRepository) Create(ctx context.Context, input domain.CreateAuditLogInput) (*domain.AuditLog, error) {
	var changesBytes []byte
	var metadataBytes []byte
	var err error

	if input.Changes != nil {
		changesBytes, err = json.Marshal(input.Changes)
		if err != nil {
			return nil, err
		}
	}

	if input.Metadata != nil {
		metadataBytes, err = json.Marshal(input.Metadata)
		if err != nil {
			return nil, err
		}
	}

	var audit domain.AuditLog
	err = r.db.Executor.QueryRow(ctx, `
		INSERT INTO audit_logs (project_id, user_id, action, entity_type, entity_id, entity_name, changes, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, project_id, user_id, action, entity_type, entity_id, entity_name, changes, metadata, created_at
	`, input.ProjectID, input.UserID, input.Action, input.EntityType, input.EntityID, input.EntityName, changesBytes, metadataBytes).Scan(
		&audit.ID,
		&audit.ProjectID,
		&audit.UserID,
		&audit.Action,
		&audit.EntityType,
		&audit.EntityID,
		&audit.EntityName,
		&audit.Changes,
		&audit.Metadata,
		&audit.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &audit, nil
}

func (r *AuditLogRepository) ListByEntity(ctx context.Context, entityType domain.AuditEntityType, entityID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	rows, err := r.db.Executor.Query(ctx, `
		SELECT
			al.id, al.project_id, al.user_id, al.action, al.entity_type, al.entity_id, al.entity_name, al.changes, al.metadata, al.created_at,
			u.id, u.email, u.name, u.avatar_url
		FROM audit_logs al
		LEFT JOIN users u ON al.user_id = u.id
		WHERE al.entity_type = $1 AND al.entity_id = $2
		ORDER BY al.created_at DESC
		LIMIT $3
	`, entityType, entityID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanAuditLogs(rows)
}

func (r *AuditLogRepository) ListByFlag(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	rows, err := r.db.Executor.Query(ctx, `
		SELECT
			al.id, al.project_id, al.user_id, al.action, al.entity_type, al.entity_id, al.entity_name, al.changes, al.metadata, al.created_at,
			u.id, u.email, u.name, u.avatar_url
		FROM audit_logs al
		LEFT JOIN users u ON al.user_id = u.id
		WHERE (al.entity_type = 'flag' AND al.entity_id = $1)
		   OR (al.metadata->>'flagId' = $1::text)
		ORDER BY al.created_at DESC
		LIMIT $2
	`, flagID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanAuditLogs(rows)
}

func (r *AuditLogRepository) ListByProject(ctx context.Context, projectID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	rows, err := r.db.Executor.Query(ctx, `
		SELECT
			al.id, al.project_id, al.user_id, al.action, al.entity_type, al.entity_id, al.entity_name, al.changes, al.metadata, al.created_at,
			u.id, u.email, u.name, u.avatar_url
		FROM audit_logs al
		LEFT JOIN users u ON al.user_id = u.id
		WHERE al.project_id = $1
		ORDER BY al.created_at DESC
		LIMIT $2
	`, projectID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanAuditLogs(rows)
}

func (r *AuditLogRepository) ListRecent(ctx context.Context, limit int) ([]domain.AuditLog, error) {
	rows, err := r.db.Executor.Query(ctx, `
		SELECT
			al.id, al.project_id, al.user_id, al.action, al.entity_type, al.entity_id, al.entity_name, al.changes, al.metadata, al.created_at,
			u.id, u.email, u.name, u.avatar_url
		FROM audit_logs al
		LEFT JOIN users u ON al.user_id = u.id
		ORDER BY al.created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanAuditLogs(rows)
}

func (r *AuditLogRepository) scanAuditLogs(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}) ([]domain.AuditLog, error) {
	var audits []domain.AuditLog
	for rows.Next() {
		var audit domain.AuditLog
		var userID, userEmail, userName, userAvatar *string

		if err := rows.Scan(
			&audit.ID,
			&audit.ProjectID,
			&audit.UserID,
			&audit.Action,
			&audit.EntityType,
			&audit.EntityID,
			&audit.EntityName,
			&audit.Changes,
			&audit.Metadata,
			&audit.CreatedAt,
			&userID,
			&userEmail,
			&userName,
			&userAvatar,
		); err != nil {
			return nil, err
		}

		if userID != nil && userEmail != nil {
			id, _ := uuid.Parse(*userID)
			audit.User = &domain.User{
				ID:        id,
				Email:     *userEmail,
				Name:      stringValue(userName),
				AvatarURL: stringValue(userAvatar),
			}
		}

		audits = append(audits, audit)
	}

	return audits, rows.Err()
}

func stringValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
