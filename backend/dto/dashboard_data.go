package dto

type DashboardData struct {
	Totals         DashboardTotals      `json:"totals"`
	LowStock       []LowStockData       `json:"lowStock"`
	Movement       []StockMovementData  `json:"movement"`
	RecentInbound  []InboundHeaderData  `json:"recentInbound"`
	RecentOutbound []OutboundHeaderData `json:"recentOutbound"`
	MovementDays   int                  `json:"movementDays"`
}

type DashboardTotals struct {
	Products   int `db:"products" json:"products"`
	Warehouses int `db:"warehouses" json:"warehouses"`
	Suppliers  int `db:"suppliers" json:"suppliers"`
	Customers  int `db:"customers" json:"customers"`
	StockPcs   int `db:"stock_pcs" json:"stockPcs"`
	LowStock   int `db:"low_stock" json:"lowStock"`
	EmptyStock int `db:"empty_stock" json:"emptyStock"`
}

type LowStockData struct {
	ProductID   string `db:"product_id" json:"productId"`
	ProductSKU  string `db:"product_sku" json:"productSku"`
	ProductName string `db:"product_name" json:"productName"`
	TotalPcs    int    `db:"total_pcs" json:"totalPcs"`
	MinStockPcs int    `db:"min_stock_pcs" json:"minStockPcs"`
}

// StockMovementData sums every mutation of one day, including cancellations and
// corrections, split by direction.
type StockMovementData struct {
	Date   string `db:"movement_date" json:"date"`
	InPcs  int    `db:"in_pcs" json:"inPcs"`
	OutPcs int    `db:"out_pcs" json:"outPcs"`
}
