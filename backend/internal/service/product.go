package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type productService struct {
	productRepository domain.ProductRepository
	auditService      domain.AuditService
}

func NewProduct(productRepository domain.ProductRepository, auditService domain.AuditService) domain.ProductService {
	return &productService{productRepository: productRepository, auditService: auditService}
}

func (p productService) Index(ctx context.Context, filter dto.ListRequest) ([]dto.ProductData, dto.PaginationMeta, error) {
	products, total, err := p.productRepository.GetAll(ctx, filter)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	var productData []dto.ProductData
	for _, product := range products {
		productData = append(productData, dto.ProductData{
			ProductName: product.ProductName,
			ProductPK:   product.ProductPK,
			SKU:         product.SKU,
			PcsPerDus:   product.PcsPerDus,
			CreatedAt:   product.CreatedAt,
			UpdatedAt:   product.UpdatedAt,
		})
	}

	return productData, dto.PaginationMeta{Page: filter.Page, Limit: filter.Limit, Total: total}, nil
}

func (p productService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateProductRequest) (dto.ProductData, error) {
	sku := strings.TrimSpace(req.SKU)
	if sku == "" {
		return dto.ProductData{}, errors.New("product sku is required")
	}
	existing, err := p.productRepository.GetBySKU(ctx, sku)
	if err != nil {
		return dto.ProductData{}, err
	}
	if existing.ProductPK != "" {
		return dto.ProductData{}, fmt.Errorf("%w: product sku already exists", util.ErrConflict)
	}

	pcsPerDus := req.PcsPerDus
	if pcsPerDus <= 0 {
		pcsPerDus = 1
	}

	product := domain.Product{
		ProductPK:   uuid.NewString(),
		SKU:         sku,
		ProductName: req.ProductName,
		PcsPerDus:   pcsPerDus,
		CreatedAt:   sql.NullTime{Valid: true, Time: time.Now()},
		UpdatedAt:   sql.NullTime{Valid: true, Time: time.Now()},
	}

	created, err := p.productRepository.Create(ctx, &product)
	if err != nil {
		if isDuplicateSKUError(err) {
			return dto.ProductData{}, fmt.Errorf("%w: product sku already exists", util.ErrConflict)
		}
		return dto.ProductData{}, err
	}
	if err := p.auditService.Log(ctx, nil, auth, domain.AuditCreate, "product", created.ProductPK, "created product "+created.SKU); err != nil {
		return dto.ProductData{}, err
	}

	return dto.ProductData{
		ProductPK:   created.ProductPK,
		SKU:         created.SKU,
		ProductName: created.ProductName,
		PcsPerDus:   created.PcsPerDus,
		CreatedAt:   created.CreatedAt,
		UpdatedAt:   created.UpdatedAt,
	}, nil
}

func (p productService) Update(ctx context.Context, auth domain.AuthUser, req dto.UpdateProductRequest) error {
	if req.ProductPK == "" {
		return errors.New("product id is required")
	}

	persisted, err := p.productRepository.GetByID(ctx, req.ProductPK)

	if err != nil {
		return err
	}

	if persisted.ProductPK == "" {
		return util.ErrNotFound
	}

	sku := strings.TrimSpace(req.SKU)
	if sku == "" {
		return errors.New("product sku is required")
	}
	existing, err := p.productRepository.GetBySKU(ctx, sku)
	if err != nil {
		return err
	}
	if existing.ProductPK != "" && existing.ProductPK != req.ProductPK {
		return fmt.Errorf("%w: product sku already exists", util.ErrConflict)
	}

	persisted.SKU = sku
	persisted.ProductName = req.ProductName
	if req.PcsPerDus > 0 {
		persisted.PcsPerDus = req.PcsPerDus
	}
	persisted.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}

	if err := p.productRepository.Update(ctx, &persisted); err != nil {
		if isDuplicateSKUError(err) {
			return fmt.Errorf("%w: product sku already exists", util.ErrConflict)
		}
		return err
	}
	return p.auditService.Log(ctx, nil, auth, domain.AuditUpdate, "product", persisted.ProductPK, "updated product "+persisted.SKU)
}

func isDuplicateSKUError(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "idx_products_sku") ||
		strings.Contains(message, "products_sku") ||
		(strings.Contains(message, "duplicate") && strings.Contains(message, "sku"))
}

func (p productService) Delete(ctx context.Context, auth domain.AuthUser, id string) error {
	if id == "" {
		return errors.New("product id is required")
	}

	exist, err := p.productRepository.GetByID(ctx, id)

	if err != nil {
		return err
	}

	if exist.ProductPK == "" {
		return util.ErrNotFound
	}

	if err := p.productRepository.Delete(ctx, id); err != nil {
		return err
	}
	return p.auditService.Log(ctx, nil, auth, domain.AuditDelete, "product", exist.ProductPK, "deleted product "+exist.SKU)
}

func (p productService) Show(ctx context.Context, id string) (dto.ProductData, error) {
	if id == "" {
		return dto.ProductData{}, errors.New("product id is required")
	}

	product, err := p.productRepository.GetByID(ctx, id)

	if err != nil {
		return dto.ProductData{}, err
	}

	if product.ProductPK == "" {
		return dto.ProductData{}, util.ErrNotFound
	}
	return dto.ProductData{
		ProductName: product.ProductName,
		ProductPK:   product.ProductPK,
		SKU:         product.SKU,
		PcsPerDus:   product.PcsPerDus,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}, nil
}
