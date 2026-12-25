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

type supplierService struct {
	supplierRepository domain.SupplierRepository
	transactions       domain.TransactionManager
	auditService       domain.AuditService
}

func NewSupplier(supplierRepository domain.SupplierRepository, transactions domain.TransactionManager, auditService domain.AuditService) domain.SupplierService {
	return &supplierService{supplierRepository: supplierRepository, transactions: transactions, auditService: auditService}
}

func (s supplierService) Index(ctx context.Context, filter dto.ListRequest) ([]dto.SupplierData, dto.PaginationMeta, error) {
	suppliers, total, err := s.supplierRepository.GetAll(ctx, filter)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	items := make([]dto.SupplierData, 0, len(suppliers))
	for _, supplier := range suppliers {
		items = append(items, mapSupplier(supplier))
	}
	return items, dto.PaginationMeta{Page: filter.Page, Limit: filter.Limit, Total: total}, nil
}

func (s supplierService) Show(ctx context.Context, id string) (dto.SupplierData, error) {
	supplier, err := s.find(ctx, id)
	if err != nil {
		return dto.SupplierData{}, err
	}
	return mapSupplier(supplier), nil
}

func (s supplierService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateSupplierRequest) (dto.SupplierData, error) {
	name, err := requireText(req.SupplierName, "Nama pemasok")
	if err != nil {
		return dto.SupplierData{}, err
	}

	now := sql.NullTime{Valid: true, Time: time.Now()}
	supplier := domain.Supplier{
		SupplierPK:   uuid.NewString(),
		SupplierName: name,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	err = inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.supplierRepository.Create(ctx, tx, &supplier); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditCreate, "supplier", supplier.SupplierPK, "Membuat pemasok "+supplier.SupplierName)
	})
	if err != nil {
		return dto.SupplierData{}, err
	}
	return mapSupplier(supplier), nil
}

func (s supplierService) Update(ctx context.Context, auth domain.AuthUser, req dto.UpdateSupplierRequest) error {
	name, err := requireText(req.SupplierName, "Nama pemasok")
	if err != nil {
		return err
	}
	supplier, err := s.find(ctx, req.SupplierPK)
	if err != nil {
		return err
	}

	supplier.SupplierName = name
	supplier.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}
	return inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.supplierRepository.Update(ctx, tx, &supplier); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditUpdate, "supplier", supplier.SupplierPK, "Mengubah pemasok "+supplier.SupplierName)
	})
}

func (s supplierService) Delete(ctx context.Context, auth domain.AuthUser, id string) error {
	supplier, err := s.find(ctx, id)
	if err != nil {
		return err
	}
	return inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.supplierRepository.Delete(ctx, tx, id); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditDelete, "supplier", supplier.SupplierPK, "Menghapus pemasok "+supplier.SupplierName)
	})
}

func (s supplierService) find(ctx context.Context, id string) (domain.Supplier, error) {
	supplier, err := s.supplierRepository.GetByID(ctx, id)
	if err != nil {
		return domain.Supplier{}, err
	}
	if supplier.SupplierPK == "" {
		return domain.Supplier{}, util.NotFound("Pemasok tidak ditemukan")
	}
	return supplier, nil
}

func mapSupplier(supplier domain.Supplier) dto.SupplierData {
	return dto.SupplierData{
		SupplierPK:   supplier.SupplierPK,
		SupplierName: supplier.SupplierName,
		CreatedAt:    dto.Timestamp(supplier.CreatedAt),
		UpdatedAt:    dto.Timestamp(supplier.UpdatedAt),
	}
}
