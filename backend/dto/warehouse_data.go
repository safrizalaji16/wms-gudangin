package dto

import "database/sql"

type WarehouseData struct {
	WarehouseName string       `json:"warehouseName"`
	WarehousePK   string       `json:"warehousePK"`
	CreatedAt     sql.NullTime `json:"createdAt"`
	UpdatedAt     sql.NullTime `json:"updatedAt"`
}

type CreateWarehouseRequest struct {
	WarehouseName string `json:"warehouseName" validate:"required"`
}

type UpdateWarehouseRequest struct {
	WarehousePK   string `json:"-"`
	WarehouseName string `json:"warehouseName" validate:"required"`
}
