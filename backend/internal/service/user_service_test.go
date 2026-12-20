package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/pkg/tokenhash"
	"backend/internal/repository"
)

type userSvcRepo struct {
	byID         map[uint]*model.User
	existsEmail  bool
	listFilter   repository.UserListFilter
	listUsers    []model.User
	listTotal    int64
	activeAdmins int64
	created      *model.User
	passwordByID map[uint]string
	activeByID   map[uint]bool
}

func (r *userSvcRepo) Create(_ context.Context, user *model.User) error {
	r.created = user
	if user.ID == 0 {
		user.ID = 99
	}
	return nil
}
func (r *userSvcRepo) FindByEmail(context.Context, string) (*model.User, error) {
	return nil, nil
}
func (r *userSvcRepo) FindByID(_ context.Context, id uint) (*model.User, error) {
	u := r.byID[id]
	if u == nil {
		return nil, nil
	}
	cp := *u
	if u.Phone != nil {
		p := *u.Phone
		cp.Phone = &p
	}
	return &cp, nil
}
func (r *userSvcRepo) ExistsByEmail(context.Context, string) (bool, error) {
	return r.existsEmail, nil
}
func (r *userSvcRepo) List(_ context.Context, filter repository.UserListFilter) ([]model.User, int64, error) {
	r.listFilter = filter
	return r.listUsers, r.listTotal, nil
}
func (r *userSvcRepo) Save(_ context.Context, user *model.User) error {
	r.byID[user.ID] = user
	return nil
}
func (r *userSvcRepo) UpdatePassword(_ context.Context, id uint, hash string) error {
	if r.passwordByID == nil {
		r.passwordByID = map[uint]string{}
	}
	r.passwordByID[id] = hash
	if u := r.byID[id]; u != nil {
		u.Password = hash
	}
	return nil
}
func (r *userSvcRepo) SetActive(_ context.Context, id uint, active bool) error {
	if r.activeByID == nil {
		r.activeByID = map[uint]bool{}
	}
	r.activeByID[id] = active
	if u := r.byID[id]; u != nil {
		u.IsActive = active
	}
	return nil
}
func (r *userSvcRepo) CountActiveAdmins(context.Context) (int64, error) {
	return r.activeAdmins, nil
}
func (r *userSvcRepo) UpdateLastLoginAt(context.Context, uint, time.Time) error {
	return nil
}

var _ repository.UserRepository = (*userSvcRepo)(nil)

type userSvcRefresh struct {
	valid         *model.RefreshToken
	revokedAll    uint
	revokedExcept string
	revokedUser   uint
}

func (r *userSvcRefresh) Create(context.Context, *model.RefreshToken) error { return nil }
func (r *userSvcRefresh) FindValidByHash(_ context.Context, hash string, _ time.Time) (*model.RefreshToken, error) {
	if r.valid != nil && r.valid.TokenHash == hash {
		return r.valid, nil
	}
	return nil, nil
}
func (r *userSvcRefresh) RevokeByID(context.Context, uint, time.Time) error { return nil }
func (r *userSvcRefresh) RevokeAllForUser(_ context.Context, userID uint, _ time.Time) error {
	r.revokedAll = userID
	r.revokedUser = userID
	return nil
}
func (r *userSvcRefresh) RevokeAllForUserExcept(_ context.Context, userID uint, exceptHash string, _ time.Time) error {
	r.revokedExcept = exceptHash
	r.revokedUser = userID
	return nil
}

var _ repository.RefreshTokenStore = (*userSvcRefresh)(nil)

type nopTx struct{}

func (nopTx) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func testUserService(t *testing.T, repo *userSvcRepo, refresh *userSvcRefresh) *UserService {
	t.Helper()
	if refresh == nil {
		refresh = &userSvcRefresh{}
	}
	return NewUserService(repo, refresh, nopTx{}, testHasher(t), newLegacyTestAccess(repo))
}

func activeUser(id uint, role, passwordHash string) *model.User {
	return &model.User{ID: id, Name: "User", Email: "u@example.com", Role: role, Password: passwordHash, IsActive: true}
}

func TestListRejectsInvalidRole(t *testing.T) {
	svc := testUserService(t, &userSvcRepo{}, nil)
	_, err := svc.List(context.Background(), "", "superadmin", nil, 1, 20)
	if !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("err: %v", err)
	}
}

