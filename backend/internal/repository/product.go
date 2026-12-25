package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type productRepository struct {
	db *goqu.Database
}

func NewProduct(con *sql.DB) domain.ProductRepository {
	return &productRepository{db: goqu.New(goquDialect, con)}
}

var productSortColumns = map[string]string{
	"sku":         "sku",
	"productName": "product_name",
	"pcsPerDus":   "pcs_per_dus",
	"minStockPcs": "min_stock_pcs",
	"updatedAt":   "updated_at",
}

func (r productRepository) GetAll(ctx context.Context, filter dto.ListRequest) ([]domain.Product, int, error) {
	dataset := r.db.From("products")
	if filter.Search != "" {
		dataset = dataset.Where(matchesAny(filter.Search, "product_name", "sku"))
	}

	total, err := countRows(ctx, dataset)
	if err != nil {
		return nil, 0, err
	}

	dataset = sortRows(dataset, filter, productSortColumns, goqu.I("product_name").Asc(), "product_pk")
	var result []domain.Product
	err = paginate(dataset, filter.Page, filter.Limit).ScanStructsContext(ctx, &result)
	return result, total, translateError(err)
}

func (r productRepository) GetByID(ctx context.Context, id string) (domain.Product, error) {
	var result domain.Product
	_, err := r.db.From("products").Where(goqu.C("product_pk").Eq(id)).ScanStructContext(ctx, &result)
	return result, translateError(err)
}

func (r productRepository) GetByIDs(ctx context.Context, ids []string) ([]domain.Product, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var result []domain.Product
	err := r.db.From("products").Where(goqu.C("product_pk").In(ids)).ScanStructsContext(ctx, &result)
	return result, translateError(err)
}

func (r productRepository) GetBySKU(ctx context.Context, sku string) (domain.Product, error) {
	var result domain.Product
	_, err := r.db.From("products").Where(goqu.C("sku").Eq(sku)).ScanStructContext(ctx, &result)
	return result, translateError(err)
}

func (r productRepository) Create(ctx context.Context, tx domain.Transaction, product *domain.Product) error {
	db, err := goquTransaction(tx)
	if err != nil {
		return err
	}
	_, err = db.Insert("products").Rows(product).Executor().ExecContext(ctx)
	return translateError(err)
}

func (r productRepository) Update(ctx context.Context, tx domain.Transaction, product *domain.Product) error {
	db, err := goquTransaction(tx)
	if err != nil {
		return err
	}
	_, err = db.Update("products").Set(product).Where(goqu.C("product_pk").Eq(product.ProductPK)).Executor().ExecContext(ctx)
	return translateError(err)
}

func (r productRepository) Delete(ctx context.Context, tx domain.Transaction, id string) error {
	db, err := goquTransaction(tx)
	if err != nil {
		return err
	}
	_, err = db.Delete("products").Where(goqu.C("product_pk").Eq(id)).Executor().ExecContext(ctx)
	return translateError(err)
}
