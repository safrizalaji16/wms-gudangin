package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

type Product struct {
	ProductPK   string       `db:"product_pk"`
	ProductName string       `db:"product_name"`
	CreatedAt   sql.NullTime `db:"created_at"`
	UpdatedAt   sql.NullTime `db:"updated_at"`
}

type ProductRepository interface {
	GetAll(ctx context.Context) ([]Product, error)
	GetByID(ctx context.Context, id string) (Product, error)
	Create(ctx context.Context, product *Product) (Product, error)
	Update(ctx context.Context, product *Product) error
	Delete(ctx context.Context, id string) error
}

type ProductService interface {
	Index(ctx context.Context) ([]dto.ProductData, error)
	Create(ctx context.Context, req dto.CreateProductRequest) (dto.ProductData, error)
	Update(ctx context.Context, req dto.UpdateProductRequest) error
	Delete(ctx context.Context, id string) error
	Show(ctx context.Context, id string) (dto.ProductData, error)
}
