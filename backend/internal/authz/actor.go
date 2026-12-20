package authz

import (
	"context"
	"errors"
)

var (
	// ErrForbidden means the actor lacks the required permission.
	ErrForbidden = errors.New("forbidden")
	// ErrPrivilegeEscalation means a role operation would grant beyond the actor.
	ErrPrivilegeEscalation = errors.New("privilege escalation denied")
	// ErrAccountInactive mirrors the service-level inactive error.
	ErrAccountInactive = errors.New("account is inactive")
)

// Actor is an immutable authorization snapshot resolved from the database for
// one request or one write transaction. Permissions contains only active codes
// returned by the effective-permission join.
type Actor struct {
	UserID      uint
	Active      bool
	Roles       []string
	Permissions []string
	set         map[string]struct{}
}

// NewActor builds a snapshot and its lookup set.
func NewActor(userID uint, active bool, roles, permissions []string) Actor {
	set := make(map[string]struct{}, len(permissions))
	for _, code := range permissions {
		if code != "" {
			set[code] = struct{}{}
		}
	}
	return Actor{
		UserID:      userID,
		Active:      active,
		Roles:       SortedRoles(roles),
		Permissions: sortedCodes(set),
		set:         set,
	}
}

func sortedCodes(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for code := range set {
		out = append(out, code)
	}
	// Small sets; deterministic ordering is useful for API responses and tests.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// Can reports whether this snapshot holds code. Unknown or deprecated codes
// are absent from Permissions and therefore denied.
func (a Actor) Can(code string) bool {
	if !a.Active || code == "" {
		return false
	}
	if a.set == nil {
		for _, held := range a.Permissions {
			if held == code {
				return true
			}
		}
		return false
	}
	_, ok := a.set[code]
	return ok
}

// HasRoleKey is for domain lifecycle display only, never for authorization.
func (a Actor) HasRoleKey(key string) bool {
	for _, role := range a.Roles {
		if role == key {
			return true
		}
	}
	return false
}

// CanAccessDorm is the resource-scope half of the policy. The caller must
// separately check the operation-specific permission. All scope is an explicit
// active database permission reserved to the admin role, not a role-name test.
func CanAccessDorm(actor Actor, ownerID uint) bool {
	if !actor.Active || actor.UserID == 0 {
		return false
	}
	return actor.Can(DormScopeAll) || actor.UserID == ownerID
}

type actorContextKey struct{}

// WithActor attaches the request snapshot for downstream services.
func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorContextKey{}, actor)
}

// ActorFromContext returns the snapshot established by permission middleware.
func ActorFromContext(ctx context.Context) (Actor, bool) {
	if ctx == nil {
		return Actor{}, false
	}
	actor, ok := ctx.Value(actorContextKey{}).(Actor)
	return actor, ok
}

// Access is the narrow interface services use to obtain fresh authorization
// snapshots and to perform domain-owned role transitions. *service.RBACService
// is the production implementation; tests provide a legacy-role adapter.
type Access interface {
	Actor(ctx context.Context, userID uint) (*Actor, error)
	GrantRole(ctx context.Context, userID uint, roleKey string) error
	RevokeRole(ctx context.Context, userID uint, roleKey string) error
	RoleExists(ctx context.Context, roleKey string) (bool, error)
	CountActiveWithPermission(ctx context.Context, permission string) (int64, error)
	CheckCanDeactivate(ctx context.Context, targetID uint) error
}
