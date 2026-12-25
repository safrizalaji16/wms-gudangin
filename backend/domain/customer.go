package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

type Customer struct {
	CustomerPK   string       `db:"customer_pk"`
	CustomerName string       `db:"customer_name"`
	CreatedAt    sql.NullTime `db:"created_at"`
	UpdatedAt    sql.NullTime `db:"updated_at"`
}

type CustomerRepository interface {
	GetAll(ctx context.Context, filter dto.ListRequest) ([]Customer, int, error)
	GetByID(ctx context.Context, id string) (Customer, error)
	Create(ctx context.Context, tx Transaction, customer *Customer) error
	Update(ctx context.Context, tx Transaction, customer *Customer) error
	Delete(ctx context.Context, tx Transaction, id string) error
}

type CustomerService interface {
	Index(ctx context.Context, filter dto.ListRequest) ([]dto.CustomerData, dto.PaginationMeta, error)
	Create(ctx context.Context, auth AuthUser, req dto.CreateCustomerRequest) (dto.CustomerData, error)
	Update(ctx context.Context, auth AuthUser, req dto.UpdateCustomerRequest) error
	Delete(ctx context.Context, auth AuthUser, id string) error
	Show(ctx context.Context, id string) (dto.CustomerData, error)
}
