package repository

import (
	"backend/domain"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type outboundRepository struct {
	db *goqu.Database
}

func NewOutbound(con *sql.DB) domain.OutboundRepository {
	return &outboundRepository{
		db: goqu.New("default", con),
	}
}

// ======================================
// HEADER
// ======================================

func (r outboundRepository) GetAllHeader(ctx context.Context) (result []domain.OutboundHeader, err error) {
	dataset := r.db.From("outbound_headers")
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (r outboundRepository) GetHeaderByID(ctx context.Context, id string) (result domain.OutboundHeader, err error) {
	dataset := r.db.From("outbound_headers").Where(goqu.C("trx_out_pk").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (r outboundRepository) CreateHeader(ctx context.Context, header *domain.OutboundHeader) error {
	executor := r.db.Insert("outbound_headers").Rows(header).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (r outboundRepository) DeleteHeader(ctx context.Context, id string) error {
	executor := r.db.Delete("outbound_headers").Where(goqu.C("trx_out_pk").Eq(id)).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

// ======================================
// DETAIL
// ======================================

func (r outboundRepository) GetDetailsByHeaderID(ctx context.Context, headerID string) (result []domain.OutboundDetail, err error) {
	dataset := r.db.From("outbound_details").Where(goqu.C("trx_out_idf").Eq(headerID))
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (r outboundRepository) CreateDetail(ctx context.Context, detail *domain.OutboundDetail) error {
	executor := r.db.Insert("outbound_details").Rows(detail).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (r outboundRepository) DeleteDetail(ctx context.Context, id string) error {
	executor := r.db.Delete("outbound_details").Where(goqu.C("trx_out_d_pk").Eq(id)).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}
