package domain

import (
	"backend/dto"
	"context"
	"database/sql"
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
	CreatedAt    sql.NullTime `db:"created_at"`
	UpdatedAt    sql.NullTime `db:"updated_at"`
}

type AuthUser struct {
	UserID string
	Email  string
	Role   string
}

type AuthRepository interface {
	GetUserByEmail(ctx context.Context, email string) (User, error)
	GetRoleByCode(ctx context.Context, roleCode string) (Role, error)
	CreateUser(ctx context.Context, user User) (User, error)
}

type AuthService interface {
	Login(ctx context.Context, req dto.LoginRequest) (dto.LoginResponse, error)
	CreateUser(ctx context.Context, auth AuthUser, req dto.CreateUserRequest) (dto.UserData, error)
}
