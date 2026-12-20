package main

import (
	"context"
	"fmt"
	"log"

	"backend/internal/authz"
	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/model"
	"backend/internal/pkg/password"
	"backend/internal/repository"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	email := "admin@admin.com"
	pass := "12345678"
	name := "admin"

	db, err := database.OpenMySQL(cfg.Database)
	if err != nil {
		return fmt.Errorf("mysql connect: %w", err)
	}

	users := repository.NewUserRepository(db)
	rbac := repository.NewRBACRepository(db)
	tx := repository.NewTxManager(db)
	ctx := context.Background()

	existing, err := users.FindByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("lookup user: %w", err)
	}
	if existing != nil {
		actor, actorErr := rbac.FindActor(ctx, existing.ID)
		if actorErr != nil {
			return fmt.Errorf("lookup admin roles: %w", actorErr)
		}
		if actor != nil && actor.HasRoleKey(authz.SystemRoleAdmin) {
			if !existing.IsActive {
				fmt.Printf("admin user already exists: %s (account is inactive)\n", email)
			} else {
				fmt.Printf("admin user already exists: %s\n", email)
			}
			return nil
		}
		return fmt.Errorf("user %s already exists without the system admin role; not promoting automatically", email)
	}

	hasher := password.NewHasher(cfg.Argon2)
	hash, err := hasher.Hash(pass)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	user := &model.User{
		Name:     name,
		Email:    email,
		Password: hash,
		Role:     model.RoleAdmin,
		IsActive: true,
	}
	err = tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := users.Create(txCtx, user); err != nil {
			return err
		}
		for _, key := range []string{authz.SystemRoleUser, authz.SystemRoleAdmin} {
			role, err := rbac.FindRoleByKey(txCtx, key)
			if err != nil {
				return err
			}
			if role == nil {
				return fmt.Errorf("system role %s is missing", key)
			}
			if err := rbac.AssignRole(txCtx, user.ID, role.ID); err != nil {
				return err
			}
		}
		return rbac.SyncLegacyRole(txCtx, user.ID, authz.SystemRoleAdmin)
	})
	if err != nil {
		return fmt.Errorf("create admin: %w", err)
	}

	fmt.Printf("created admin user: %s (id %d)\n", email, user.ID)
	return nil
}
