package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

var ownerSession = domain.AuthUser{UserID: "owner", Role: domain.RoleOwner}

func TestOnlyOwnerCanManageUsers(t *testing.T) {
	for _, role := range []string{domain.RoleAdmin, domain.RoleWarehouseStaff, ""} {
		t.Run(role, func(t *testing.T) {
			service := NewUser(newFakeUserRepository(newTestUser(t, "staff", domain.RoleWarehouseStaff)), &fakeTransactionManager{}, &noopAuditService{})
			auth := domain.AuthUser{UserID: "someone", Role: role}
			_, createErr := service.Create(context.Background(), auth, dto.CreateUserRequest{Name: "Admin", Email: "admin@example.com", Password: testPassword, RoleCode: domain.RoleAdmin})
			_, updateErr := service.Update(context.Background(), auth, dto.UpdateUserRequest{UserID: "staff", Name: "X", RoleCode: domain.RoleOwner, IsActive: true})
			resetErr := service.ResetPassword(context.Background(), auth, dto.ResetPasswordRequest{UserID: "staff", Password: "new-password"})
			for _, err := range []error{createErr, updateErr, resetErr} {
				if !errors.Is(err, util.ErrForbidden) {
					t.Fatalf("expected forbidden, got %v", err)
				}
			}
		})
	}
}

func TestUserCreationNormalizesEmailAndAudits(t *testing.T) {
	repo := newFakeUserRepository()
	auditRepo := &fakeAuditRepository{}
	service := NewUser(repo, &fakeTransactionManager{}, &fakeAuditService{repo: auditRepo})

	user, err := service.Create(context.Background(), ownerSession, dto.CreateUserRequest{
		Name: " Admin ", Email: " Admin@Example.com ", Password: testPassword, RoleCode: domain.RoleAdmin,
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if user.UserID == "" || user.Email != "admin@example.com" || user.Name != "Admin" || !user.IsActive {
		t.Fatalf("unexpected user: %+v", user)
	}
	if stored := repo.users[user.UserID]; stored.PasswordHash == "" || strings.Contains(stored.PasswordHash, testPassword) {
		t.Fatal("password must be stored as a hash")
	}
	if len(auditRepo.logs) != 1 || auditRepo.logs[0].Action != domain.AuditCreate || auditRepo.logs[0].EntityType != "user" {
		t.Fatalf("unexpected user audit logs: %+v", auditRepo.logs)
	}
	if auditRepo.logs[0].UserID.String != "owner" {
		t.Fatalf("expected acting user in audit log, got %+v", auditRepo.logs[0])
	}
}

func TestOwnerCannotLoseLastOwnerAccess(t *testing.T) {
	demote := dto.UpdateUserRequest{Name: "Owner", RoleCode: domain.RoleAdmin, IsActive: true}
	deactivate := dto.UpdateUserRequest{Name: "Owner", RoleCode: domain.RoleOwner, IsActive: false}

	for name, req := range map[string]dto.UpdateUserRequest{"demote": demote, "deactivate": deactivate} {
		t.Run(name, func(t *testing.T) {
			repo := newFakeUserRepository(newTestUser(t, "owner", domain.RoleOwner))
			service := NewUser(repo, &fakeTransactionManager{}, &noopAuditService{})

			req.UserID = "owner"
			if _, err := service.Update(context.Background(), ownerSession, req); !errors.Is(err, util.ErrConflict) {
				t.Fatalf("own account: expected conflict, got %v", err)
			}
			// Another owner's session may be stale: the last active owner stays.
			other := domain.AuthUser{UserID: "former-owner", Role: domain.RoleOwner}
			if _, err := service.Update(context.Background(), other, req); !errors.Is(err, util.ErrConflict) {
				t.Fatalf("last owner: expected conflict, got %v", err)
			}
			if user := repo.users["owner"]; user.RoleCode != domain.RoleOwner || !user.IsActive {
				t.Fatalf("last owner was changed: %+v", user)
			}

			repo.users["second"] = newTestUser(t, "second", domain.RoleOwner)
			req.UserID = "second"
			if _, err := service.Update(context.Background(), ownerSession, req); err != nil {
				t.Fatalf("a second owner can be changed, got %v", err)
			}
		})
	}
}

func TestPasswordChangeEndsOpenSessions(t *testing.T) {
	repo := newFakeUserRepository(newTestUser(t, "admin", domain.RoleAdmin))
	users := NewUser(repo, &fakeTransactionManager{}, &noopAuditService{})
	auth := NewAuth(repo, "test-secret", time.Hour)
	token := login(t, auth, "admin@example.com")
	session := domain.AuthUser{UserID: "admin", Role: domain.RoleAdmin}

	for name, req := range map[string]dto.ChangePasswordRequest{
		"wrong current password": {CurrentPassword: "wrong", NewPassword: "another-password"},
		"unchanged password":     {CurrentPassword: testPassword, NewPassword: testPassword},
		"longer than bcrypt":     {CurrentPassword: testPassword, NewPassword: strings.Repeat("é", 40)},
	} {
		if err := users.ChangeOwnPassword(context.Background(), session, req); !errors.Is(err, util.ErrInvalid) {
			t.Fatalf("%s: expected invalid, got %v", name, err)
		}
	}
	if err := users.ChangeOwnPassword(context.Background(), session, dto.ChangePasswordRequest{CurrentPassword: testPassword, NewPassword: "another-password"}); err != nil {
		t.Fatalf("ChangeOwnPassword returned error: %v", err)
	}
	if _, err := auth.Authenticate(context.Background(), token); !errors.Is(err, util.ErrUnauthorized) {
		t.Fatalf("old session must end after a password change, got %v", err)
	}
	if _, err := auth.Login(context.Background(), dto.LoginRequest{Email: "admin@example.com", Password: "another-password"}); err != nil {
		t.Fatalf("login with the new password failed: %v", err)
	}
}

func TestCreateFirstOwnerOnlyWorksOnce(t *testing.T) {
	repo := newFakeUserRepository()
	service := NewUser(repo, &fakeTransactionManager{}, &noopAuditService{})
	req := dto.CreateUserRequest{Name: "Pemilik", Email: "pemilik@example.com", Password: testPassword}

	owner, err := service.CreateFirstOwner(context.Background(), req)
	if err != nil || owner.RoleCode != domain.RoleOwner {
		t.Fatalf("expected first owner, got %+v, %v", owner, err)
	}
	req.Email = "kedua@example.com"
	if _, err := service.CreateFirstOwner(context.Background(), req); !errors.Is(err, util.ErrConflict) {
		t.Fatalf("expected conflict for a second bootstrap, got %v", err)
	}
	if len(repo.users) != 1 {
		t.Fatalf("expected one user, got %d", len(repo.users))
	}
}

func TestUserChangeRollsBackWhenAuditFails(t *testing.T) {
	transactions := &fakeTransactionManager{}
	service := NewUser(newFakeUserRepository(), transactions, &fakeAuditService{repo: &fakeAuditRepository{fail: true}})
	_, err := service.Create(context.Background(), ownerSession, dto.CreateUserRequest{Name: "A", Email: "a@example.com", Password: testPassword, RoleCode: domain.RoleAdmin})
	if err == nil || transactions.tx.committed || !transactions.tx.rolledBack {
		t.Fatalf("expected rollback, got err=%v tx=%+v", err, transactions.tx)
	}
}
