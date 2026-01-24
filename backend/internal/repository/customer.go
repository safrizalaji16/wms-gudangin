package repository

import (
	"backend/domain"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type customerRepository struct {
	db *goqu.Database
}

func NewCustomer(con *sql.DB) domain.CustomerRepository {
	return &customerRepository{
		db: goqu.New("default", con),
	}
}

func (c customerRepository) GetAll(ctx context.Context) (result []domain.Customer, err error) {
	dataset := c.db.From("customers")
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (c customerRepository) GetByID(ctx context.Context, id string) (result domain.Customer, err error) {
	dataset := c.db.From("customers").Where(goqu.C("customer_pk").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (c customerRepository) Create(ctx context.Context, customer *domain.Customer) (domain.Customer, error) {
	var result domain.Customer

	ds := c.db.Insert("customers").
		Rows(customer).
		Returning(
			goqu.C("customer_pk"),
			goqu.C("customer_name"),
			goqu.C("created_at"),
			goqu.C("updated_at"),
		)

	_, err := ds.Executor().ScanStructContext(ctx, &result)
	if err != nil {
		return domain.Customer{}, err
	}

	return result, nil
}

func (c customerRepository) Update(ctx context.Context, customer *domain.Customer) error {
	exceutor := c.db.Update("customers").Set(customer).Where(goqu.C("customer_pk").Eq(customer.CustomerPK)).Executor()
	_, err := exceutor.ExecContext(ctx)
	return err
}

func (c customerRepository) Delete(ctx context.Context, id string) error {
	executor := c.db.Delete("customers").Where(goqu.C("customer_pk").Eq(id)).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}
