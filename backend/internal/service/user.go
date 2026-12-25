package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	users        domain.UserRepository
	transactions domain.TransactionManager
	auditService domain.AuditService
}

func NewUser(users domain.UserRepository, transactions domain.TransactionManager, auditService domain.AuditService) domain.UserService {
	return &userService{users: users, transactions: transactions, auditService: auditService}
}

func (s userService) Index(ctx context.Context, filter dto.ListRequest) (dto.PaginatedResponse[dto.UserData], error) {
	users, total, err := s.users.GetAll(ctx, filter)
	if err != nil {
		return dto.PaginatedResponse[dto.UserData]{}, err
	}
	items := make([]dto.UserData, 0, len(users))
	for _, user := range users {
		items = append(items, mapUser(user))
	}
	return dto.NewPaginatedResponse(items, filter.Page, filter.Limit, total), nil
}

func (s userService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateUserRequest) (dto.UserData, error) {
	if auth.Role != domain.RoleOwner {
		return dto.UserData{}, util.ErrForbidden
	}
	user, err := s.newUser(ctx, req)
	if err != nil {
		return dto.UserData{}, err
	}
	err = inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.users.Create(ctx, tx, user); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditCreate, "user", user.UserPK, "Membuat pengguna "+user.Email)
	})
	if err != nil {
		return dto.UserData{}, err
	}
	return mapUser(user), nil
}

func (s userService) CreateFirstOwner(ctx context.Context, req dto.CreateUserRequest) (dto.UserData, error) {
	req.RoleCode = domain.RoleOwner
	user, err := s.newUser(ctx, req)
	if err != nil {
		return dto.UserData{}, err
	}
	err = inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		owners, err := s.users.LockActiveOwnerIDs(ctx, tx)
		if err != nil {
			return err
		}
		if len(owners) > 0 {
			return util.Conflict("Sudah ada OWNER aktif. Buat pengguna lain dari aplikasi")
		}
		if err := s.users.Create(ctx, tx, user); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, domain.AuthUser{}, domain.AuditCreate, "user", user.UserPK, "Membuat OWNER pertama "+user.Email)
	})
	if err != nil {
		return dto.UserData{}, err
	}
	return mapUser(user), nil
}

func (s userService) Update(ctx context.Context, auth domain.AuthUser, req dto.UpdateUserRequest) (dto.UserData, error) {
	if auth.Role != domain.RoleOwner {
		return dto.UserData{}, util.ErrForbidden
	}
	name, err := requireText(req.Name, "Nama")
	if err != nil {
		return dto.UserData{}, err
	}
	user, err := s.find(ctx, req.UserID)
	if err != nil {
		return dto.UserData{}, err
	}
	role, err := s.findRole(ctx, req.RoleCode)
	if err != nil {
		return dto.UserData{}, err
	}
	losesOwnerAccess := user.RoleCode == domain.RoleOwner && user.IsActive && (role.RoleCode != domain.RoleOwner || !req.IsActive)
	if losesOwnerAccess && user.UserPK == auth.UserID {
		return dto.UserData{}, util.Conflict("Anda tidak dapat menonaktifkan atau menurunkan role akun sendiri")
	}

	user.Name = name
	user.RoleID = role.RolePK
	user.RoleCode = role.RoleCode
	user.IsActive = req.IsActive
	user.UpdatedAt = sql.NullTime{Valid: true, Time: time.Now()}
	err = inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if losesOwnerAccess {
			owners, err := s.users.LockActiveOwnerIDs(ctx, tx)
			if err != nil {
				return err
			}
			if len(owners) <= 1 {
				return util.Conflict("Minimal harus ada satu OWNER aktif")
			}
		}
		if err := s.users.UpdateProfile(ctx, tx, user); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditUpdate, "user", user.UserPK, describeUserUpdate(user))
	})
	if err != nil {
		return dto.UserData{}, err
	}
	return mapUser(user), nil
}

func (s userService) ResetPassword(ctx context.Context, auth domain.AuthUser, req dto.ResetPasswordRequest) error {
	if auth.Role != domain.RoleOwner {
		return util.ErrForbidden
	}
	user, err := s.find(ctx, req.UserID)
	if err != nil {
		return err
	}
	return s.savePassword(ctx, auth, user, req.Password, "Mereset password pengguna "+user.Email)
}

func (s userService) ChangeOwnPassword(ctx context.Context, auth domain.AuthUser, req dto.ChangePasswordRequest) error {
	user, err := s.find(ctx, auth.UserID)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)) != nil {
		return util.Invalid("Password saat ini salah")
	}
	if req.CurrentPassword == req.NewPassword {
		return util.Invalid("Password baru harus berbeda dari password saat ini")
	}
	return s.savePassword(ctx, auth, user, req.NewPassword, "Mengganti password sendiri")
}

func (s userService) savePassword(ctx context.Context, auth domain.AuthUser, user domain.User, password string, description string) error {
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	return inTransaction(ctx, s.transactions, func(tx domain.Transaction) error {
		if err := s.users.UpdatePassword(ctx, tx, user.UserPK, hash, time.Now()); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditUpdate, "user", user.UserPK, description)
	})
}

func (s userService) newUser(ctx context.Context, req dto.CreateUserRequest) (domain.User, error) {
	name, err := requireText(req.Name, "Nama")
	if err != nil {
		return domain.User{}, err
	}
	role, err := s.findRole(ctx, req.RoleCode)
	if err != nil {
		return domain.User{}, err
	}
	hash, err := hashPassword(req.Password)
	if err != nil {
		return domain.User{}, err
	}
	now := sql.NullTime{Valid: true, Time: time.Now()}
	return domain.User{
		UserPK:       uuid.NewString(),
		RoleID:       role.RolePK,
		RoleCode:     role.RoleCode,
		Name:         name,
		Email:        normalizeEmail(req.Email),
		PasswordHash: hash,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

func (s userService) find(ctx context.Context, id string) (domain.User, error) {
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return domain.User{}, err
	}
	if user.UserPK == "" {
		return domain.User{}, util.NotFound("Pengguna tidak ditemukan")
	}
	return user, nil
}

func (s userService) findRole(ctx context.Context, code string) (domain.Role, error) {
	role, err := s.users.GetRoleByCode(ctx, code)
	if err != nil {
		return domain.Role{}, err
	}
	if role.RolePK == "" {
		return domain.Role{}, util.NotFound("Role tidak ditemukan")
	}
	return role, nil
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		return "", util.Invalid("Password terlalu panjang, maksimal 72 byte")
	}
	return string(hash), err
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func describeUserUpdate(user domain.User) string {
	status := "aktif"
	if !user.IsActive {
		status = "nonaktif"
	}
	return "Mengubah pengguna " + user.Email + " (" + user.RoleCode + ", " + status + ")"
}

func mapUser(user domain.User) dto.UserData {
	return dto.UserData{
		UserID:    user.UserPK,
		Name:      user.Name,
		Email:     user.Email,
		RoleCode:  user.RoleCode,
		IsActive:  user.IsActive,
		CreatedAt: dto.Timestamp(user.CreatedAt),
		UpdatedAt: dto.Timestamp(user.UpdatedAt),
	}
}
