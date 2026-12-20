package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"backend/internal/authz"
	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/seed"
	"backend/internal/service"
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

	email := strings.ToLower(strings.TrimSpace(os.Getenv("SEED_OWNER_EMAIL")))
	if email == "" {
		return fmt.Errorf("SEED_OWNER_EMAIL is required")
	}

	db, err := database.OpenMySQL(cfg.Database)
	if err != nil {
		return fmt.Errorf("mysql connect: %w", err)
	}

	users := repository.NewUserRepository(db)
	dorms := repository.NewDormRepository(db)
	settingsRepo := repository.NewDormSettingsRepository(db)
	buildings := repository.NewBuildingRepository(db)
	rooms := repository.NewRoomRepository(db)
	contracts := repository.NewContractRepository(db)
	tx := repository.NewTxManager(db)
	rbacRepo := repository.NewRBACRepository(db)
	rbacSvc := service.NewRBACService(rbacRepo, tx)
	ctx := context.Background()

	owner, err := users.FindByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("lookup user: %w", err)
	}
	if owner == nil {
		return fmt.Errorf("user %s does not exist; create an owner account first (this command will not create or promote a user)", email)
	}
	ownerActor, err := rbacRepo.FindActor(ctx, owner.ID)
	if err != nil {
		return fmt.Errorf("lookup owner roles: %w", err)
	}
	if ownerActor == nil || !ownerActor.HasRoleKey(authz.SystemRoleOwner) {
		return fmt.Errorf("user %s already exists without the owner role; not promoting automatically", email)
	}
	if !owner.IsActive {
		return fmt.Errorf("user %s has role owner but the account is inactive", email)
	}

	var dormID uint
	existing, err := dorms.FindByOwnerIDAndName(ctx, owner.ID, seed.DemoDormName)
	if err != nil {
		return fmt.Errorf("lookup dorm: %w", err)
	}
	if existing != nil {
		fmt.Printf("demo dorm already exists: %s (id %d) owned by %s\n", seed.DemoDormName, existing.ID, email)
		dormID = existing.ID
	} else {
		created, err := createDemoDorm(ctx, tx, dorms, settingsRepo, buildings, rooms, owner.ID)
		if err != nil {
			return err
		}
		fmt.Printf("created demo dorm: %s (id %d) owned by %s\n", seed.DemoDormName, created.ID, email)
		dormID = created.ID
	}

	return seedDemoContracts(ctx, tx, users, rbacRepo, rbacSvc, buildings, rooms, contracts, dormID)
}

