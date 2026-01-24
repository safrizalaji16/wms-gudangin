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

type supplierService struct {
	supplierRepository domain.SupplierRepository
}

func NewSupplier(supplierRepository domain.SupplierRepository) domain.SupplierService {
	return &supplierService{supplierRepository: supplierRepository}
}

func (s supplierService) Index(ctx context.Context) ([]dto.SupplierData, error) {
	suppliers, err := s.supplierRepository.GetAll(ctx)
	if err != nil {
		return nil, err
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

	return supplierData, nil
}

func (s supplierService) Create(ctx context.Context, req dto.CreateSupplierRequest) (dto.SupplierData, error) {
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

	return dto.SupplierData{
		SupplierPK:   created.SupplierPK,
		SupplierName: created.SupplierName,
		CreatedAt:    created.CreatedAt,
		UpdatedAt:    created.UpdatedAt,
	}, nil
}

func (s supplierService) Update(ctx context.Context, req dto.UpdateSupplierRequest) error {
	persisted, err := s.supplierRepository.GetByID(ctx, req.SupplierPK)

	if err != nil {
		return err
	}

	if persisted.SupplierPK == "" {
		return errors.New("Data not found")
	}

	persisted.SupplierName = req.SupplierName
	persisted.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}

	return s.supplierRepository.Update(ctx, &persisted)
}

func (s supplierService) Delete(ctx context.Context, id string) error {
	exist, err := s.supplierRepository.GetByID(ctx, id)

	if err != nil {
		return err
	}

	if exist.SupplierPK == "" {
		return errors.New("Data not found")
	}

	return s.supplierRepository.Delete(ctx, id)
}

func (s supplierService) Show(ctx context.Context, id string) (dto.SupplierData, error) {
	supplier, err := s.supplierRepository.GetByID(ctx, id)

	if err != nil {
		return dto.SupplierData{}, err
	}

	if supplier.SupplierPK == "" {
		return dto.SupplierData{}, errors.New("Data not found")
	}
	return dto.SupplierData{
		SupplierName: supplier.SupplierName,
		SupplierPK:   supplier.SupplierPK,
		CreatedAt:    supplier.CreatedAt,
		UpdatedAt:    supplier.UpdatedAt,
	}, nil
}
