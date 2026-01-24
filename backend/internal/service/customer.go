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

type customerService struct {
	customerRepository domain.CustomerRepository
}

func NewCustomer(customerRepository domain.CustomerRepository) domain.CustomerService {
	return &customerService{customerRepository: customerRepository}
}

func (c customerService) Index(ctx context.Context) ([]dto.CustomerData, error) {
	customers, err := c.customerRepository.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var customerData []dto.CustomerData
	for _, customer := range customers {
		customerData = append(customerData, dto.CustomerData{
			CustomerName: customer.CustomerName,
			CustomerPK:   customer.CustomerPK,
			CreatedAt:    customer.CreatedAt,
			UpdatedAt:    customer.UpdatedAt,
		})
	}

	return customerData, nil
}

func (c customerService) Create(ctx context.Context, req dto.CreateCustomerRequest) (dto.CustomerData, error) {
	customer := domain.Customer{
		CustomerPK:   uuid.NewString(),
		CustomerName: req.CustomerName,
		CreatedAt:    sql.NullTime{Valid: true, Time: time.Now()},
		UpdatedAt:    sql.NullTime{Valid: true, Time: time.Now()},
	}

	created, err := c.customerRepository.Create(ctx, &customer)
	if err != nil {
		return dto.CustomerData{}, err
	}

	return dto.CustomerData{
		CustomerPK:   created.CustomerPK,
		CustomerName: created.CustomerName,
		CreatedAt:    created.CreatedAt,
		UpdatedAt:    created.UpdatedAt,
	}, nil
}

func (c customerService) Update(ctx context.Context, req dto.UpdateCustomerRequest) error {
	persisted, err := c.customerRepository.GetByID(ctx, req.CustomerPK)

	if err != nil {
		return err
	}

	if persisted.CustomerPK == "" {
		return errors.New("Data not found")
	}

	persisted.CustomerName = req.CustomerName
	persisted.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}

	return c.customerRepository.Update(ctx, &persisted)
}

func (c customerService) Delete(ctx context.Context, id string) error {
	exist, err := c.customerRepository.GetByID(ctx, id)

	if err != nil {
		return err
	}

	if exist.CustomerPK == "" {
		return errors.New("Data not found")
	}

	return c.customerRepository.Delete(ctx, id)
}

func (c customerService) Show(ctx context.Context, id string) (dto.CustomerData, error) {
	customer, err := c.customerRepository.GetByID(ctx, id)

	if err != nil {
		return dto.CustomerData{}, err
	}

	if customer.CustomerPK == "" {
		return dto.CustomerData{}, errors.New("Data not found")
	}
	return dto.CustomerData{
		CustomerName: customer.CustomerName,
		CustomerPK:   customer.CustomerPK,
		CreatedAt:    customer.CreatedAt,
		UpdatedAt:    customer.UpdatedAt,
	}, nil
}
