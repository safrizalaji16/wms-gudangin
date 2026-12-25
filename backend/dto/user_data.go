package dto

type UserData struct {
	UserID    string    `json:"userId"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	RoleCode  string    `json:"roleCode"`
	IsActive  bool      `json:"isActive"`
	CreatedAt Timestamp `json:"createdAt"`
	UpdatedAt Timestamp `json:"updatedAt"`
}

// Passwords are capped at 72 bytes because bcrypt ignores anything beyond that.
type CreateUserRequest struct {
	Name     string `json:"name" validate:"required,max=255"`
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=8,max=72"`
	RoleCode string `json:"roleCode" validate:"required,oneof=OWNER ADMIN WAREHOUSE_STAFF"`
}

type UpdateUserRequest struct {
	UserID   string `json:"-"`
	Name     string `json:"name" validate:"required,max=255"`
	RoleCode string `json:"roleCode" validate:"required,oneof=OWNER ADMIN WAREHOUSE_STAFF"`
	IsActive bool   `json:"isActive"`
}

type ResetPasswordRequest struct {
	UserID   string `json:"-"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}
