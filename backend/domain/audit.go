package domain

import (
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
	Action      string         `db:"action"`
	EntityType  string         `db:"entity_type"`
	EntityID    sql.NullString `db:"entity_id"`
	Description string         `db:"description"`
	CreatedAt   sql.NullTime   `db:"created_at"`
}

type AuditRepository interface {
	Create(ctx context.Context, tx Transaction, log AuditLog) error
}

type AuditService interface {
	Log(ctx context.Context, tx Transaction, user AuthUser, action string, entityType string, entityID string, description string) error
}
