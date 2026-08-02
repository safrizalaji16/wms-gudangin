package dto

type CancelTransactionRequest struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}
