package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type customerRepository struct {
	db *goqu.Database
}

func NewCustomer(con *sql.DB) domain.CustomerRepository {
	return &customerRepository{db: goqu.New(goquDialect, con)}
}

var customerSortColumns = map[string]string{
	"customerName": "customer_name",
	"updatedAt":    "updated_at",
}

func (r customerRepository) GetAll(ctx context.Context, filter dto.ListRequest) ([]domain.Customer, int, error) {
	dataset := r.db.From("customers")
	if filter.Search != "" {
		dataset = dataset.Where(matchesAny(filter.Search, "customer_name"))
	}

	total, err := countRows(ctx, dataset)
	if err != nil {
		return nil, 0, err
	}

	dataset = sortRows(dataset, filter, customerSortColumns, goqu.I("customer_name").Asc(), "customer_pk")
	var result []domain.Customer
	err = paginate(dataset, filter.Page, filter.Limit).ScanStructsContext(ctx, &result)
	return result, total, translateError(err)
}

func (r customerRepository) GetByID(ctx context.Context, id string) (domain.Customer, error) {
	var result domain.Customer
	_, err := r.db.From("customers").Where(goqu.C("customer_pk").Eq(id)).ScanStructContext(ctx, &result)
	return result, translateError(err)
}

func (r customerRepository) Create(ctx context.Context, tx domain.Transaction, customer *domain.Customer) error {
	db, err := goquTransaction(tx)
	if err != nil {
		return err
	}
	_, err = db.Insert("customers").Rows(customer).Executor().ExecContext(ctx)
	return translateError(err)
}

func (r customerRepository) Update(ctx context.Context, tx domain.Transaction, customer *domain.Customer) error {
	db, err := goquTransaction(tx)
	if err != nil {
		return err
	}
	_, err = db.Update("customers").Set(customer).Where(goqu.C("customer_pk").Eq(customer.CustomerPK)).Executor().ExecContext(ctx)
	return translateError(err)
}

func (r customerRepository) Delete(ctx context.Context, tx domain.Transaction, id string) error {
	db, err := goquTransaction(tx)
	if err != nil {
		return err
	}
	_, err = db.Delete("customers").Where(goqu.C("customer_pk").Eq(id)).Executor().ExecContext(ctx)
	return translateError(err)
}
