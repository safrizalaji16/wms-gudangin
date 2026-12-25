package service

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type auditService struct {
	repo domain.AuditRepository
}

func NewAudit(repo domain.AuditRepository) domain.AuditService {
	return &auditService{repo: repo}
}

func (s auditService) Log(ctx context.Context, tx domain.Transaction, user domain.AuthUser, action string, entityType string, entityID string, description string) error {
	return s.repo.Create(ctx, tx, domain.AuditLog{
		AuditPK:     uuid.NewString(),
		UserID:      nullableString(user.UserID),
		Action:      action,
		EntityType:  entityType,
		EntityID:    nullableString(entityID),
		Description: description,
		CreatedAt:   sql.NullTime{Valid: true, Time: time.Now()},
	})
}

type auditTrailService struct {
	repo domain.AuditRepository
}

func NewAuditTrail(repo domain.AuditRepository) domain.AuditTrailService {
	return &auditTrailService{repo: repo}
}

func (s auditTrailService) Index(ctx context.Context, filter dto.AuditLogFilter) (dto.PaginatedResponse[dto.AuditLogData], error) {
	if err := validateDateRange(filter.StartDate, filter.EndDate); err != nil {
		return dto.PaginatedResponse[dto.AuditLogData]{}, err
	}
	logs, total, err := s.repo.GetAll(ctx, filter)
	if err != nil {
		return dto.PaginatedResponse[dto.AuditLogData]{}, err
	}
	items := make([]dto.AuditLogData, 0, len(logs))
	for _, log := range logs {
		items = append(items, dto.AuditLogData{
			AuditID:     log.AuditPK,
			UserID:      log.UserID.String,
			UserName:    log.UserName.String,
			UserEmail:   log.UserEmail.String,
			Action:      log.Action,
			EntityType:  log.EntityType,
			EntityID:    log.EntityID.String,
			Description: log.Description,
			CreatedAt:   dto.Timestamp(log.CreatedAt),
		})
	}
	return dto.NewPaginatedResponse(items, filter.Page, filter.Limit, total), nil
}

func nullableString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}
