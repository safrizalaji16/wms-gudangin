package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

type Warehouse struct {
	WarehousePK   string       `db:"whs_pk"`
	WarehouseName string       `db:"whs_name"`
	CreatedAt     sql.NullTime `db:"created_at"`
	UpdatedAt     sql.NullTime `db:"updated_at"`
}

type WarehouseRepository interface {
	GetAll(ctx context.Context, filter dto.ListRequest) ([]Warehouse, int, error)
	GetByID(ctx context.Context, id string) (Warehouse, error)
	Create(ctx context.Context, tx Transaction, warehouse *Warehouse) error
	Update(ctx context.Context, tx Transaction, warehouse *Warehouse) error
	Delete(ctx context.Context, tx Transaction, id string) error
}

type WarehouseService interface {
	Index(ctx context.Context, filter dto.ListRequest) ([]dto.WarehouseData, dto.PaginationMeta, error)
	Create(ctx context.Context, auth AuthUser, req dto.CreateWarehouseRequest) (dto.WarehouseData, error)
	Update(ctx context.Context, auth AuthUser, req dto.UpdateWarehouseRequest) error
	Delete(ctx context.Context, auth AuthUser, id string) error
	Show(ctx context.Context, id string) (dto.WarehouseData, error)
}
