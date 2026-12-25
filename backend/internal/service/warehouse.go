package service

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type warehouseService struct {
	warehouseRepository domain.WarehouseRepository
	transactions        domain.TransactionManager
	auditService        domain.AuditService
}

func NewWarehouse(warehouseRepository domain.WarehouseRepository, transactions domain.TransactionManager, auditService domain.AuditService) domain.WarehouseService {
	return &warehouseService{warehouseRepository: warehouseRepository, transactions: transactions, auditService: auditService}
}

func (s warehouseService) Index(ctx context.Context, filter dto.ListRequest) ([]dto.WarehouseData, dto.PaginationMeta, error) {
	warehouses, total, err := s.warehouseRepository.GetAll(ctx, filter)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	items := make([]dto.WarehouseData, 0, len(warehouses))
	for _, warehouse := range warehouses {
		items = append(items, mapWarehouse(warehouse))
	}
	return items, dto.PaginationMeta{Page: filter.Page, Limit: filter.Limit, Total: total}, nil
}

func (s warehouseService) Show(ctx context.Context, id string) (dto.WarehouseData, error) {
	warehouse, err := findWarehouse(ctx, s.warehouseRepository, id)
	if err != nil {
		return dto.WarehouseData{}, err
	}
	return mapWarehouse(warehouse), nil
}

func (s warehouseService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateWarehouseRequest) (dto.WarehouseData, error) {
	name, err := requireText(req.WarehouseName, "Nama gudang")
	if err != nil {
		return dto.WarehouseData{}, err
	}

	now := sql.NullTime{Valid: true, Time: time.Now()}
	warehouse := domain.Warehouse{
		WarehousePK:   uuid.NewString(),
		WarehouseName: name,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	err = inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.warehouseRepository.Create(ctx, tx, &warehouse); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditCreate, "warehouse", warehouse.WarehousePK, "Membuat gudang "+warehouse.WarehouseName)
	})
	if err != nil {
		return dto.WarehouseData{}, err
	}
	return mapWarehouse(warehouse), nil
}

func (s warehouseService) Update(ctx context.Context, auth domain.AuthUser, req dto.UpdateWarehouseRequest) error {
	name, err := requireText(req.WarehouseName, "Nama gudang")
	if err != nil {
		return err
	}
	warehouse, err := findWarehouse(ctx, s.warehouseRepository, req.WarehousePK)
	if err != nil {
		return err
	}

	warehouse.WarehouseName = name
	warehouse.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}
	return inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.warehouseRepository.Update(ctx, tx, &warehouse); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditUpdate, "warehouse", warehouse.WarehousePK, "Mengubah gudang "+warehouse.WarehouseName)
	})
}

func (s warehouseService) Delete(ctx context.Context, auth domain.AuthUser, id string) error {
	warehouse, err := findWarehouse(ctx, s.warehouseRepository, id)
	if err != nil {
		return err
	}
	return inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.warehouseRepository.Delete(ctx, tx, id); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditDelete, "warehouse", warehouse.WarehousePK, "Menghapus gudang "+warehouse.WarehouseName)
	})
}

func mapWarehouse(warehouse domain.Warehouse) dto.WarehouseData {
	return dto.WarehouseData{
		WarehousePK:   warehouse.WarehousePK,
		WarehouseName: warehouse.WarehouseName,
		CreatedAt:     dto.Timestamp(warehouse.CreatedAt),
		UpdatedAt:     dto.Timestamp(warehouse.UpdatedAt),
	}
}
