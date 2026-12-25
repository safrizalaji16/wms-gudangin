package dto

type ProductData struct {
	ProductName string    `json:"productName"`
	ProductPK   string    `json:"productPK"`
	SKU         string    `json:"sku"`
	PcsPerDus   int       `json:"pcsPerDus"`
	MinStockPcs int       `json:"minStockPcs"`
	CreatedAt   Timestamp `json:"createdAt"`
	UpdatedAt   Timestamp `json:"updatedAt"`
}

type CreateProductRequest struct {
	SKU         string `json:"sku" validate:"required,max=100"`
	ProductName string `json:"productName" validate:"required,max=255"`
	PcsPerDus   int    `json:"pcsPerDus" validate:"min=0,max=100000"`
	MinStockPcs int    `json:"minStockPcs" validate:"min=0"`
}

type UpdateProductRequest struct {
	ProductPK   string `json:"-"`
	SKU         string `json:"sku" validate:"required,max=100"`
	ProductName string `json:"productName" validate:"required,max=255"`
	PcsPerDus   int    `json:"pcsPerDus" validate:"min=0,max=100000"`
	MinStockPcs int    `json:"minStockPcs" validate:"min=0"`
}
