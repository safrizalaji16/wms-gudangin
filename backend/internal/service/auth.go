package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	repo          domain.AuthRepository
	auditService  domain.AuditService
	jwtSecret     string
	jwtExpiration time.Duration
}

func NewAuth(repo domain.AuthRepository, auditService domain.AuditService, jwtSecret string, jwtExpiration time.Duration) domain.AuthService {
	return &authService{repo: repo, auditService: auditService, jwtSecret: jwtSecret, jwtExpiration: jwtExpiration}
}

func (s authService) Login(ctx context.Context, req dto.LoginRequest) (dto.LoginResponse, error) {
	if s.jwtSecret == "" {
		return dto.LoginResponse{}, errors.New("JWT secret is required")
	}

	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if user.UserPK == "" || !user.IsActive {
		return dto.LoginResponse{}, util.ErrUnauthorized
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return dto.LoginResponse{}, util.ErrUnauthorized
	}

	token, err := createToken(s.jwtSecret, s.jwtExpiration, user)
	if err != nil {
		return dto.LoginResponse{}, err
	}

	return dto.LoginResponse{
		Token: token,
		User:  mapUser(user),
	}, nil
}

func (s authService) CreateUser(ctx context.Context, auth domain.AuthUser, req dto.CreateUserRequest) (dto.UserData, error) {
	role, err := s.repo.GetRoleByCode(ctx, req.RoleCode)
	if err != nil {
		return dto.UserData{}, err
	}
	if role.RolePK == "" {
		return dto.UserData{}, util.ErrNotFound
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.UserData{}, err
	}

	now := time.Now()
	user := domain.User{
		UserPK:       uuid.NewString(),
		RoleID:       role.RolePK,
		RoleCode:     role.RoleCode,
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		IsActive:     true,
		CreatedAt:    sql.NullTime{Valid: true, Time: now},
		UpdatedAt:    sql.NullTime{Valid: true, Time: now},
	}

	created, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		return dto.UserData{}, err
	}
	created.RoleCode = role.RoleCode
	if err := s.auditService.Log(ctx, nil, auth, domain.AuditCreate, "user", created.UserPK, "created user "+created.Email); err != nil {
		return dto.UserData{}, err
	}
	return mapUser(created), nil
}

func mapUser(user domain.User) dto.UserData {
	return dto.UserData{
		UserID:   user.UserPK,
		Name:     user.Name,
		Email:    user.Email,
		RoleCode: user.RoleCode,
	}
}

func ValidateToken(secret string, token string) (domain.AuthUser, error) {
	if secret == "" {
		return domain.AuthUser{}, errors.New("JWT secret is required")
	}
	return parseToken(secret, token)
}

func CanAccess(role string, allowedRoles ...string) bool {
	if role == domain.RoleOwner {
		return true
	}
	for _, allowed := range allowedRoles {
		if role == allowed {
			return true
		}
	}
	return false
}
