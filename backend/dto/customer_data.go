package dto

type CustomerData struct {
	CustomerName string    `json:"customerName"`
	CustomerPK   string    `json:"customerPK"`
	CreatedAt    Timestamp `json:"createdAt"`
	UpdatedAt    Timestamp `json:"updatedAt"`
}

type CreateCustomerRequest struct {
	CustomerName string `json:"customerName" validate:"required,max=255"`
}

type UpdateCustomerRequest struct {
	CustomerPK   string `json:"-"`
	CustomerName string `json:"customerName" validate:"required,max=255"`
}
