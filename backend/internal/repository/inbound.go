package repository

import (
	"backend/domain"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type inboundRepository struct {
	db *goqu.Database
}

func NewInbound(con *sql.DB) domain.InboundRepository {
	return &inboundRepository{
		db: goqu.New("default", con),
	}
}

// ======================================
// HEADER
// ======================================

func (r inboundRepository) GetAllHeader(ctx context.Context) (result []domain.InboundHeader, err error) {
	dataset := r.db.From("inbound_headers")
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (r inboundRepository) GetHeaderByID(ctx context.Context, id string) (result domain.InboundHeader, err error) {
	dataset := r.db.From("inbound_headers").Where(goqu.C("trx_in_pk").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (r inboundRepository) CreateHeader(ctx context.Context, header *domain.InboundHeader) error {
	executor := r.db.Insert("inbound_headers").Rows(header).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (r inboundRepository) DeleteHeader(ctx context.Context, id string) error {
	executor := r.db.Delete("inbound_headers").Where(goqu.C("trx_in_pk").Eq(id)).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

// ======================================
// DETAIL
// ======================================

func (r inboundRepository) GetDetailsByHeaderID(ctx context.Context, headerID string) (result []domain.InboundDetail, err error) {
	dataset := r.db.From("inbound_details").Where(goqu.C("trx_in_idf").Eq(headerID))
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (r inboundRepository) CreateDetail(ctx context.Context, detail *domain.InboundDetail) error {
	executor := r.db.Insert("inbound_details").Rows(detail).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (r inboundRepository) DeleteDetail(ctx context.Context, id string) error {
	executor := r.db.Delete("inbound_details").Where(goqu.C("trx_in_d_pk").Eq(id)).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}