func createDemoDorm(
	ctx context.Context,
	tx repository.TxManager,
	dorms repository.DormRepository,
	settingsRepo repository.DormSettingsRepository,
	buildings repository.BuildingRepository,
	rooms repository.RoomRepository,
	ownerID uint,
) (*model.Dorm, error) {
	var created *model.Dorm
	err := tx.WithinTransaction(ctx, func(ctx context.Context) error {
		dorm := &model.Dorm{
			Name:      seed.DemoDormName,
			ShortName: seed.DemoDormShortName,
			OwnerID:   ownerID,
		}
		if err := dorms.Create(ctx, dorm); err != nil {
			return fmt.Errorf("create dorm: %w", err)
		}

		settings := seed.DemoSettings(dorm.ID)
		if err := settingsRepo.Create(ctx, &settings); err != nil {
			return fmt.Errorf("create settings: %w", err)
		}

		buildingIDs := map[string]uint{}
		for _, b := range seed.DemoBuildings() {
			building := &model.Building{
				DormID:    dorm.ID,
				Code:      b.Code,
				Label:     b.Label,
				SortOrder: b.SortOrder,
			}
			if err := buildings.Create(ctx, building); err != nil {
				return fmt.Errorf("create building %s: %w", b.Code, err)
			}
			buildingIDs[b.Code] = building.ID
		}

		for _, r := range seed.DemoRooms() {
			buildingID, ok := buildingIDs[r.BuildingCode]
			if !ok {
				return fmt.Errorf("missing building %s for room %s", r.BuildingCode, r.Number)
			}
			room := &model.Room{
				BuildingID: buildingID,
				Number:     r.Number,
				Floor:      r.Floor,
				Rent:       r.Rent,
				Status:     r.Status,
			}
			if err := rooms.Create(ctx, room); err != nil {
				return fmt.Errorf("create room %s-%s: %w", r.BuildingCode, r.Number, err)
			}
		}

		created = dorm
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func seedDemoContracts(
	ctx context.Context,
	tx repository.TxManager,
	users repository.UserRepository,
	rbac repository.RBACRepository,
	rbacSvc *service.RBACService,
	buildings repository.BuildingRepository,
	rooms repository.RoomRepository,
	contracts repository.ContractRepository,
	dormID uint,
) error {
	dorm := dormID
	_, total, err := contracts.List(ctx, repository.ContractListFilter{DormID: &dorm})
	if err != nil {
		return fmt.Errorf("lookup contracts: %w", err)
	}
	if total > 0 {
		fmt.Printf("demo contracts already exist for dorm %d; skipping\n", dormID)
		return nil
	}

	tenant, linked, err := findSeedTenant(ctx, users, rbac)
	if err != nil {
		return err
	}

	linkedRoom := ""
	created := 0
	err = tx.WithinTransaction(ctx, func(ctx context.Context) error {
		for i, dc := range seed.DemoContracts() {
			room, err := seedRoom(ctx, buildings, rooms, dormID, dc.BuildingCode, dc.RoomNumber)
			if err != nil {
				return err
			}

			nationalID := dc.NationalID
			emergencyName := dc.EmergencyName
			emergencyPhone := dc.EmergencyPhone
			contract := &model.Contract{
				DormID:         dormID,
				RoomID:         room.ID,
				Name:           dc.Name,
				Phone:          dc.Phone,
				NationalID:     &nationalID,
				EmergencyName:  &emergencyName,
				EmergencyPhone: &emergencyPhone,
				Deposit:        seed.DemoContractDeposit(room.Rent),
				StartDate:      seed.DemoContractStart,
				EndDate:        seed.DemoContractEnd,
				Status:         model.ContractStatusActive,
			}
			if tenant != nil && i == 0 {
				tenantID := tenant.ID
				contract.UserID = &tenantID
				linkedRoom = dc.BuildingCode + "-" + dc.RoomNumber
			}
			if err := contracts.Create(ctx, contract); err != nil {
				return fmt.Errorf("create contract for room %s-%s: %w", dc.BuildingCode, dc.RoomNumber, err)
			}
			if room.Status != model.RoomStatusOccupied {
				room.Status = model.RoomStatusOccupied
				if err := rooms.Save(ctx, room); err != nil {
					return fmt.Errorf("occupy room %s-%s: %w", dc.BuildingCode, dc.RoomNumber, err)
				}
			}
			created++
		}
		if tenant != nil {
			if err := rbacSvc.GrantRole(ctx, tenant.ID, authz.SystemRoleTenant); err != nil {
				return fmt.Errorf("promote tenant %s: %w", linked, err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	fmt.Printf("created %d demo contracts for dorm %d\n", created, dormID)
	if tenant != nil {
		fmt.Printf("linked contract for room %s to %s and promoted role to tenant\n", linkedRoom, linked)
	}
	return nil
}

// findSeedTenant resolves SEED_TENANT_EMAIL. It only links an active user
// whose role is still user, mirroring the create-contract service rule.
func findSeedTenant(ctx context.Context, users repository.UserRepository, rbac repository.RBACRepository) (*model.User, string, error) {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("SEED_TENANT_EMAIL")))
	if email == "" {
		return nil, "", nil
	}
	user, err := users.FindByEmail(ctx, email)
	if err != nil {
		return nil, email, fmt.Errorf("lookup tenant user: %w", err)
	}
	switch {
	case user == nil:
		fmt.Printf("SEED_TENANT_EMAIL %s not found; demo contracts stay unlinked\n", email)
	case !user.IsActive:
		fmt.Printf("SEED_TENANT_EMAIL %s is inactive; demo contracts stay unlinked\n", email)
	default:
		actor, actorErr := rbac.FindActor(ctx, user.ID)
		if actorErr != nil {
			return nil, email, fmt.Errorf("lookup tenant roles: %w", actorErr)
		}
		if actor == nil || len(actor.Roles) != 1 || !actor.HasRoleKey(authz.SystemRoleUser) {
			fmt.Printf("SEED_TENANT_EMAIL %s is not a baseline-only user; demo contracts stay unlinked\n", email)
			return nil, email, nil
		}
		return user, email, nil
	}
	return nil, email, nil
}

func seedRoom(
	ctx context.Context,
	buildings repository.BuildingRepository,
	rooms repository.RoomRepository,
	dormID uint,
	buildingCode, roomNumber string,
) (*model.Room, error) {
	building, err := buildings.FindByDormIDAndCode(ctx, dormID, buildingCode)
	if err != nil {
		return nil, fmt.Errorf("lookup building %s: %w", buildingCode, err)
	}
	if building == nil {
		return nil, fmt.Errorf("building %s not found in dorm %d", buildingCode, dormID)
	}
	room, err := rooms.FindByBuildingIDAndNumber(ctx, building.ID, roomNumber)
	if err != nil {
		return nil, fmt.Errorf("lookup room %s-%s: %w", buildingCode, roomNumber, err)
	}
	if room == nil {
		return nil, fmt.Errorf("room %s-%s not found in dorm %d", buildingCode, roomNumber, dormID)
	}
	return room, nil
}
