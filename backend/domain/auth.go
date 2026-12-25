package domain

import (
	"backend/dto"
	"context"
)

type AuthUser struct {
	UserID string
	Name   string
	Email  string
	Role   string
}

type AuthService interface {
	Login(ctx context.Context, req dto.LoginRequest) (dto.LoginResponse, error)
	// Authenticate resolves a bearer token to its current user. Tokens of
	// deactivated users, or issued before a password change, are rejected.
	Authenticate(ctx context.Context, token string) (AuthUser, error)
	Profile(ctx context.Context, auth AuthUser) (dto.UserData, error)
}
