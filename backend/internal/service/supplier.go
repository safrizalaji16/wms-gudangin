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

type supplierService struct {
	supplierRepository domain.SupplierRepository
	auditService       domain.AuditService
}

func NewSupplier(supplierRepository domain.SupplierRepository, auditService domain.AuditService) domain.SupplierService {
	return &supplierService{supplierRepository: supplierRepository, auditService: auditService}
}

func (s supplierService) Index(ctx context.Context, filter dto.ListRequest) ([]dto.SupplierData, dto.PaginationMeta, error) {
	suppliers, total, err := s.supplierRepository.GetAll(ctx, filter)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	var supplierData []dto.SupplierData
	for _, supplier := range suppliers {
		supplierData = append(supplierData, dto.SupplierData{
			SupplierName: supplier.SupplierName,
			SupplierPK:   supplier.SupplierPK,
			CreatedAt:    supplier.CreatedAt,
			UpdatedAt:    supplier.UpdatedAt,
		})
	}

	return supplierData, dto.PaginationMeta{Page: filter.Page, Limit: filter.Limit, Total: total}, nil
}

func (s supplierService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateSupplierRequest) (dto.SupplierData, error) {
	supplier := domain.Supplier{
		SupplierPK:   uuid.NewString(),
		SupplierName: req.SupplierName,
		CreatedAt:    sql.NullTime{Valid: true, Time: time.Now()},
		UpdatedAt:    sql.NullTime{Valid: true, Time: time.Now()},
	}

	created, err := s.supplierRepository.Create(ctx, &supplier)
	if err != nil {
		return dto.SupplierData{}, err
	}
	if err := s.auditService.Log(ctx, nil, auth, domain.AuditCreate, "supplier", created.SupplierPK, "created supplier "+created.SupplierName); err != nil {
		return dto.SupplierData{}, err
	}

	return dto.SupplierData{
		SupplierPK:   created.SupplierPK,
		SupplierName: created.SupplierName,
		CreatedAt:    created.CreatedAt,
		UpdatedAt:    created.UpdatedAt,
	}, nil
}

func (s supplierService) Update(ctx context.Context, auth domain.AuthUser, req dto.UpdateSupplierRequest) error {
	if req.SupplierPK == "" {
		return errors.New("supplier id is required")
	}

	persisted, err := s.supplierRepository.GetByID(ctx, req.SupplierPK)

	if err != nil {
		return err
	}

	if persisted.SupplierPK == "" {
		return util.ErrNotFound
	}

	persisted.SupplierName = req.SupplierName
	persisted.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}

	if err := s.supplierRepository.Update(ctx, &persisted); err != nil {
		return err
	}
	return s.auditService.Log(ctx, nil, auth, domain.AuditUpdate, "supplier", persisted.SupplierPK, "updated supplier "+persisted.SupplierName)
}

func (s supplierService) Delete(ctx context.Context, auth domain.AuthUser, id string) error {
	if id == "" {
		return errors.New("supplier id is required")
	}

	exist, err := s.supplierRepository.GetByID(ctx, id)

	if err != nil {
		return err
	}

	if exist.SupplierPK == "" {
		return util.ErrNotFound
	}

	if err := s.supplierRepository.Delete(ctx, id); err != nil {
		return err
	}
	return s.auditService.Log(ctx, nil, auth, domain.AuditDelete, "supplier", exist.SupplierPK, "deleted supplier "+exist.SupplierName)
}

func (s supplierService) Show(ctx context.Context, id string) (dto.SupplierData, error) {
	if id == "" {
		return dto.SupplierData{}, errors.New("supplier id is required")
	}

	supplier, err := s.supplierRepository.GetByID(ctx, id)

	if err != nil {
		return dto.SupplierData{}, err
	}

	if supplier.SupplierPK == "" {
		return dto.SupplierData{}, util.ErrNotFound
	}
	return dto.SupplierData{
		SupplierName: supplier.SupplierName,
		SupplierPK:   supplier.SupplierPK,
		CreatedAt:    supplier.CreatedAt,
		UpdatedAt:    supplier.UpdatedAt,
	}, nil
}
