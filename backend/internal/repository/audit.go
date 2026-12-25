package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type auditRepository struct {
	db *goqu.Database
}

func NewAudit(con *sql.DB) domain.AuditRepository {
	return &auditRepository{db: goqu.New(goquDialect, con)}
}

func (r auditRepository) Create(ctx context.Context, tx domain.Transaction, log domain.AuditLog) error {
	_, err := execInTransaction(ctx, tx,
		`INSERT INTO audit_logs
		 (audit_pk, user_id, action, entity_type, entity_id, description, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		log.AuditPK,
		nullStringValue(log.UserID),
		log.Action,
		log.EntityType,
		nullStringValue(log.EntityID),
		log.Description,
		log.CreatedAt.Time,
	)
	return err
}

func (r auditRepository) GetAll(ctx context.Context, filter dto.AuditLogFilter) ([]domain.AuditLog, int, error) {
	dataset := r.db.From(goqu.T("audit_logs").As("a")).
		LeftJoin(goqu.T("users").As("u"), goqu.On(goqu.I("u.user_pk").Eq(goqu.I("a.user_id")))).
		Where(createdBetween("a.created_at", filter.StartDate, filter.EndDate)...)
	if filter.Search != "" {
		dataset = dataset.Where(matchesAny(filter.Search, "a.description", "u.name", "u.email"))
	}
	if filter.Action != "" {
		dataset = dataset.Where(goqu.I("a.action").Eq(filter.Action))
	}
	if filter.EntityType != "" {
		dataset = dataset.Where(goqu.I("a.entity_type").Eq(filter.EntityType))
	}

	total, err := countRows(ctx, dataset)
	if err != nil {
		return nil, 0, err
	}

	var result []domain.AuditLog
	err = paginate(dataset, filter.Page, filter.Limit).
		Order(goqu.I("a.created_at").Desc(), goqu.I("a.audit_pk").Asc()).
		Select(
			goqu.I("a.audit_pk"),
			goqu.I("a.user_id"),
			goqu.I("u.name").As("user_name"),
			goqu.I("u.email").As("user_email"),
			goqu.I("a.action"),
			goqu.I("a.entity_type"),
			goqu.I("a.entity_id"),
			goqu.I("a.description"),
			goqu.I("a.created_at"),
		).
		ScanStructsContext(ctx, &result)
	return result, total, translateError(err)
}

func nullStringValue(value sql.NullString) any {
	if !value.Valid {
		return nil
	}
	return value.String
}

func nullTimeValue(value sql.NullTime) any {
	if !value.Valid {
		return nil
	}
	return value.Time
}
