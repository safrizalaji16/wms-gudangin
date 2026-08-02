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

type warehouseService struct {
	warehouseRepository domain.WarehouseRepository
	auditService        domain.AuditService
}

func NewWarehouse(warehouseRepository domain.WarehouseRepository, auditService domain.AuditService) domain.WarehouseService {
	return &warehouseService{warehouseRepository: warehouseRepository, auditService: auditService}
}

func (w warehouseService) Index(ctx context.Context, filter dto.ListRequest) ([]dto.WarehouseData, dto.PaginationMeta, error) {
	warehouses, total, err := w.warehouseRepository.GetAll(ctx, filter)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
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

	return warehouseData, dto.PaginationMeta{Page: filter.Page, Limit: filter.Limit, Total: total}, nil
}

func (w warehouseService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateWarehouseRequest) (dto.WarehouseData, error) {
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
	if err := w.auditService.Log(ctx, nil, auth, domain.AuditCreate, "warehouse", created.WarehousePK, "created warehouse "+created.WarehouseName); err != nil {
		return dto.WarehouseData{}, err
	}

	return dto.WarehouseData{
		WarehousePK:   created.WarehousePK,
		WarehouseName: created.WarehouseName,
		CreatedAt:     created.CreatedAt,
		UpdatedAt:     created.UpdatedAt,
	}, nil
}

func (w warehouseService) Update(ctx context.Context, auth domain.AuthUser, req dto.UpdateWarehouseRequest) error {
	if req.WarehousePK == "" {
		return errors.New("warehouse id is required")
	}

	persisted, err := w.warehouseRepository.GetByID(ctx, req.WarehousePK)

	if err != nil {
		return err
	}

	if persisted.WarehousePK == "" {
		return util.ErrNotFound
	}

	persisted.WarehouseName = req.WarehouseName
	persisted.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}

	if err := w.warehouseRepository.Update(ctx, &persisted); err != nil {
		return err
	}
	return w.auditService.Log(ctx, nil, auth, domain.AuditUpdate, "warehouse", persisted.WarehousePK, "updated warehouse "+persisted.WarehouseName)
}

func (w warehouseService) Delete(ctx context.Context, auth domain.AuthUser, id string) error {
	if id == "" {
		return errors.New("warehouse id is required")
	}

	exist, err := w.warehouseRepository.GetByID(ctx, id)

	if err != nil {
		return err
	}

	if exist.WarehousePK == "" {
		return util.ErrNotFound
	}

	if err := w.warehouseRepository.Delete(ctx, id); err != nil {
		return err
	}
	return w.auditService.Log(ctx, nil, auth, domain.AuditDelete, "warehouse", exist.WarehousePK, "deleted warehouse "+exist.WarehouseName)
}

func (w warehouseService) Show(ctx context.Context, id string) (dto.WarehouseData, error) {
	if id == "" {
		return dto.WarehouseData{}, errors.New("warehouse id is required")
	}

	warehouse, err := w.warehouseRepository.GetByID(ctx, id)

	if err != nil {
		return dto.WarehouseData{}, err
	}

	if warehouse.WarehousePK == "" {
		return dto.WarehouseData{}, util.ErrNotFound
	}
	return dto.WarehouseData{
		WarehouseName: warehouse.WarehouseName,
		WarehousePK:   warehouse.WarehousePK,
		CreatedAt:     warehouse.CreatedAt,
		UpdatedAt:     warehouse.UpdatedAt,
	}, nil
}
