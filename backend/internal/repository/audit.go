package repository

import (
	"backend/domain"
	"context"
	"database/sql"
)

type auditRepository struct {
	con *sql.DB
}

func NewAudit(con *sql.DB) domain.AuditRepository {
	return &auditRepository{con: con}
}

func (r auditRepository) Create(ctx context.Context, tx domain.Transaction, log domain.AuditLog) error {
	query := `INSERT INTO audit_logs
	 (audit_pk, user_id, action, entity_type, entity_id, description, created_at)
	 VALUES ($1, $2, $3, $4, $5, $6, $7)`
	args := []any{
		log.AuditPK,
		nullStringValue(log.UserID),
		log.Action,
		log.EntityType,
		nullStringValue(log.EntityID),
		log.Description,
		log.CreatedAt.Time,
	}

	if tx == nil {
		_, err := r.con.ExecContext(ctx, query, args...)
		return err
	}

	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return err
	}
	_, err = sqlTx.ExecContext(ctx, query, args...)
	return err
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
