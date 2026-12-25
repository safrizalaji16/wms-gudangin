package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

const (
	AuditCreate = "CREATE"
	AuditUpdate = "UPDATE"
	AuditDelete = "DELETE"
	AuditStock  = "STOCK_CHANGE"
	AuditCancel = "CANCEL"
)

type AuditLog struct {
	AuditPK     string         `db:"audit_pk"`
	UserID      sql.NullString `db:"user_id"`
	UserName    sql.NullString `db:"user_name"`
	UserEmail   sql.NullString `db:"user_email"`
	Action      string         `db:"action"`
	EntityType  string         `db:"entity_type"`
	EntityID    sql.NullString `db:"entity_id"`
	Description string         `db:"description"`
	CreatedAt   sql.NullTime   `db:"created_at"`
}

type AuditRepository interface {
	Create(ctx context.Context, tx Transaction, log AuditLog) error
	GetAll(ctx context.Context, filter dto.AuditLogFilter) ([]AuditLog, int, error)
}

// AuditService records changes. Log always writes in the caller's transaction,
// so a change and its audit entry are saved together or not at all.
type AuditService interface {
	Log(ctx context.Context, tx Transaction, user AuthUser, action string, entityType string, entityID string, description string) error
}

type AuditTrailService interface {
	Index(ctx context.Context, filter dto.AuditLogFilter) (dto.PaginatedResponse[dto.AuditLogData], error)
}
