package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type warehouseRepository struct {
	db *goqu.Database
}

func NewWarehouse(con *sql.DB) domain.WarehouseRepository {
	return &warehouseRepository{db: goqu.New(goquDialect, con)}
}

var warehouseSortColumns = map[string]string{
	"warehouseName": "whs_name",
	"updatedAt":     "updated_at",
}

func (r warehouseRepository) GetAll(ctx context.Context, filter dto.ListRequest) ([]domain.Warehouse, int, error) {
	dataset := r.db.From("warehouses")
	if filter.Search != "" {
		dataset = dataset.Where(matchesAny(filter.Search, "whs_name"))
	}

	total, err := countRows(ctx, dataset)
	if err != nil {
		return nil, 0, err
	}

	dataset = sortRows(dataset, filter, warehouseSortColumns, goqu.I("whs_name").Asc(), "whs_pk")
	var result []domain.Warehouse
	err = paginate(dataset, filter.Page, filter.Limit).ScanStructsContext(ctx, &result)
	return result, total, translateError(err)
}

func (r warehouseRepository) GetByID(ctx context.Context, id string) (domain.Warehouse, error) {
	var result domain.Warehouse
	_, err := r.db.From("warehouses").Where(goqu.C("whs_pk").Eq(id)).ScanStructContext(ctx, &result)
	return result, translateError(err)
}

func (r warehouseRepository) Create(ctx context.Context, tx domain.Transaction, warehouse *domain.Warehouse) error {
	db, err := goquTransaction(tx)
	if err != nil {
		return err
	}
	_, err = db.Insert("warehouses").Rows(warehouse).Executor().ExecContext(ctx)
	return translateError(err)
}

func (r warehouseRepository) Update(ctx context.Context, tx domain.Transaction, warehouse *domain.Warehouse) error {
	db, err := goquTransaction(tx)
	if err != nil {
		return err
	}
	_, err = db.Update("warehouses").Set(warehouse).Where(goqu.C("whs_pk").Eq(warehouse.WarehousePK)).Executor().ExecContext(ctx)
	return translateError(err)
}

func (r warehouseRepository) Delete(ctx context.Context, tx domain.Transaction, id string) error {
	db, err := goquTransaction(tx)
	if err != nil {
		return err
	}
	_, err = db.Delete("warehouses").Where(goqu.C("whs_pk").Eq(id)).Executor().ExecContext(ctx)
	return translateError(err)
}