func TestListPassesFiltersAndPagination(t *testing.T) {
	repo := &userSvcRepo{
		listUsers: []model.User{*activeUser(1, model.RoleOwner, "")},
		listTotal: 11,
	}
	svc := testUserService(t, repo, nil)
	active := false
	result, err := svc.List(context.Background(), "  Ann  ", model.RoleOwner, &active, 2, 5)
	if err != nil {
		t.Fatal(err)
	}
	if result.Total != 11 || result.Page != 2 || result.PageSize != 5 {
		t.Fatalf("result: %+v", result)
	}
	if repo.listFilter.Query != "Ann" || repo.listFilter.Role != model.RoleOwner || repo.listFilter.Offset != 5 || repo.listFilter.Limit != 5 {
		t.Fatalf("filter: %+v", repo.listFilter)
	}
	if repo.listFilter.IsActive == nil || *repo.listFilter.IsActive {
		t.Fatal("expected is_active=false")
	}
}

func TestListClampsPageSize(t *testing.T) {
	repo := &userSvcRepo{}
	svc := testUserService(t, repo, nil)
	result, err := svc.List(context.Background(), "", "", nil, 0, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if result.Page != DefaultPage || result.PageSize != MaxPageSize {
		t.Fatalf("page=%d size=%d", result.Page, result.PageSize)
	}
	if repo.listFilter.Offset != 0 || repo.listFilter.Limit != MaxPageSize {
		t.Fatalf("filter: %+v", repo.listFilter)
	}
}

func TestUpdateProfileUpdatesNameAndClearsPhone(t *testing.T) {
	phone := "0812345678"
	user := activeUser(3, model.RoleUser, "hash")
	user.Phone = &phone
	repo := &userSvcRepo{byID: map[uint]*model.User{3: user}}
	svc := testUserService(t, repo, nil)

	name := "  New Name "
	empty := "  "
	got, err := svc.UpdateProfile(context.Background(), 3, &name, &empty)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "New Name" {
		t.Fatalf("name: %q", got.Name)
	}
	if got.Phone != nil {
		t.Fatalf("phone should be cleared, got %v", got.Phone)
	}
}

func TestUpdateProfileRejectsInactive(t *testing.T) {
	user := activeUser(3, model.RoleUser, "hash")
	user.IsActive = false
	repo := &userSvcRepo{byID: map[uint]*model.User{3: user}}
	svc := testUserService(t, repo, nil)
	name := "New Name"
	_, err := svc.UpdateProfile(context.Background(), 3, &name, nil)
	if !errors.Is(err, ErrAccountInactive) {
		t.Fatalf("err: %v", err)
	}
}

func TestChangePasswordRejectsWrongOldPassword(t *testing.T) {
	hasher := testHasher(t)
	hash, err := hasher.Hash("password123")
	if err != nil {
		t.Fatal(err)
	}
	repo := &userSvcRepo{byID: map[uint]*model.User{1: activeUser(1, model.RoleUser, hash)}}
	svc := NewUserService(repo, &userSvcRefresh{}, nopTx{}, hasher, newLegacyTestAccess(repo))

	_, err = svc.ChangePassword(context.Background(), 1, "wrong-password", "newpassword", "")
	if !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("err: %v", err)
	}
}

func TestChangePasswordKeepsCurrentSession(t *testing.T) {
	hasher := testHasher(t)
	hash, err := hasher.Hash("password123")
	if err != nil {
		t.Fatal(err)
	}
	raw := "current-refresh"
	refresh := &userSvcRefresh{valid: &model.RefreshToken{UserID: 1, TokenHash: tokenhash.SHA256Hex(raw)}}
	repo := &userSvcRepo{byID: map[uint]*model.User{1: activeUser(1, model.RoleUser, hash)}}
	svc := NewUserService(repo, refresh, nopTx{}, hasher, newLegacyTestAccess(repo))

	kept, err := svc.ChangePassword(context.Background(), 1, "password123", "newpassword", raw)
	if err != nil {
		t.Fatal(err)
	}
	if !kept {
		t.Fatal("expected current session to be kept")
	}
	if refresh.revokedExcept != tokenhash.SHA256Hex(raw) || refresh.revokedUser != 1 {
		t.Fatalf("revoke except: user=%d hash=%q", refresh.revokedUser, refresh.revokedExcept)
	}
	if refresh.revokedAll != 0 {
		t.Fatal("should not revoke the current session")
	}
	if repo.passwordByID[1] == "" || repo.passwordByID[1] == hash {
		t.Fatal("password was not updated")
	}
}

func TestChangePasswordRevokesAllWithoutCurrentRefresh(t *testing.T) {
	hasher := testHasher(t)
	hash, err := hasher.Hash("password123")
	if err != nil {
		t.Fatal(err)
	}
	refresh := &userSvcRefresh{}
	repo := &userSvcRepo{byID: map[uint]*model.User{1: activeUser(1, model.RoleUser, hash)}}
	svc := NewUserService(repo, refresh, nopTx{}, hasher, newLegacyTestAccess(repo))

	kept, err := svc.ChangePassword(context.Background(), 1, "password123", "newpassword", "")
	if err != nil {
		t.Fatal(err)
	}
	if kept {
		t.Fatal("expected current session not kept")
	}
	if refresh.revokedAll != 1 {
		t.Fatalf("revoked all: %d", refresh.revokedAll)
	}
}

