package service

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

type productService struct {
	productRepository domain.ProductRepository
}

func NewProduct(productRepository domain.ProductRepository) domain.ProductService {
	return &productService{productRepository: productRepository}
}

func (p productService) Index(ctx context.Context) ([]dto.ProductData, error) {
	products, err := p.productRepository.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var productData []dto.ProductData
	for _, product := range products {
		productData = append(productData, dto.ProductData{
			ProductName: product.ProductName,
			ProductPK:   product.ProductPK,
			CreatedAt:   product.CreatedAt,
			UpdatedAt:   product.UpdatedAt,
		})
	}

	return productData, nil
}

func (p productService) Create(ctx context.Context, req dto.CreateProductRequest) (dto.ProductData, error) {
	product := domain.Product{
		ProductPK:   uuid.NewString(),
		ProductName: req.ProductName,
		CreatedAt:   sql.NullTime{Valid: true, Time: time.Now()},
		UpdatedAt:   sql.NullTime{Valid: true, Time: time.Now()},
	}

	created, err := p.productRepository.Create(ctx, &product)
	if err != nil {
		return dto.ProductData{}, err
	}

	return dto.ProductData{
		ProductPK:   created.ProductPK,
		ProductName: created.ProductName,
		CreatedAt:   created.CreatedAt,
		UpdatedAt:   created.UpdatedAt,
	}, nil
}

func (p productService) Update(ctx context.Context, req dto.UpdateProductRequest) error {
	persisted, err := p.productRepository.GetByID(ctx, req.ProductPK)

	if err != nil {
		return err
	}

	if persisted.ProductPK == "" {
		return errors.New("Data not found")
	}

	persisted.ProductName = req.ProductName
	persisted.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}

	return p.productRepository.Update(ctx, &persisted)
}

func (p productService) Delete(ctx context.Context, id string) error {
	exist, err := p.productRepository.GetByID(ctx, id)

	if err != nil {
		return err
	}

	if exist.ProductPK == "" {
		return errors.New("Data not found")
	}

	return p.productRepository.Delete(ctx, id)
}

func (p productService) Show(ctx context.Context, id string) (dto.ProductData, error) {
	product, err := p.productRepository.GetByID(ctx, id)

	if err != nil {
		return dto.ProductData{}, err
	}

	if product.ProductPK == "" {
		return dto.ProductData{}, errors.New("Data not found")
	}
	return dto.ProductData{
		ProductName: product.ProductName,
		ProductPK:   product.ProductPK,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}, nil
}
