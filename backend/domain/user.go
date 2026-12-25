package domain

import (
	"backend/dto"
	"context"
	"database/sql"
	"time"
)

const (
	RoleOwner          = "OWNER"
	RoleAdmin          = "ADMIN"
	RoleWarehouseStaff = "WAREHOUSE_STAFF"
)

type Role struct {
	RolePK    string       `db:"role_pk"`
	RoleCode  string       `db:"role_code"`
	RoleName  string       `db:"role_name"`
	CreatedAt sql.NullTime `db:"created_at"`
}

type User struct {
	UserPK       string       `db:"user_pk"`
	RoleID       string       `db:"role_id"`
	RoleCode     string       `db:"role_code"`
	Name         string       `db:"name"`
	Email        string       `db:"email"`
	PasswordHash string       `db:"password_hash"`
	IsActive     bool         `db:"is_active"`
	TokenVersion int          `db:"token_version"`
	CreatedAt    sql.NullTime `db:"created_at"`
	UpdatedAt    sql.NullTime `db:"updated_at"`
}

type UserRepository interface {
	GetAll(ctx context.Context, filter dto.ListRequest) ([]User, int, error)
	GetByID(ctx context.Context, id string) (User, error)
	GetByEmail(ctx context.Context, email string) (User, error)
	GetRoleByCode(ctx context.Context, roleCode string) (Role, error)
	Create(ctx context.Context, tx Transaction, user User) error
	// UpdateProfile leaves the password untouched and UpdatePassword changes
	// nothing else, so concurrent edits cannot restore an old password.
	UpdateProfile(ctx context.Context, tx Transaction, user User) error
	// UpdatePassword also ends every session that was open before the change.
	UpdatePassword(ctx context.Context, tx Transaction, id string, passwordHash string, updatedAt time.Time) error
	// LockActiveOwnerIDs locks every active owner until the transaction ends, so
	// two concurrent changes cannot remove the last one.
	LockActiveOwnerIDs(ctx context.Context, tx Transaction) ([]string, error)
}

type UserService interface {
	Index(ctx context.Context, filter dto.ListRequest) (dto.PaginatedResponse[dto.UserData], error)
	Create(ctx context.Context, auth AuthUser, req dto.CreateUserRequest) (dto.UserData, error)
	Update(ctx context.Context, auth AuthUser, req dto.UpdateUserRequest) (dto.UserData, error)
	ResetPassword(ctx context.Context, auth AuthUser, req dto.ResetPasswordRequest) error
	ChangeOwnPassword(ctx context.Context, auth AuthUser, req dto.ChangePasswordRequest) error
	// CreateFirstOwner bootstraps a new installation. It fails once any active
	// owner exists.
	CreateFirstOwner(ctx context.Context, req dto.CreateUserRequest) (dto.UserData, error)
}