func TestChangePasswordRejectsSamePassword(t *testing.T) {
	svc := testUserService(t, &userSvcRepo{byID: map[uint]*model.User{1: activeUser(1, model.RoleUser, "x")}}, nil)
	_, err := svc.ChangePassword(context.Background(), 1, "password123", "password123", "")
	if !errors.Is(err, ErrSamePassword) {
		t.Fatalf("err: %v", err)
	}
}

func TestCreateRejectsTakenEmail(t *testing.T) {
	svc := testUserService(t, &userSvcRepo{}, nil)
	repo := &userSvcRepo{existsEmail: true}
	svc = testUserService(t, repo, nil)
	_, err := svc.Create(context.Background(), "Ann", "a@b.com", "password123", nil)
	if !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("email taken: %v", err)
	}
}

func TestCreateUserSuccess(t *testing.T) {
	repo := &userSvcRepo{}
	svc := testUserService(t, repo, nil)
	phone := " 08111 "
	user, err := svc.Create(context.Background(), "  Ann  ", "A@B.com", "password123", &phone)
	if err != nil {
		t.Fatal(err)
	}
	if repo.created == nil {
		t.Fatal("expected create")
	}
	if user.Role != model.RoleUser || user.Email != "a@b.com" || user.Name != "Ann" || !user.IsActive {
		t.Fatalf("user: %+v", user)
	}
	if user.Phone == nil || *user.Phone != "08111" {
		t.Fatalf("phone: %v", user.Phone)
	}
	if user.Password == "password123" {
		t.Fatal("password should be hashed")
	}
}

func TestDeactivateRejectsSelfAndLastAdmin(t *testing.T) {
	svc := testUserService(t, &userSvcRepo{byID: map[uint]*model.User{1: activeUser(1, model.RoleAdmin, "x")}}, nil)
	_, err := svc.Deactivate(context.Background(), 1, 1)
	if !errors.Is(err, ErrCannotDeactivateSelf) {
		t.Fatalf("self: %v", err)
	}

	admin := activeUser(2, model.RoleAdmin, "x")
	refresh := &userSvcRefresh{}
	repo := &userSvcRepo{byID: map[uint]*model.User{1: activeUser(1, model.RoleAdmin, "x"), 2: admin}, activeAdmins: 1}
	svc = testUserService(t, repo, refresh)
	_, err = svc.Deactivate(context.Background(), 1, 2)
	if !errors.Is(err, ErrLastPrivilegeHolder) {
		t.Fatalf("last admin: %v", err)
	}
	if refresh.revokedAll != 0 {
		t.Fatal("should not revoke tokens when last admin is protected")
	}
}

func TestDeactivateRevokesRefreshTokens(t *testing.T) {
	user := activeUser(2, model.RoleUser, "x")
	refresh := &userSvcRefresh{}
	repo := &userSvcRepo{byID: map[uint]*model.User{1: activeUser(1, model.RoleAdmin, "x"), 2: user}, activeAdmins: 1}
	svc := testUserService(t, repo, refresh)
	got, err := svc.Deactivate(context.Background(), 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.IsActive {
		t.Fatal("expected inactive")
	}
	if repo.activeByID[2] != false {
		t.Fatal("expected set active false")
	}
	if refresh.revokedAll != 2 {
		t.Fatalf("revoked: %d", refresh.revokedAll)
	}
}

func TestActivateUser(t *testing.T) {
	user := activeUser(2, model.RoleUser, "x")
	user.IsActive = false
	repo := &userSvcRepo{byID: map[uint]*model.User{2: user}}
	svc := testUserService(t, repo, nil)
	got, err := svc.Activate(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if !got.IsActive || repo.activeByID[2] != true {
		t.Fatal("expected active")
	}
}

func TestResetPasswordRevokesAllTokens(t *testing.T) {
	repo := &userSvcRepo{byID: map[uint]*model.User{2: activeUser(2, model.RoleUser, "old")}}
	refresh := &userSvcRefresh{}
	svc := testUserService(t, repo, refresh)
	if err := svc.ResetPassword(context.Background(), 2, "newpassword"); err != nil {
		t.Fatal(err)
	}
	if repo.passwordByID[2] == "" || repo.passwordByID[2] == "old" {
		t.Fatal("password was not updated")
	}
	if refresh.revokedAll != 2 {
		t.Fatalf("revoked: %d", refresh.revokedAll)
	}
}

func TestGetByIDNotFound(t *testing.T) {
	svc := testUserService(t, &userSvcRepo{byID: map[uint]*model.User{}}, nil)
	_, err := svc.GetByID(context.Background(), 9)
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("err: %v", err)
	}
}
