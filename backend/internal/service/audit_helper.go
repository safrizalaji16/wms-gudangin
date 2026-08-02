package service

import (
	"backend/domain"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

func auditLog(user domain.AuthUser, action string, entityType string, entityID string, description string) domain.AuditLog {
	return domain.AuditLog{
		AuditPK:     uuid.NewString(),
		UserID:      nullableString(user.UserID),
		Action:      action,
		EntityType:  entityType,
		EntityID:    nullableString(entityID),
		Description: description,
		CreatedAt:   sql.NullTime{Valid: true, Time: time.Now()},
	}
}

func nullableString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}
