package dto

type ListRequest struct {
	Search string
	Page   int
	Limit  int
}

type PaginationMeta struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

type PaginatedResponse[T any] struct {
	Total      int `json:"total"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalPages int `json:"totalPages"`
	Items      []T `json:"items"`
}

type HistoryFilter struct {
	Page        int
	Limit       int
	WarehouseID string
	StartDate   string
	EndDate     string
}

func (r ListRequest) HasPagination() bool {
	return r.Page > 0 && r.Limit > 0
}

func NewPaginatedResponse[T any](items []T, page int, limit int, total int) PaginatedResponse[T] {
	totalPages := 0
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}
	return PaginatedResponse[T]{
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
		Items:      items,
	}
}
