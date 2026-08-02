package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

type customerService struct {
	customerRepository domain.CustomerRepository
	auditService       domain.AuditService
}

func NewCustomer(customerRepository domain.CustomerRepository, auditService domain.AuditService) domain.CustomerService {
	return &customerService{customerRepository: customerRepository, auditService: auditService}
}

func (c customerService) Index(ctx context.Context, filter dto.ListRequest) ([]dto.CustomerData, dto.PaginationMeta, error) {
	customers, total, err := c.customerRepository.GetAll(ctx, filter)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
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

	return customerData, dto.PaginationMeta{Page: filter.Page, Limit: filter.Limit, Total: total}, nil
}

func (c customerService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateCustomerRequest) (dto.CustomerData, error) {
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
	if err := c.auditService.Log(ctx, nil, auth, domain.AuditCreate, "customer", created.CustomerPK, "created customer "+created.CustomerName); err != nil {
		return dto.CustomerData{}, err
	}

	return dto.CustomerData{
		CustomerPK:   created.CustomerPK,
		CustomerName: created.CustomerName,
		CreatedAt:    created.CreatedAt,
		UpdatedAt:    created.UpdatedAt,
	}, nil
}

func (c customerService) Update(ctx context.Context, auth domain.AuthUser, req dto.UpdateCustomerRequest) error {
	if req.CustomerPK == "" {
		return errors.New("customer id is required")
	}

	persisted, err := c.customerRepository.GetByID(ctx, req.CustomerPK)

	if err != nil {
		return err
	}

	if persisted.CustomerPK == "" {
		return util.ErrNotFound
	}

	persisted.CustomerName = req.CustomerName
	persisted.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}

	if err := c.customerRepository.Update(ctx, &persisted); err != nil {
		return err
	}
	return c.auditService.Log(ctx, nil, auth, domain.AuditUpdate, "customer", persisted.CustomerPK, "updated customer "+persisted.CustomerName)
}

func (c customerService) Delete(ctx context.Context, auth domain.AuthUser, id string) error {
	if id == "" {
		return errors.New("customer id is required")
	}

	exist, err := c.customerRepository.GetByID(ctx, id)

	if err != nil {
		return err
	}

	if exist.CustomerPK == "" {
		return util.ErrNotFound
	}

	if err := c.customerRepository.Delete(ctx, id); err != nil {
		return err
	}
	return c.auditService.Log(ctx, nil, auth, domain.AuditDelete, "customer", exist.CustomerPK, "deleted customer "+exist.CustomerName)
}

func (c customerService) Show(ctx context.Context, id string) (dto.CustomerData, error) {
	if id == "" {
		return dto.CustomerData{}, errors.New("customer id is required")
	}

	customer, err := c.customerRepository.GetByID(ctx, id)

	if err != nil {
		return dto.CustomerData{}, err
	}

	if customer.CustomerPK == "" {
		return dto.CustomerData{}, util.ErrNotFound
	}
	return dto.CustomerData{
		CustomerName: customer.CustomerName,
		CustomerPK:   customer.CustomerPK,
		CreatedAt:    customer.CreatedAt,
		UpdatedAt:    customer.UpdatedAt,
	}, nil
}
