package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type productService struct {
	productRepository domain.ProductRepository
	transactions      domain.TransactionManager
	auditService      domain.AuditService
}

func NewProduct(productRepository domain.ProductRepository, transactions domain.TransactionManager, auditService domain.AuditService) domain.ProductService {
	return &productService{productRepository: productRepository, transactions: transactions, auditService: auditService}
}

func (s productService) Index(ctx context.Context, filter dto.ListRequest) ([]dto.ProductData, dto.PaginationMeta, error) {
	products, total, err := s.productRepository.GetAll(ctx, filter)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	items := make([]dto.ProductData, 0, len(products))
	for _, product := range products {
		items = append(items, mapProduct(product))
	}
	return items, dto.PaginationMeta{Page: filter.Page, Limit: filter.Limit, Total: total}, nil
}

func (s productService) Show(ctx context.Context, id string) (dto.ProductData, error) {
	product, err := s.find(ctx, id)
	if err != nil {
		return dto.ProductData{}, err
	}
	return mapProduct(product), nil
}

func (s productService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateProductRequest) (dto.ProductData, error) {
	now := sql.NullTime{Valid: true, Time: time.Now()}
	product := domain.Product{ProductPK: uuid.NewString(), PcsPerDus: 1, CreatedAt: now, UpdatedAt: now}
	if err := s.applyChanges(ctx, &product, req.SKU, req.ProductName, req.PcsPerDus, req.MinStockPcs); err != nil {
		return dto.ProductData{}, err
	}

	err := inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.productRepository.Create(ctx, tx, &product); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditCreate, "product", product.ProductPK, "Membuat produk "+productLabel(product.SKU, product.ProductName))
	})
	if err != nil {
		return dto.ProductData{}, err
	}
	return mapProduct(product), nil
}

func (s productService) Update(ctx context.Context, auth domain.AuthUser, req dto.UpdateProductRequest) error {
	product, err := s.find(ctx, req.ProductPK)
	if err != nil {
		return err
	}
	if err := s.applyChanges(ctx, &product, req.SKU, req.ProductName, req.PcsPerDus, req.MinStockPcs); err != nil {
		return err
	}

	product.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}
	return inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.productRepository.Update(ctx, tx, &product); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditUpdate, "product", product.ProductPK, "Mengubah produk "+productLabel(product.SKU, product.ProductName))
	})
}

func (s productService) Delete(ctx context.Context, auth domain.AuthUser, id string) error {
	product, err := s.find(ctx, id)
	if err != nil {
		return err
	}
	return inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.productRepository.Delete(ctx, tx, id); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditDelete, "product", product.ProductPK, "Menghapus produk "+productLabel(product.SKU, product.ProductName))
	})
}

func (s productService) find(ctx context.Context, id string) (domain.Product, error) {
	product, err := s.productRepository.GetByID(ctx, id)
	if err != nil {
		return domain.Product{}, err
	}
	if product.ProductPK == "" {
		return domain.Product{}, util.NotFound("Produk tidak ditemukan")
	}
	return product, nil
}

// applyChanges validates the editable fields and copies them to product. A zero
// pcsPerDus keeps the current conversion.
func (s productService) applyChanges(ctx context.Context, product *domain.Product, sku string, name string, pcsPerDus int, minStockPcs int) error {
	sku, err := requireText(sku, "SKU produk")
	if err != nil {
		return err
	}
	name, err = requireText(name, "Nama produk")
	if err != nil {
		return err
	}
	if pcsPerDus < 0 {
		return util.Invalid("Isi pcs per dus harus lebih dari nol")
	}
	if minStockPcs < 0 {
		return util.Invalid("Stok minimum tidak boleh negatif")
	}
	existing, err := s.productRepository.GetBySKU(ctx, sku)
	if err != nil {
		return err
	}
	if existing.ProductPK != "" && existing.ProductPK != product.ProductPK {
		return util.Conflict("SKU produk sudah dipakai")
	}

	product.SKU = sku
	product.ProductName = name
	product.MinStockPcs = minStockPcs
	if pcsPerDus > 0 {
		product.PcsPerDus = pcsPerDus
	}
	return nil
}

func mapProduct(product domain.Product) dto.ProductData {
	return dto.ProductData{
		ProductPK:   product.ProductPK,
		SKU:         product.SKU,
		ProductName: product.ProductName,
		PcsPerDus:   product.PcsPerDus,
		MinStockPcs: product.MinStockPcs,
		CreatedAt:   dto.Timestamp(product.CreatedAt),
		UpdatedAt:   dto.Timestamp(product.UpdatedAt),
	}
}
