package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"slices"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	users         domain.UserRepository
	jwtSecret     string
	jwtExpiration time.Duration
}

func NewAuth(users domain.UserRepository, jwtSecret string, jwtExpiration time.Duration) domain.AuthService {
	return &authService{users: users, jwtSecret: jwtSecret, jwtExpiration: jwtExpiration}
}

// unknownUserHash is compared when no account matches, so response times do not
// reveal which email addresses exist.
var unknownUserHash, _ = bcrypt.GenerateFromPassword([]byte("unknown user"), bcrypt.DefaultCost)

func (s authService) Login(ctx context.Context, req dto.LoginRequest) (dto.LoginResponse, error) {
	user, err := s.users.GetByEmail(ctx, normalizeEmail(req.Email))
	if err != nil {
		return dto.LoginResponse{}, err
	}
	hash := unknownUserHash
	if user.UserPK != "" {
		hash = []byte(user.PasswordHash)
	}
	passwordMatches := bcrypt.CompareHashAndPassword(hash, []byte(req.Password)) == nil
	if user.UserPK == "" || !user.IsActive || !passwordMatches {
		return dto.LoginResponse{}, util.Unauthorized("Email atau password salah")
	}

	token, err := createToken(s.jwtSecret, s.jwtExpiration, user)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	return dto.LoginResponse{Token: token, User: mapUser(user)}, nil
}

func (s authService) Authenticate(ctx context.Context, token string) (domain.AuthUser, error) {
	claims, err := parseToken(s.jwtSecret, token)
	if err != nil {
		return domain.AuthUser{}, util.ErrUnauthorized
	}
	user, err := s.users.GetByID(ctx, claims.UserID)
	if err != nil {
		return domain.AuthUser{}, err
	}
	if user.UserPK == "" || !user.IsActive || user.TokenVersion != claims.TokenVersion {
		return domain.AuthUser{}, util.ErrUnauthorized
	}
	return domain.AuthUser{UserID: user.UserPK, Name: user.Name, Email: user.Email, Role: user.RoleCode}, nil
}

func (s authService) Profile(ctx context.Context, auth domain.AuthUser) (dto.UserData, error) {
	user, err := s.users.GetByID(ctx, auth.UserID)
	if err != nil {
		return dto.UserData{}, err
	}
	if user.UserPK == "" {
		return dto.UserData{}, util.ErrUnauthorized
	}
	return mapUser(user), nil
}

func CanAccess(role string, allowedRoles ...string) bool {
	return role == domain.RoleOwner || slices.Contains(allowedRoles, role)
}
