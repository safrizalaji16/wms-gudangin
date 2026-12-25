package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"errors"
	"testing"
)

type productServiceTestRepository struct {
	products     map[string]domain.Product
	searchFilter dto.ListRequest
}

func (r *productServiceTestRepository) GetAll(ctx context.Context, filter dto.ListRequest) ([]domain.Product, int, error) {
	r.searchFilter = filter
	var result []domain.Product
	for _, product := range r.products {
		result = append(result, product)
	}
	return result, len(result), nil
}

func (r *productServiceTestRepository) GetByID(ctx context.Context, id string) (domain.Product, error) {
	return r.products[id], nil
}

func (r *productServiceTestRepository) GetByIDs(ctx context.Context, ids []string) ([]domain.Product, error) {
	var result []domain.Product
	for _, id := range ids {
		if product, ok := r.products[id]; ok {
			result = append(result, product)
		}
	}
	return result, nil
}

func (r *productServiceTestRepository) GetBySKU(ctx context.Context, sku string) (domain.Product, error) {
	for _, product := range r.products {
		if product.SKU == sku {
			return product, nil
		}
	}
	return domain.Product{}, nil
}

func (r *productServiceTestRepository) Create(ctx context.Context, _ domain.Transaction, product *domain.Product) error {
	if r.products == nil {
		r.products = map[string]domain.Product{}
	}
	r.products[product.ProductPK] = *product
	return nil
}

func (r *productServiceTestRepository) Update(ctx context.Context, _ domain.Transaction, product *domain.Product) error {
	r.products[product.ProductPK] = *product
	return nil
}

func (r *productServiceTestRepository) Delete(ctx context.Context, _ domain.Transaction, id string) error {
	delete(r.products, id)
	return nil
}

func TestProductCreateRequiresSKU(t *testing.T) {
	service := NewProduct(&productServiceTestRepository{}, &fakeTransactionManager{}, &noopAuditService{})

	_, err := service.Create(context.Background(), domain.AuthUser{}, dto.CreateProductRequest{
		ProductName: "Product",
		PcsPerDus:   12,
	})
	if !errors.Is(err, util.ErrInvalid) || err.Error() != "SKU produk wajib diisi" {
		t.Fatalf("expected sku required error, got %v", err)
	}
}

func TestProductCreateRejectsDuplicateSKU(t *testing.T) {
	repo := &productServiceTestRepository{products: map[string]domain.Product{
		"product-1": {ProductPK: "product-1", SKU: "SKU-001", ProductName: "Existing"},
	}}
	service := NewProduct(repo, &fakeTransactionManager{}, &noopAuditService{})

	_, err := service.Create(context.Background(), domain.AuthUser{}, dto.CreateProductRequest{
		SKU:         "SKU-001",
		ProductName: "Product",
		PcsPerDus:   12,
	})
	if !errors.Is(err, util.ErrConflict) {
		t.Fatalf("expected conflict for duplicate sku, got %v", err)
	}
}

func TestProductSearchPassesSKUQueryToRepository(t *testing.T) {
	repo := &productServiceTestRepository{products: map[string]domain.Product{
		"product-1": {ProductPK: "product-1", SKU: "ABC-001", ProductName: "Product"},
	}}
	service := NewProduct(repo, &fakeTransactionManager{}, &noopAuditService{})

	_, _, err := service.Index(context.Background(), dto.ListRequest{Search: "ABC"})
	if err != nil {
		t.Fatalf("Index returned error: %v", err)
	}
	if repo.searchFilter.Search != "ABC" {
		t.Fatalf("expected search filter to be passed to repository, got %+v", repo.searchFilter)
	}
}
