package dto

import "database/sql"

type ProductData struct {
	ProductName string       `json:"productName"`
	ProductPK   string       `json:"productPK"`
	CreatedAt   sql.NullTime `json:"createdAt"`
	UpdatedAt   sql.NullTime `json:"updatedAt"`
}

type CreateProductRequest struct {
	ProductName string `json:"productName" validate:"required"`
}

type UpdateProductRequest struct {
	ProductPK   string `json:"-"`
	ProductName string `json:"productName" validate:"required"`
}
