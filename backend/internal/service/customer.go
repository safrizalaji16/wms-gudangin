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

type customerService struct {
	customerRepository domain.CustomerRepository
	transactions       domain.TransactionManager
	auditService       domain.AuditService
}

func NewCustomer(customerRepository domain.CustomerRepository, transactions domain.TransactionManager, auditService domain.AuditService) domain.CustomerService {
	return &customerService{customerRepository: customerRepository, transactions: transactions, auditService: auditService}
}

func (s customerService) Index(ctx context.Context, filter dto.ListRequest) ([]dto.CustomerData, dto.PaginationMeta, error) {
	customers, total, err := s.customerRepository.GetAll(ctx, filter)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	items := make([]dto.CustomerData, 0, len(customers))
	for _, customer := range customers {
		items = append(items, mapCustomer(customer))
	}
	return items, dto.PaginationMeta{Page: filter.Page, Limit: filter.Limit, Total: total}, nil
}

func (s customerService) Show(ctx context.Context, id string) (dto.CustomerData, error) {
	customer, err := s.find(ctx, id)
	if err != nil {
		return dto.CustomerData{}, err
	}
	return mapCustomer(customer), nil
}

func (s customerService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateCustomerRequest) (dto.CustomerData, error) {
	name, err := requireText(req.CustomerName, "Nama pelanggan")
	if err != nil {
		return dto.CustomerData{}, err
	}

	now := sql.NullTime{Valid: true, Time: time.Now()}
	customer := domain.Customer{
		CustomerPK:   uuid.NewString(),
		CustomerName: name,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	err = inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.customerRepository.Create(ctx, tx, &customer); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditCreate, "customer", customer.CustomerPK, "Membuat pelanggan "+customer.CustomerName)
	})
	if err != nil {
		return dto.CustomerData{}, err
	}
	return mapCustomer(customer), nil
}

func (s customerService) Update(ctx context.Context, auth domain.AuthUser, req dto.UpdateCustomerRequest) error {
	name, err := requireText(req.CustomerName, "Nama pelanggan")
	if err != nil {
		return err
	}
	customer, err := s.find(ctx, req.CustomerPK)
	if err != nil {
		return err
	}

	customer.CustomerName = name
	customer.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}
	return inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.customerRepository.Update(ctx, tx, &customer); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditUpdate, "customer", customer.CustomerPK, "Mengubah pelanggan "+customer.CustomerName)
	})
}

func (s customerService) Delete(ctx context.Context, auth domain.AuthUser, id string) error {
	customer, err := s.find(ctx, id)
	if err != nil {
		return err
	}
	return inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.customerRepository.Delete(ctx, tx, id); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditDelete, "customer", customer.CustomerPK, "Menghapus pelanggan "+customer.CustomerName)
	})
}

func (s customerService) find(ctx context.Context, id string) (domain.Customer, error) {
	customer, err := s.customerRepository.GetByID(ctx, id)
	if err != nil {
		return domain.Customer{}, err
	}
	if customer.CustomerPK == "" {
		return domain.Customer{}, util.NotFound("Pelanggan tidak ditemukan")
	}
	return customer, nil
}

func mapCustomer(customer domain.Customer) dto.CustomerData {
	return dto.CustomerData{
		CustomerPK:   customer.CustomerPK,
		CustomerName: customer.CustomerName,
		CreatedAt:    dto.Timestamp(customer.CreatedAt),
		UpdatedAt:    dto.Timestamp(customer.UpdatedAt),
	}
}
