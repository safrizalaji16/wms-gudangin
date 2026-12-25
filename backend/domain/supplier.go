package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

type Supplier struct {
	SupplierPK   string       `db:"supplier_pk"`
	SupplierName string       `db:"supplier_name"`
	CreatedAt    sql.NullTime `db:"created_at"`
	UpdatedAt    sql.NullTime `db:"updated_at"`
}

type SupplierRepository interface {
	GetAll(ctx context.Context, filter dto.ListRequest) ([]Supplier, int, error)
	GetByID(ctx context.Context, id string) (Supplier, error)
	Create(ctx context.Context, tx Transaction, supplier *Supplier) error
	Update(ctx context.Context, tx Transaction, supplier *Supplier) error
	Delete(ctx context.Context, tx Transaction, id string) error
}

type SupplierService interface {
	Index(ctx context.Context, filter dto.ListRequest) ([]dto.SupplierData, dto.PaginationMeta, error)
	Create(ctx context.Context, auth AuthUser, req dto.CreateSupplierRequest) (dto.SupplierData, error)
	Update(ctx context.Context, auth AuthUser, req dto.UpdateSupplierRequest) error
	Delete(ctx context.Context, auth AuthUser, id string) error
	Show(ctx context.Context, id string) (dto.SupplierData, error)
}
