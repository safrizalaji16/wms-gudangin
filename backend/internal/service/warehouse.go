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

type warehouseService struct {
	warehouseRepository domain.WarehouseRepository
}

func NewWarehouse(warehouseRepository domain.WarehouseRepository) domain.WarehouseService {
	return &warehouseService{warehouseRepository: warehouseRepository}
}

func (s warehouseService) Index(ctx context.Context) ([]dto.WarehouseData, error) {
	warehouses, err := s.warehouseRepository.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var warehouseData []dto.WarehouseData
	for _, warehouse := range warehouses {
		warehouseData = append(warehouseData, dto.WarehouseData{
			WarehouseName: warehouse.WarehouseName,
			WarehousePK:   warehouse.WarehousePK,
			CreatedAt:     warehouse.CreatedAt,
			UpdatedAt:     warehouse.UpdatedAt,
		})
	}

	return warehouseData, nil
}

func (s warehouseService) Create(ctx context.Context, req dto.CreateWarehouseRequest) error {
	warehouse := domain.Warehouse{
		WarehousePK:   uuid.NewString(),
		WarehouseName: req.WarehouseName,
		CreatedAt:     sql.NullTime{Valid: true, Time: time.Now()},
		UpdatedAt:     sql.NullTime{Valid: true, Time: time.Now()},
	}

	return s.warehouseRepository.Create(ctx, &warehouse)
}

func (s warehouseService) Update(ctx context.Context, req dto.UpdateWarehouseRequest) error {
	persisted, err := s.warehouseRepository.GetByID(ctx, req.WarehousePK)

	if err != nil {
		return err
	}

	if persisted.WarehousePK == "" {
		return errors.New("Data not found")
	}

	persisted.WarehouseName = req.WarehouseName
	persisted.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}

	return s.warehouseRepository.Update(ctx, &persisted)
}

func (s warehouseService) Delete(ctx context.Context, id string) error {
	exist, err := s.warehouseRepository.GetByID(ctx, id)

	if err != nil {
		return err
	}

	if exist.WarehousePK == "" {
		return errors.New("Data not found")
	}

	return s.warehouseRepository.Delete(ctx, id)
}

func (s warehouseService) Show(ctx context.Context, id string) (dto.WarehouseData, error) {
	warehouse, err := s.warehouseRepository.GetByID(ctx, id)

	if err != nil {
		return dto.WarehouseData{}, err
	}

	if warehouse.WarehousePK == "" {
		return dto.WarehouseData{}, errors.New("Data not found")
	}
	return dto.WarehouseData{
		WarehouseName: warehouse.WarehouseName,
		WarehousePK:   warehouse.WarehousePK,
		CreatedAt:     warehouse.CreatedAt,
		UpdatedAt:     warehouse.UpdatedAt,
	}, nil
}
