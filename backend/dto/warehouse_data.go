package dto

type WarehouseData struct {
	WarehouseName string    `json:"warehouseName"`
	WarehousePK   string    `json:"warehousePK"`
	CreatedAt     Timestamp `json:"createdAt"`
	UpdatedAt     Timestamp `json:"updatedAt"`
}

type CreateWarehouseRequest struct {
	WarehouseName string `json:"warehouseName" validate:"required,max=255"`
}

type UpdateWarehouseRequest struct {
	WarehousePK   string `json:"-"`
	WarehouseName string `json:"warehouseName" validate:"required,max=255"`
}
