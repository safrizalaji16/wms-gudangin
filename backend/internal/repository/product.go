package repository

import (
	"backend/domain"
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

func (p productRepository) GetAll(ctx context.Context) (result []domain.Product, err error) {
	dataset := p.db.From("products")
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (p productRepository) GetByID(ctx context.Context, id string) (result domain.Product, err error) {
	dataset := p.db.From("products").Where(goqu.C("product_pk").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (p productRepository) Create(ctx context.Context, product *domain.Product) error {
	executor := p.db.Insert("products").Rows(product).Executor()
	_, err := executor.ExecContext(ctx)
	return err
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
