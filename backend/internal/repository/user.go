package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"
	"time"

	"github.com/doug-martin/goqu/v9"
)

type userRepository struct {
	db *goqu.Database
}

func NewUser(con *sql.DB) domain.UserRepository {
	return &userRepository{db: goqu.New(goquDialect, con)}
}

var userSortColumns = map[string]string{
	"name":      "u.name",
	"email":     "u.email",
	"roleCode":  "r.role_code",
	"isActive":  "u.is_active",
	"createdAt": "u.created_at",
}

func (r userRepository) GetAll(ctx context.Context, filter dto.ListRequest) ([]domain.User, int, error) {
	dataset := r.usersWithRole()
	if filter.Search != "" {
		dataset = dataset.Where(matchesAny(filter.Search, "u.name", "u.email"))
	}

	total, err := countRows(ctx, dataset)
	if err != nil {
		return nil, 0, err
	}

	dataset = sortRows(dataset, filter, userSortColumns, goqu.I("u.name").Asc(), "u.user_pk")
	var result []domain.User
	err = paginate(dataset, filter.Page, filter.Limit).ScanStructsContext(ctx, &result)
	return result, total, translateError(err)
}

func (r userRepository) GetByID(ctx context.Context, id string) (domain.User, error) {
	var result domain.User
	_, err := r.usersWithRole().Where(goqu.I("u.user_pk").Eq(id)).ScanStructContext(ctx, &result)
	return result, translateError(err)
}

func (r userRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	var result domain.User
	_, err := r.usersWithRole().Where(goqu.L("LOWER(u.email) = LOWER(?)", email)).ScanStructContext(ctx, &result)
	return result, translateError(err)
}

func (r userRepository) GetRoleByCode(ctx context.Context, roleCode string) (domain.Role, error) {
	var result domain.Role
	_, err := r.db.From("roles").Where(goqu.C("role_code").Eq(roleCode)).ScanStructContext(ctx, &result)
	return result, translateError(err)
}

func (r userRepository) Create(ctx context.Context, tx domain.Transaction, user domain.User) error {
	_, err := execInTransaction(ctx, tx,
		`INSERT INTO users
		 (user_pk, role_id, name, email, password_hash, is_active, token_version, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		user.UserPK,
		user.RoleID,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.IsActive,
		user.TokenVersion,
		user.CreatedAt.Time,
		user.UpdatedAt.Time,
	)
	return err
}

func (r userRepository) UpdateProfile(ctx context.Context, tx domain.Transaction, user domain.User) error {
	_, err := execInTransaction(ctx, tx,
		`UPDATE users SET role_id = $1, name = $2, is_active = $3, updated_at = $4 WHERE user_pk = $5`,
		user.RoleID,
		user.Name,
		user.IsActive,
		user.UpdatedAt.Time,
		user.UserPK,
	)
	return err
}

func (r userRepository) UpdatePassword(ctx context.Context, tx domain.Transaction, id string, passwordHash string, updatedAt time.Time) error {
	_, err := execInTransaction(ctx, tx,
		`UPDATE users
		 SET password_hash = $1, token_version = token_version + 1, updated_at = $2
		 WHERE user_pk = $3`,
		passwordHash,
		updatedAt,
		id,
	)
	return err
}

func (r userRepository) LockActiveOwnerIDs(ctx context.Context, tx domain.Transaction) ([]string, error) {
	db, err := goquTransaction(tx)
	if err != nil {
		return nil, err
	}
	var ids []string
	err = db.ScanValsContext(ctx, &ids,
		`SELECT u.user_pk FROM users u
		 JOIN roles r ON r.role_pk = u.role_id
		 WHERE r.role_code = $1 AND u.is_active
		 ORDER BY u.user_pk
		 FOR UPDATE OF u`, domain.RoleOwner)
	return ids, translateError(err)
}

func (r userRepository) usersWithRole() *goqu.SelectDataset {
	return r.db.From(goqu.T("users").As("u")).
		Join(goqu.T("roles").As("r"), goqu.On(goqu.I("r.role_pk").Eq(goqu.I("u.role_id")))).
		Select(
			goqu.I("u.user_pk"),
			goqu.I("u.role_id"),
			goqu.I("r.role_code"),
			goqu.I("u.name"),
			goqu.I("u.email"),
			goqu.I("u.password_hash"),
			goqu.I("u.is_active"),
			goqu.I("u.token_version"),
			goqu.I("u.created_at"),
			goqu.I("u.updated_at"),
		)
}
