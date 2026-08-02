package service

import (
	"backend/domain"
	"context"
)

type auditService struct {
	repo domain.AuditRepository
}

func NewAudit(repo domain.AuditRepository) domain.AuditService {
	return &auditService{repo: repo}
}

func (s auditService) Log(ctx context.Context, tx domain.Transaction, user domain.AuthUser, action string, entityType string, entityID string, description string) error {
	return s.repo.Create(ctx, tx, auditLog(user, action, entityType, entityID, description))
}
