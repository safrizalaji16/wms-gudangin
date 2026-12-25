package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

type Product struct {
	ProductPK   string       `db:"product_pk"`
	SKU         string       `db:"sku"`
	ProductName string       `db:"product_name"`
	PcsPerDus   int          `db:"pcs_per_dus"`
	MinStockPcs int          `db:"min_stock_pcs"`
	CreatedAt   sql.NullTime `db:"created_at"`
	UpdatedAt   sql.NullTime `db:"updated_at"`
}

type ProductRepository interface {
	GetAll(ctx context.Context, filter dto.ListRequest) ([]Product, int, error)
	GetByID(ctx context.Context, id string) (Product, error)
	GetByIDs(ctx context.Context, ids []string) ([]Product, error)
	GetBySKU(ctx context.Context, sku string) (Product, error)
	Create(ctx context.Context, tx Transaction, product *Product) error
	Update(ctx context.Context, tx Transaction, product *Product) error
	Delete(ctx context.Context, tx Transaction, id string) error
}

type ProductService interface {
	Index(ctx context.Context, filter dto.ListRequest) ([]dto.ProductData, dto.PaginationMeta, error)
	Create(ctx context.Context, auth AuthUser, req dto.CreateProductRequest) (dto.ProductData, error)
	Update(ctx context.Context, auth AuthUser, req dto.UpdateProductRequest) error
	Delete(ctx context.Context, auth AuthUser, id string) error
	Show(ctx context.Context, id string) (dto.ProductData, error)
}
