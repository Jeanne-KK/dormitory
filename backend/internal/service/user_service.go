package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"backend/internal/authz"
	"backend/internal/model"
	"backend/internal/pkg/password"
	"backend/internal/pkg/tokenhash"
	"backend/internal/repository"
)

var (
	ErrInvalidRole          = errors.New("invalid role")
	ErrCannotChangeOwnRole  = errors.New("cannot change own role")
	ErrCannotDeactivateSelf = errors.New("cannot deactivate own account")
	ErrLastAdmin            = errors.New("at least one active admin must remain")
	ErrInvalidPassword      = errors.New("invalid current password")
	ErrInvalidNewPassword   = errors.New("invalid new password")
	ErrSamePassword         = errors.New("new password must be different")
	ErrNoUpdates            = errors.New("no fields to update")
	ErrInvalidName          = errors.New("invalid name")
	ErrInvalidPhone         = errors.New("invalid phone")
)

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
	MinNameLen      = 2
	MaxNameLen      = 100
	MaxPhoneLen     = 32
	MinPasswordLen  = 8
	MaxPasswordLen  = 128
)

type UserService struct {
	users   repository.UserRepository
	refresh repository.RefreshTokenStore
	hasher  *password.Hasher
	tx      repository.TxManager
	access  authz.Access
}

func NewUserService(
	users repository.UserRepository,
	refresh repository.RefreshTokenStore,
	tx repository.TxManager,
	hasher *password.Hasher,
	access authz.Access,
) *UserService {
	return &UserService{
		users:   users,
		refresh: refresh,
		hasher:  hasher,
		tx:      tx,
		access:  access,
	}
}

type UserListResult struct {
	Users    []model.User
	Total    int64
	Page     int
	PageSize int
}

func (s *UserService) List(ctx context.Context, query, role string, isActive *bool, page, pageSize int) (*UserListResult, error) {
	page, pageSize = normalizePagination(page, pageSize)
	role = strings.TrimSpace(role)
	if role != "" {
		exists, err := s.access.RoleExists(ctx, role)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrInvalidRole
		}
	}

	users, total, err := s.users.List(ctx, repository.UserListFilter{
		Query:    strings.TrimSpace(query),
		Role:     role,
		IsActive: isActive,
		Offset:   (page - 1) * pageSize,
		Limit:    pageSize,
	})
	if err != nil {
		return nil, err
	}
	if users == nil {
		users = []model.User{}
	}
	return &UserListResult{
		Users:    users,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *UserService) GetByID(ctx context.Context, id uint) (*model.User, error) {
	user, err := s.users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, userID uint, name, phone *string) (*model.User, error) {
	if name == nil && phone == nil {
		return nil, ErrNoUpdates
	}
	if _, err := s.requirePermission(ctx, userID, authz.AccountProfileUpdate); err != nil {
		return nil, err
	}

	user, err := s.requireActiveUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := applyProfile(user, name, phone); err != nil {
		return nil, err
	}
	if err := s.users.Save(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) ChangePassword(ctx context.Context, userID uint, oldPassword, newPassword, rawRefresh string) (bool, error) {
	if err := validateNewPassword(newPassword); err != nil {
		return false, err
	}
	if oldPassword == newPassword {
		return false, ErrSamePassword
	}
	if _, err := s.requirePermission(ctx, userID, authz.AccountPasswordChange); err != nil {
		return false, err
	}

	user, err := s.requireActiveUser(ctx, userID)
	if err != nil {
		return false, err
	}

	ok, err := s.hasher.Verify(oldPassword, user.Password)
	if err != nil || !ok {
		return false, ErrInvalidPassword
	}

	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return false, err
	}

	now := time.Now()
	kept, exceptHash, err := s.currentRefreshHash(ctx, userID, rawRefresh, now)
	if err != nil {
		return false, err
	}

	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.users.UpdatePassword(txCtx, userID, hash); err != nil {
			return err
		}
		if kept {
			return s.refresh.RevokeAllForUserExcept(txCtx, userID, exceptHash, now)
		}
		return s.refresh.RevokeAllForUser(txCtx, userID, now)
	})
	if err != nil {
		return false, err
	}
	return kept, nil
}

