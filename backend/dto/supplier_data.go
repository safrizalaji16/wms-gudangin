package dto

type SupplierData struct {
	SupplierName string    `json:"supplierName"`
	SupplierPK   string    `json:"supplierPK"`
	CreatedAt    Timestamp `json:"createdAt"`
	UpdatedAt    Timestamp `json:"updatedAt"`
}

type CreateSupplierRequest struct {
	SupplierName string `json:"supplierName" validate:"required,max=255"`
}

type UpdateSupplierRequest struct {
	SupplierPK   string `json:"-"`
	SupplierName string `json:"supplierName" validate:"required,max=255"`
}
