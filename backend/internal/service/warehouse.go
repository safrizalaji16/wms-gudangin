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

func (w warehouseService) Index(ctx context.Context) ([]dto.WarehouseData, error) {
	warehouses, err := w.warehouseRepository.GetAll(ctx)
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

func (w warehouseService) Create(ctx context.Context, req dto.CreateWarehouseRequest) (dto.WarehouseData, error) {
	warehouse := domain.Warehouse{
		WarehousePK:   uuid.NewString(),
		WarehouseName: req.WarehouseName,
		CreatedAt:     sql.NullTime{Valid: true, Time: time.Now()},
		UpdatedAt:     sql.NullTime{Valid: true, Time: time.Now()},
	}

	created, err := w.warehouseRepository.Create(ctx, &warehouse)
	if err != nil {
		return dto.WarehouseData{}, err
	}

	return dto.WarehouseData{
		WarehousePK:   created.WarehousePK,
		WarehouseName: created.WarehouseName,
		CreatedAt:     created.CreatedAt,
		UpdatedAt:     created.UpdatedAt,
	}, nil
}

func (w warehouseService) Update(ctx context.Context, req dto.UpdateWarehouseRequest) error {
	persisted, err := w.warehouseRepository.GetByID(ctx, req.WarehousePK)

	if err != nil {
		return err
	}

	if persisted.WarehousePK == "" {
		return errors.New("Data not found")
	}

	persisted.WarehouseName = req.WarehouseName
	persisted.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}

	return w.warehouseRepository.Update(ctx, &persisted)
}

func (w warehouseService) Delete(ctx context.Context, id string) error {
	exist, err := w.warehouseRepository.GetByID(ctx, id)

	if err != nil {
		return err
	}

	if exist.WarehousePK == "" {
		return errors.New("Data not found")
	}

	return w.warehouseRepository.Delete(ctx, id)
}

func (w warehouseService) Show(ctx context.Context, id string) (dto.WarehouseData, error) {
	warehouse, err := w.warehouseRepository.GetByID(ctx, id)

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
