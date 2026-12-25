package dto

const (
	SortAscending  = "asc"
	SortDescending = "desc"
)

type ListRequest struct {
	Search  string
	Page    int
	Limit   int
	SortBy  string
	SortDir string
}

type TransactionFilter struct {
	ListRequest
	WarehouseID string
	Status      string
	StartDate   string
	EndDate     string
}

type HistoryFilter struct {
	Page        int
	Limit       int
	Search      string
	WarehouseID string
	StartDate   string
	EndDate     string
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

func (r ListRequest) HasPagination() bool {
	return r.Page > 0 && r.Limit > 0
}

func NewPaginatedResponse[T any](items []T, page int, limit int, total int) PaginatedResponse[T] {
	totalPages := 0
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}
	if items == nil {
		items = []T{}
	}
	return PaginatedResponse[T]{
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
		Items:      items,
	}
}
