package dto

type CancelTransactionRequest struct {
	ID     string `json:"-"`
	Reason string `json:"reason" validate:"required,max=500"`
}
