package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type supplierRepository struct {
	db *goqu.Database
}

func NewSupplier(con *sql.DB) domain.SupplierRepository {
	return &supplierRepository{
		db: goqu.New("default", con),
	}
}

func (s supplierRepository) GetAll(ctx context.Context, filter dto.ListRequest) ([]domain.Supplier, int, error) {
	dataset := s.db.From("suppliers").Order(goqu.C("supplier_name").Asc())
	countDataset := s.db.From("suppliers")

	if filter.Search != "" {
		condition := goqu.C("supplier_name").ILike("%" + filter.Search + "%")
		dataset = dataset.Where(condition)
		countDataset = countDataset.Where(condition)
	}

	var total int
	_, err := countDataset.Select(goqu.COUNT("*")).Executor().ScanValContext(ctx, &total)
	if err != nil {
		return nil, 0, err
	}

	if filter.HasPagination() {
		offset := uint((filter.Page - 1) * filter.Limit)
		dataset = dataset.Limit(uint(filter.Limit)).Offset(offset)
	}

	var result []domain.Supplier
	err = dataset.ScanStructsContext(ctx, &result)
	return result, total, err
}

func (s supplierRepository) GetByID(ctx context.Context, id string) (result domain.Supplier, err error) {
	dataset := s.db.From("suppliers").Where(goqu.C("supplier_pk").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (s supplierRepository) Create(ctx context.Context, supplier *domain.Supplier) (domain.Supplier, error) {
	var result domain.Supplier

	ds := s.db.Insert("suppliers").
		Rows(supplier).
		Returning(
			goqu.C("supplier_pk"),
			goqu.C("supplier_name"),
			goqu.C("created_at"),
			goqu.C("updated_at"),
		)

	_, err := ds.Executor().ScanStructContext(ctx, &result)
	if err != nil {
		return domain.Supplier{}, err
	}

	return result, nil
}

func (s supplierRepository) Update(ctx context.Context, supplier *domain.Supplier) error {
	exceutor := s.db.Update("suppliers").Set(supplier).Where(goqu.C("supplier_pk").Eq(supplier.SupplierPK)).Executor()
	_, err := exceutor.ExecContext(ctx)
	return err
}

func (s supplierRepository) Delete(ctx context.Context, id string) error {
	executor := s.db.Delete("suppliers").Where(goqu.C("supplier_pk").Eq(id)).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}
