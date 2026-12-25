package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type supplierRepository struct {
	db *goqu.Database
}

func NewSupplier(con *sql.DB) domain.SupplierRepository {
	return &supplierRepository{db: goqu.New(goquDialect, con)}
}

var supplierSortColumns = map[string]string{
	"supplierName": "supplier_name",
	"updatedAt":    "updated_at",
}

func (r supplierRepository) GetAll(ctx context.Context, filter dto.ListRequest) ([]domain.Supplier, int, error) {
	dataset := r.db.From("suppliers")
	if filter.Search != "" {
		dataset = dataset.Where(matchesAny(filter.Search, "supplier_name"))
	}

	total, err := countRows(ctx, dataset)
	if err != nil {
		return nil, 0, err
	}

	dataset = sortRows(dataset, filter, supplierSortColumns, goqu.I("supplier_name").Asc(), "supplier_pk")
	var result []domain.Supplier
	err = paginate(dataset, filter.Page, filter.Limit).ScanStructsContext(ctx, &result)
	return result, total, translateError(err)
}

func (r supplierRepository) GetByID(ctx context.Context, id string) (domain.Supplier, error) {
	var result domain.Supplier
	_, err := r.db.From("suppliers").Where(goqu.C("supplier_pk").Eq(id)).ScanStructContext(ctx, &result)
	return result, translateError(err)
}

func (r supplierRepository) Create(ctx context.Context, tx domain.Transaction, supplier *domain.Supplier) error {
	db, err := goquTransaction(tx)
	if err != nil {
		return err
	}
	_, err = db.Insert("suppliers").Rows(supplier).Executor().ExecContext(ctx)
	return translateError(err)
}

func (r supplierRepository) Update(ctx context.Context, tx domain.Transaction, supplier *domain.Supplier) error {
	db, err := goquTransaction(tx)
	if err != nil {
		return err
	}
	_, err = db.Update("suppliers").Set(supplier).Where(goqu.C("supplier_pk").Eq(supplier.SupplierPK)).Executor().ExecContext(ctx)
	return translateError(err)
}

func (r supplierRepository) Delete(ctx context.Context, tx domain.Transaction, id string) error {
	db, err := goquTransaction(tx)
	if err != nil {
		return err
	}
	_, err = db.Delete("suppliers").Where(goqu.C("supplier_pk").Eq(id)).Executor().ExecContext(ctx)
	return translateError(err)
}
