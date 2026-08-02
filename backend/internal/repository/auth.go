package repository

import (
	"backend/domain"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type authRepository struct {
	db *goqu.Database
}

func NewAuth(con *sql.DB) domain.AuthRepository {
	return &authRepository{db: goqu.New("default", con)}
}

func (r authRepository) GetUserByEmail(ctx context.Context, email string) (result domain.User, err error) {
	dataset := r.db.From(goqu.T("users").As("u")).
		Join(goqu.T("roles").As("r"), goqu.On(goqu.I("r.role_pk").Eq(goqu.I("u.role_id")))).
		Where(goqu.I("u.email").Eq(email)).
		Select(
			goqu.I("u.user_pk"),
			goqu.I("u.role_id"),
			goqu.I("r.role_code"),
			goqu.I("u.name"),
			goqu.I("u.email"),
			goqu.I("u.password_hash"),
			goqu.I("u.is_active"),
			goqu.I("u.created_at"),
			goqu.I("u.updated_at"),
		)
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (r authRepository) GetRoleByCode(ctx context.Context, roleCode string) (result domain.Role, err error) {
	dataset := r.db.From("roles").Where(goqu.C("role_code").Eq(roleCode))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (r authRepository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	var result domain.User
	ds := r.db.Insert("users").
		Rows(user).
		Returning(
			goqu.C("user_pk"),
			goqu.C("role_id"),
			goqu.C("name"),
			goqu.C("email"),
			goqu.C("password_hash"),
			goqu.C("is_active"),
			goqu.C("created_at"),
			goqu.C("updated_at"),
		)

	_, err := ds.Executor().ScanStructContext(ctx, &result)
	if err != nil {
		return domain.User{}, err
	}
	return result, nil
}
