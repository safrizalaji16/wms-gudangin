package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const testPassword = "secret-password"

type fakeUserRepository struct {
	users map[string]domain.User
	roles map[string]domain.Role
}

func newFakeUserRepository(users ...domain.User) *fakeUserRepository {
	repo := &fakeUserRepository{users: map[string]domain.User{}, roles: map[string]domain.Role{}}
	for _, code := range []string{domain.RoleOwner, domain.RoleAdmin, domain.RoleWarehouseStaff} {
		repo.roles[code] = domain.Role{RolePK: "role-" + code, RoleCode: code}
	}
	for _, user := range users {
		repo.users[user.UserPK] = user
	}
	return repo
}

func (r *fakeUserRepository) GetAll(context.Context, dto.ListRequest) ([]domain.User, int, error) {
	var result []domain.User
	for _, user := range r.users {
		result = append(result, user)
	}
	return result, len(result), nil
}

func (r *fakeUserRepository) GetByID(_ context.Context, id string) (domain.User, error) {
	return r.users[id], nil
}

func (r *fakeUserRepository) GetByEmail(_ context.Context, email string) (domain.User, error) {
	for _, user := range r.users {
		if strings.EqualFold(user.Email, email) {
			return user, nil
		}
	}
	return domain.User{}, nil
}

func (r *fakeUserRepository) GetRoleByCode(_ context.Context, code string) (domain.Role, error) {
	return r.roles[code], nil
}

func (r *fakeUserRepository) Create(_ context.Context, _ domain.Transaction, user domain.User) error {
	r.users[user.UserPK] = user
	return nil
}

func (r *fakeUserRepository) UpdateProfile(_ context.Context, _ domain.Transaction, user domain.User) error {
	r.users[user.UserPK] = user
	return nil
}

func (r *fakeUserRepository) UpdatePassword(_ context.Context, _ domain.Transaction, id string, hash string, _ time.Time) error {
	user := r.users[id]
	user.PasswordHash = hash
	user.TokenVersion++
	r.users[id] = user
	return nil
}

func (r *fakeUserRepository) LockActiveOwnerIDs(context.Context, domain.Transaction) ([]string, error) {
	var ids []string
	for id, user := range r.users {
		if user.IsActive && user.RoleCode == domain.RoleOwner {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids, nil
}

func newTestUser(t *testing.T, id string, role string) domain.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return domain.User{
		UserPK: id, Name: id, Email: id + "@example.com", PasswordHash: string(hash),
		RoleID: "role-" + role, RoleCode: role, IsActive: true,
	}
}

func login(t *testing.T, service domain.AuthService, email string) string {
	t.Helper()
	res, err := service.Login(context.Background(), dto.LoginRequest{Email: email, Password: testPassword})
	if err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
	if res.Token == "" {
		t.Fatal("expected token")
	}
	return res.Token
}

func TestLoginSuccessAndTokenAuthentication(t *testing.T) {
	service := NewAuth(newFakeUserRepository(newTestUser(t, "owner", domain.RoleOwner)), "test-secret", time.Hour)

	authUser, err := service.Authenticate(context.Background(), login(t, service, " OWNER@example.com "))
	if err != nil {
		t.Fatalf("Authenticate returned error: %v", err)
	}
	if authUser.UserID != "owner" || authUser.Role != domain.RoleOwner {
		t.Fatalf("unexpected auth user: %+v", authUser)
	}
}

func TestLoginFailuresLookTheSame(t *testing.T) {
	inactive := newTestUser(t, "inactive", domain.RoleAdmin)
	inactive.IsActive = false
	service := NewAuth(newFakeUserRepository(newTestUser(t, "owner", domain.RoleOwner), inactive), "test-secret", time.Hour)

	messages := map[string]bool{}
	for name, req := range map[string]dto.LoginRequest{
		"wrong password": {Email: "owner@example.com", Password: "wrong"},
		"unknown email":  {Email: "nobody@example.com", Password: testPassword},
		"inactive user":  {Email: "inactive@example.com", Password: testPassword},
	} {
		_, err := service.Login(context.Background(), req)
		if !errors.Is(err, util.ErrUnauthorized) {
			t.Fatalf("%s: expected unauthorized error, got %v", name, err)
		}
		messages[err.Error()] = true
	}
	if len(messages) != 1 {
		t.Fatalf("failed logins reveal the reason: %v", messages)
	}
}

func TestAuthenticateRejectsInvalidTokens(t *testing.T) {
	repo := newFakeUserRepository(newTestUser(t, "owner", domain.RoleOwner))
	service := NewAuth(repo, "test-secret", time.Hour)
	token := login(t, service, "owner@example.com")
	expired, err := createToken("test-secret", -time.Minute, repo.users["owner"])
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := createToken("other-secret", time.Hour, repo.users["owner"])
	if err != nil {
		t.Fatal(err)
	}
	for name, candidate := range map[string]string{
		"malformed": "abc", "tampered": token + "x", "expired": expired, "signed with another secret": foreign,
	} {
		if _, err := service.Authenticate(context.Background(), candidate); !errors.Is(err, util.ErrUnauthorized) {
			t.Errorf("%s token: expected unauthorized, got %v", name, err)
		}
	}
}

func TestAuthenticateFollowsCurrentUserState(t *testing.T) {
	repo := newFakeUserRepository(newTestUser(t, "admin", domain.RoleAdmin))
	service := NewAuth(repo, "test-secret", time.Hour)
	token := login(t, service, "admin@example.com")

	user := repo.users["admin"]
	user.RoleCode = domain.RoleWarehouseStaff
	repo.users["admin"] = user
	authUser, err := service.Authenticate(context.Background(), token)
	if err != nil || authUser.Role != domain.RoleWarehouseStaff {
		t.Fatalf("a role change must apply to open sessions, got %+v, %v", authUser, err)
	}

	user.IsActive = false
	repo.users["admin"] = user
	if _, err := service.Authenticate(context.Background(), token); !errors.Is(err, util.ErrUnauthorized) {
		t.Fatalf("a deactivated user must lose access, got %v", err)
	}
}

func TestTokensRequireASecret(t *testing.T) {
	service := NewAuth(newFakeUserRepository(newTestUser(t, "owner", domain.RoleOwner)), "", time.Hour)
	if _, err := service.Login(context.Background(), dto.LoginRequest{Email: "owner@example.com", Password: testPassword}); err == nil {
		t.Fatal("login must fail without a JWT secret")
	}
	if _, err := service.Authenticate(context.Background(), "a.b.c"); err == nil {
		t.Fatal("authentication must fail without a JWT secret")
	}
}
