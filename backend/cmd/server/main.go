package main

import (
	"context"
	"log"

	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/pkg/jwt"
	"backend/internal/pkg/password"
	"backend/internal/repository"
	"backend/internal/router"
	"backend/internal/service"
	"backend/internal/storage"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.OpenMySQL(cfg.Database)
	if err != nil {
		log.Fatalf("mysql connect: %v", err)
	}

	hasher := password.NewHasher(cfg.Argon2)
	jwtSvc := jwt.NewService(cfg.JWT)

	userRepo := repository.NewUserRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db)
	dormRepo := repository.NewDormRepository(db)
	settingsRepo := repository.NewDormSettingsRepository(db)
	buildingRepo := repository.NewBuildingRepository(db)
	roomRepo := repository.NewRoomRepository(db)
	contractRepo := repository.NewContractRepository(db)
	meterRepo := repository.NewMeterReadingRepository(db)
	billRepo := repository.NewBillRepository(db)
	slipRepo := repository.NewSlipRepository(db)
	txMgr := repository.NewTxManager(db)
	rbacRepo := repository.NewRBACRepository(db)
	rbacSvc := service.NewRBACService(rbacRepo, txMgr)
	if err := rbacSvc.Reconcile(context.Background()); err != nil {
		log.Fatalf("rbac reconcile: %v", err)
	}

	// Uploaded files live in RustFS (an S3-compatible store) when an endpoint is configured, and
	// on local disk otherwise (unit tests and bare-metal runs).
	var store storage.Store
	if cfg.Storage.Endpoint != "" {
		store, err = storage.NewS3Store(cfg.Storage.Endpoint, cfg.Storage.AccessKey, cfg.Storage.SecretKey, cfg.Storage.Bucket, cfg.Storage.UseSSL)
		if err != nil {
			log.Fatalf("s3 connect: %v", err)
		}
	} else {
		store = storage.NewLocalStore(cfg.UploadDir)
	}

	authSvc := service.NewAuthService(cfg, userRepo, refreshRepo, txMgr, hasher, jwtSvc, rbacSvc)
	userSvc := service.NewUserService(userRepo, refreshRepo, txMgr, hasher, rbacSvc)
	dormSvc := service.NewDormService(userRepo, dormRepo, settingsRepo, buildingRepo, roomRepo, txMgr, rbacSvc)
	contractSvc := service.NewContractService(userRepo, dormRepo, settingsRepo, buildingRepo, roomRepo, contractRepo, txMgr, rbacSvc)
	billingSvc := service.NewBillingService(userRepo, dormRepo, settingsRepo, buildingRepo, roomRepo, contractRepo, meterRepo, billRepo, slipRepo, txMgr, store, rbacSvc)

	authH := handler.NewAuthHandler(authSvc, cfg, rbacSvc)
	userH := handler.NewUserHandler(userSvc, cfg, rbacSvc)
	rbacH := handler.NewRBACHandler(rbacSvc)
	dormH := handler.NewDormHandler(dormSvc)
	contractH := handler.NewContractHandler(contractSvc)
	billingH := handler.NewBillingHandler(billingSvc, store)

	r := gin.Default()
	registry := middleware.NewPermissionRegistry()
	router.SetupRouter(r, &router.Handler{
		AuthHandler:     authH,
		UserHandler:     userH,
		RBACHandler:     rbacH,
		DormHandler:     dormH,
		ContractHandler: contractH,
		BillingHandler:  billingH,
		UserRepository:  userRepo,
		RBAC:            rbacSvc,
		Permissions:     registry,
		JWTService:      jwtSvc,
		CORS:            middleware.CORS(cfg.CORS),
		ValidateOrigin:  middleware.ValidateOrigin(cfg.CORS),
	})
	if err := rbacSvc.ValidateRoutePermissions(context.Background(), registry.Codes()); err != nil {
		log.Fatalf("rbac route check: %v", err)
	}

	if err := r.Run(cfg.Server.Addr); err != nil {
		log.Fatalf("server: %v", err)
	}
}
