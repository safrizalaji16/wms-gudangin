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
	return &productRepository{
		db: goqu.New("default", con),
	}
}

func (p productRepository) GetAll(ctx context.Context, filter dto.ListRequest) ([]domain.Product, int, error) {
	dataset := p.db.From("products").Order(goqu.C("product_name").Asc())
	countDataset := p.db.From("products")

	if filter.Search != "" {
		condition := goqu.Or(
			goqu.C("product_name").ILike("%"+filter.Search+"%"),
			goqu.C("sku").ILike("%"+filter.Search+"%"),
		)
		dataset = dataset.Where(condition)
		countDataset = countDataset.Where(condition)
	}

	var total int
	_, err := countDataset.Select(goqu.COUNT("*")).Executor().ScanValContext(ctx, &total)
	if err != nil {
		return nil, 0, err
	}

	if filter.HasPagination() {
		offset := uint((filter.Page - 1) * filter.Limit)
		dataset = dataset.Limit(uint(filter.Limit)).Offset(offset)
	}

	var result []domain.Product
	err = dataset.ScanStructsContext(ctx, &result)
	return result, total, err
}

func (p productRepository) GetByID(ctx context.Context, id string) (result domain.Product, err error) {
	dataset := p.db.From("products").Where(goqu.C("product_pk").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (p productRepository) GetBySKU(ctx context.Context, sku string) (result domain.Product, err error) {
	dataset := p.db.From("products").Where(goqu.C("sku").Eq(sku))
	found, err := dataset.ScanStructContext(ctx, &result)
	if err != nil {
		return domain.Product{}, err
	}
	if !found {
		return domain.Product{}, nil
	}
	return result, nil
}

func (p productRepository) Create(ctx context.Context, product *domain.Product) (domain.Product, error) {
	var result domain.Product

	ds := p.db.Insert("products").
		Rows(product).
		Returning(
			goqu.C("product_pk"),
			goqu.C("sku"),
			goqu.C("product_name"),
			goqu.C("pcs_per_dus"),
			goqu.C("created_at"),
			goqu.C("updated_at"),
		)

	_, err := ds.Executor().ScanStructContext(ctx, &result)
	if err != nil {
		return domain.Product{}, err
	}

	return result, nil
}

func (p productRepository) Update(ctx context.Context, product *domain.Product) error {
	exceutor := p.db.Update("products").Set(product).Where(goqu.C("product_pk").Eq(product.ProductPK)).Executor()
	_, err := exceutor.ExecContext(ctx)
	return err
}

func (p productRepository) Delete(ctx context.Context, id string) error {
	executor := p.db.Delete("products").Where(goqu.C("product_pk").Eq(id)).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}
