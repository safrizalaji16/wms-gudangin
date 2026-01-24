package repository

import (
	"backend/domain"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type supplierRepository struct {
	db *goqu.Database
}

func NewSupplier(con *sql.DB) domain.SupplierRepository {
	return &supplierRepository{
		db: goqu.New("default", con),
	}
}

func (s supplierRepository) GetAll(ctx context.Context) (result []domain.Supplier, err error) {
	dataset := s.db.From("suppliers")
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (s supplierRepository) GetByID(ctx context.Context, id string) (result domain.Supplier, err error) {
	dataset := s.db.From("suppliers").Where(goqu.C("supplier_pk").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (s supplierRepository) Create(ctx context.Context, supplier *domain.Supplier) error {
	executor := s.db.Insert("suppliers").Rows(supplier).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (s supplierRepository) Update(ctx context.Context, supplier *domain.Supplier) error {
	exceutor := s.db.Update("suppliers").Set(supplier).Where(goqu.C("supplier_pk").Eq(supplier.SupplierPK)).Executor()
	_, err := exceutor.ExecContext(ctx)
	return err
}

func (s supplierRepository) Delete(ctx context.Context, id string) error {
	executor := s.db.Delete("suppliers").Where(goqu.C("supplier_pk").Eq(id)).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}
