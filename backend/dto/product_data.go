package dto

import "database/sql"

type ProductData struct {
	ProductName string       `json:"productName"`
	ProductPK   string       `json:"productPK"`
	SKU         string       `json:"sku"`
	PcsPerDus   int          `json:"pcsPerDus"`
	CreatedAt   sql.NullTime `json:"createdAt"`
	UpdatedAt   sql.NullTime `json:"updatedAt"`
}

type CreateProductRequest struct {
	SKU         string `json:"sku" validate:"required"`
	ProductName string `json:"productName" validate:"required"`
	PcsPerDus   int    `json:"pcsPerDus"`
}

type UpdateProductRequest struct {
	ProductPK   string `json:"-"`
	SKU         string `json:"sku" validate:"required"`
	ProductName string `json:"productName" validate:"required"`
	PcsPerDus   int    `json:"pcsPerDus"`
}
