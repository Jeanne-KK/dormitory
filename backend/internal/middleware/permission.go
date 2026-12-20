package middleware

import (
	"log"
	"net/http"
	"sort"

	"backend/internal/authz"
	"backend/internal/dto"

	"github.com/gin-gonic/gin"
)

const ContextActorKey = "authzActor"

// PermissionRegistry records every permission required by a protected route.
// The startup check validates these codes against the permissions table before
// the server begins listening.
type PermissionRegistry struct {
	codes         map[string]struct{}
	registrations int
}

func NewPermissionRegistry() *PermissionRegistry {
	return &PermissionRegistry{codes: make(map[string]struct{})}
}

func (r *PermissionRegistry) add(code string) {
	if r != nil {
		r.codes[code] = struct{}{}
		r.registrations++
	}
}

// Registrations counts protected route registrations, including multiple
// routes that require the same permission. Router tests compare it with the
// route table so a route cannot quietly omit its permission gate.
func (r *PermissionRegistry) Registrations() int {
	if r == nil {
		return 0
	}
	return r.registrations
}

func (r *PermissionRegistry) Codes() []string {
	if r == nil {
		return nil
	}
	out := make([]string, 0, len(r.codes))
	for code := range r.codes {
		out = append(out, code)
	}
	sort.Strings(out)
	return out
}

// RequirePermission resolves a fresh active-user snapshot from the database
// and rejects missing permissions. Role names are never consulted.
func RequirePermission(access authz.Access, registry *PermissionRegistry, code string) gin.HandlerFunc {
	registry.add(code)
	return func(c *gin.Context) {
		raw, ok := c.Get(ContextUserIDKey)
		if !ok {
			abort(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		userID, ok := raw.(uint)
		if !ok || userID == 0 {
			abort(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		if access == nil {
			log.Printf("permission: missing access resolver for user %d", userID)
			abort(c, http.StatusInternalServerError, "internal_error", "something went wrong")
			return
		}
		actor, err := access.Actor(c.Request.Context(), userID)
		if err != nil {
			log.Printf("permission: load actor %d: %v", userID, err)
			abort(c, http.StatusInternalServerError, "internal_error", "something went wrong")
			return
		}
		if actor == nil {
			abort(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		if !actor.Active {
			abort(c, http.StatusForbidden, "account_inactive", "account is inactive")
			return
		}
		if !actor.Can(code) {
			abort(c, http.StatusForbidden, "forbidden", "insufficient permissions")
			return
		}
		ctx := authz.WithActor(c.Request.Context(), *actor)
		c.Request = c.Request.WithContext(ctx)
		c.Set(ContextActorKey, *actor)
		c.Next()
	}
}

func abort(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, dto.ErrorResponse{Code: code, Message: message})
}
