package dto

import "database/sql"

type CustomerData struct {
	CustomerName string       `json:"customerName"`
	CustomerPK   string       `json:"customerPK"`
	CreatedAt    sql.NullTime `json:"createdAt"`
	UpdatedAt    sql.NullTime `json:"updatedAt"`
}

type CreateCustomerRequest struct {
	CustomerName string `json:"customerName" validate:"required"`
}

type UpdateCustomerRequest struct {
	CustomerPK   string `json:"-"`
	CustomerName string `json:"customerName" validate:"required"`
}
