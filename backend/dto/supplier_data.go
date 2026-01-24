package dto

import "database/sql"

type SupplierData struct {
	SupplierName string       `json:"supplierName"`
	SupplierPK   string       `json:"supplierPK"`
	CreatedAt    sql.NullTime `json:"createdAt"`
	UpdatedAt    sql.NullTime `json:"updatedAt"`
}

type CreateSupplierRequest struct {
	SupplierName string `json:"supplierName" validate:"required"`
}

type UpdateSupplierRequest struct {
	SupplierPK   string `json:"-"`
	SupplierName string `json:"supplierName" validate:"required"`
}
