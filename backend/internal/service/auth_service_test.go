package service

import (
	"context"
	"testing"
	"time"

	"backend/internal/config"
	"backend/internal/model"
	"backend/internal/pkg/password"
	"backend/internal/pkg/tokenhash"
	"backend/internal/repository"
)

type loginTestUserRepo struct {
	user            *model.User
	lastLoginAt     *time.Time
	lastLoginUserID uint
}

func (r *loginTestUserRepo) Create(context.Context, *model.User) error { return nil }
func (r *loginTestUserRepo) FindByEmail(context.Context, string) (*model.User, error) {
	return r.user, nil
}
func (r *loginTestUserRepo) FindByID(context.Context, uint) (*model.User, error) {
	return r.user, nil
}
func (r *loginTestUserRepo) ExistsByEmail(context.Context, string) (bool, error) {
	return false, nil
}
func (r *loginTestUserRepo) List(context.Context, repository.UserListFilter) ([]model.User, int64, error) {
	return nil, 0, nil
}
func (r *loginTestUserRepo) Save(context.Context, *model.User) error            { return nil }
func (r *loginTestUserRepo) UpdatePassword(context.Context, uint, string) error { return nil }
func (r *loginTestUserRepo) SetActive(context.Context, uint, bool) error        { return nil }
func (r *loginTestUserRepo) CountActiveAdmins(context.Context) (int64, error)   { return 0, nil }
func (r *loginTestUserRepo) UpdateLastLoginAt(_ context.Context, id uint, at time.Time) error {
	r.lastLoginUserID = id
	ts := at
	r.lastLoginAt = &ts
	return nil
}

var _ repository.UserRepository = (*loginTestUserRepo)(nil)

func testHasher(t *testing.T) *password.Hasher {
	t.Helper()
	return password.NewHasher(config.Argon2Config{
		MemoryKiB:  8 * 1024,
		Iterations: 1,
		Threads:    1,
		SaltLength: 16,
		KeyLength:  16,
	})
}

func TestLoginRejectsInactiveUser(t *testing.T) {
	hasher := testHasher(t)
	hash, err := hasher.Hash("password123")
	if err != nil {
		t.Fatal(err)
	}

	repo := &loginTestUserRepo{
		user: &model.User{
			ID:       1,
			Email:    "user@example.com",
			Password: hash,
			Role:     model.RoleUser,
			IsActive: false,
		},
	}
	svc := &AuthService{users: repo, hasher: hasher}

	_, err = svc.Login(context.Background(), "user@example.com", "password123", SessionMeta{})
	if err != ErrAccountInactive {
		t.Fatalf("error: got %v", err)
	}
	if repo.lastLoginAt != nil {
		t.Fatal("last_login_at should not be updated for an inactive user")
	}
}

func TestLoginSetsLastLoginAt(t *testing.T) {
	hasher := testHasher(t)
	hash, err := hasher.Hash("password123")
	if err != nil {
		t.Fatal(err)
	}

	repo := &loginTestUserRepo{
		user: &model.User{
			ID:       2,
			Email:    "user@example.com",
			Password: hash,
			Role:     model.RoleUser,
			IsActive: true,
		},
	}
	svc := &AuthService{users: repo, hasher: hasher}

	_, err = svc.authenticateForLogin(context.Background(), "user@example.com", "password123")
	if err != nil {
		t.Fatalf("authenticateForLogin: %v", err)
	}
	if repo.lastLoginUserID != 2 || repo.lastLoginAt == nil {
		t.Fatal("expected last_login_at to be stored")
	}
	if time.Since(*repo.lastLoginAt) > time.Minute {
		t.Fatalf("last_login_at too old: %v", repo.lastLoginAt)
	}
}

func TestGetUserByIDRejectsInactive(t *testing.T) {
	repo := &loginTestUserRepo{
		user: &model.User{ID: 3, Role: model.RoleAdmin, IsActive: false},
	}
	svc := &AuthService{users: repo}

	_, err := svc.GetUserByID(context.Background(), 3)
	if err != ErrAccountInactive {
		t.Fatalf("error: got %v", err)
	}
}

type logoutTestRefresh struct {
	valid      *model.RefreshToken
	revokedID  uint
	revokedAll uint
}

func (r *logoutTestRefresh) Create(context.Context, *model.RefreshToken) error { return nil }
func (r *logoutTestRefresh) FindValidByHash(_ context.Context, hash string, _ time.Time) (*model.RefreshToken, error) {
	if r.valid != nil && r.valid.TokenHash == hash {
		return r.valid, nil
	}
	return nil, nil
}
func (r *logoutTestRefresh) RevokeByID(_ context.Context, id uint, _ time.Time) error {
	r.revokedID = id
	return nil
}
func (r *logoutTestRefresh) RevokeAllForUser(_ context.Context, userID uint, _ time.Time) error {
	r.revokedAll = userID
	return nil
}
func (r *logoutTestRefresh) RevokeAllForUserExcept(context.Context, uint, string, time.Time) error {
	return nil
}

var _ repository.RefreshTokenStore = (*logoutTestRefresh)(nil)

func TestLogoutRevokesOnlyCurrentSession(t *testing.T) {
	raw := "current-refresh"
	refresh := &logoutTestRefresh{
		valid: &model.RefreshToken{ID: 9, UserID: 1, TokenHash: tokenhash.SHA256Hex(raw)},
	}
	svc := &AuthService{refresh: refresh}

	if err := svc.Logout(context.Background(), 1, raw); err != nil {
		t.Fatal(err)
	}
	if refresh.revokedID != 9 {
		t.Fatalf("revoked id: %d", refresh.revokedID)
	}
	if refresh.revokedAll != 0 {
		t.Fatal("should not revoke every session when the current refresh cookie is valid")
	}
}

func TestLogoutRevokesAllWithoutRefreshCookie(t *testing.T) {
	refresh := &logoutTestRefresh{}
	svc := &AuthService{refresh: refresh}

	if err := svc.Logout(context.Background(), 4, ""); err != nil {
		t.Fatal(err)
	}
	if refresh.revokedAll != 4 {
		t.Fatalf("revoked all: %d", refresh.revokedAll)
	}
	if refresh.revokedID != 0 {
		t.Fatal("should not revoke a single token when no cookie is present")
	}
}