func (s *UserService) Create(ctx context.Context, name, email, password string, phone *string) (*model.User, error) {
	name, err := normalizeName(name)
	if err != nil {
		return nil, err
	}
	phone, err = normalizePhone(phone)
	if err != nil {
		return nil, err
	}
	if err := validateNewPassword(password); err != nil {
		return nil, err
	}

	email = strings.ToLower(strings.TrimSpace(email))
	exists, err := s.users.ExistsByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrEmailTaken
	}

	hash, err := s.hasher.Hash(password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Name:     name,
		Email:    email,
		Password: hash,
		Role:     authz.SystemRoleUser,
		Phone:    phone,
		IsActive: true,
	}
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.users.Create(txCtx, user); err != nil {
			return err
		}
		return s.access.GrantRole(txCtx, user.ID, authz.SystemRoleUser)
	})
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) Update(ctx context.Context, actorID, targetID uint, name, phone *string) (*model.User, error) {
	if name == nil && phone == nil {
		return nil, ErrNoUpdates
	}
	if _, err := s.requirePermission(ctx, actorID, authz.UsersUpdate); err != nil {
		return nil, err
	}

	user, err := s.GetByID(ctx, targetID)
	if err != nil {
		return nil, err
	}
	if err := applyProfile(user, name, phone); err != nil {
		return nil, err
	}

	if err := s.users.Save(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) Deactivate(ctx context.Context, actorID, targetID uint) (*model.User, error) {
	if actorID == targetID {
		return nil, ErrCannotDeactivateSelf
	}
	if _, err := s.requirePermission(ctx, actorID, authz.UsersSetStatus); err != nil {
		return nil, err
	}

	user, err := s.GetByID(ctx, targetID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return user, nil
	}
	now := time.Now()
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.access.CheckCanDeactivate(txCtx, targetID); err != nil {
			return err
		}
		if err := s.users.SetActive(txCtx, targetID, false); err != nil {
			return err
		}
		return s.refresh.RevokeAllForUser(txCtx, targetID, now)
	})
	if err != nil {
		return nil, err
	}
	user.IsActive = false
	return user, nil
}

func (s *UserService) Activate(ctx context.Context, targetID uint) (*model.User, error) {
	user, err := s.GetByID(ctx, targetID)
	if err != nil {
		return nil, err
	}
	if user.IsActive {
		return user, nil
	}
	if err := s.users.SetActive(ctx, targetID, true); err != nil {
		return nil, err
	}
	user.IsActive = true
	return user, nil
}

func (s *UserService) ResetPassword(ctx context.Context, targetID uint, newPassword string) error {
	if err := validateNewPassword(newPassword); err != nil {
		return err
	}
	if _, err := s.GetByID(ctx, targetID); err != nil {
		return err
	}

	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return err
	}

	now := time.Now()
	return s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.users.UpdatePassword(txCtx, targetID, hash); err != nil {
			return err
		}
		return s.refresh.RevokeAllForUser(txCtx, targetID, now)
	})
}

func (s *UserService) requireActiveUser(ctx context.Context, userID uint) (*model.User, error) {
	user, err := s.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrAccountInactive
	}
	return user, nil
}

func (s *UserService) currentRefreshHash(ctx context.Context, userID uint, rawRefresh string, now time.Time) (bool, string, error) {
	if rawRefresh == "" {
		return false, "", nil
	}
	hash := tokenhash.SHA256Hex(rawRefresh)
	stored, err := s.refresh.FindValidByHash(ctx, hash, now)
	if err != nil {
		return false, "", err
	}
	if stored != nil && stored.UserID == userID {
		return true, hash, nil
	}
	return false, "", nil
}

func (s *UserService) requirePermission(ctx context.Context, userID uint, permission string) (*authz.Actor, error) {
	actor, err := s.access.Actor(ctx, userID)
	if err != nil {
		return nil, err
	}
	if actor == nil {
		return nil, ErrUserNotFound
	}
	if !actor.Active {
		return nil, ErrAccountInactive
	}
	if !actor.Can(permission) {
		return nil, authz.ErrForbidden
	}
	return actor, nil
}

func applyProfile(user *model.User, name, phone *string) error {
	if name != nil {
		n, err := normalizeName(*name)
		if err != nil {
			return err
		}
		user.Name = n
	}
	if phone != nil {
		p, err := normalizePhone(phone)
		if err != nil {
			return err
		}
		user.Phone = p
	}
	return nil
}

func normalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if len(name) < MinNameLen || len(name) > MaxNameLen {
		return "", ErrInvalidName
	}
	return name, nil
}

func normalizePhone(phone *string) (*string, error) {
	if phone == nil {
		return nil, nil
	}
	v := strings.TrimSpace(*phone)
	if v == "" {
		return nil, nil
	}
	if len(v) > MaxPhoneLen {
		return nil, ErrInvalidPhone
	}
	return &v, nil
}

func validateNewPassword(password string) error {
	if len(password) < MinPasswordLen || len(password) > MaxPasswordLen {
		return ErrInvalidNewPassword
	}
	return nil
}

func normalizePagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = DefaultPage
	}
	if pageSize < 1 {
		pageSize = DefaultPageSize
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}
	return page, pageSize
}
