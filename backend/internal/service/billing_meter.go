package service

import (
	"context"
	"sort"

	"backend/internal/authz"
	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/repository"
)

// MeterStatus returns one row per room of the dorm ordered by building
// sort_order then room number: the previous reading (latest strictly
// before the period), this period's reading (null while unrecorded), and
// the active tenant name ("" when the room has none).
func (s *BillingService) MeterStatus(ctx context.Context, actorID, dormID uint, period string) (*dto.MeterStatusResponse, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.MetersRead); err != nil {
		return nil, err
	}
	period, err := validatePeriod(period)
	if err != nil {
		return nil, err
	}

	buildings, err := s.buildings.ListByDormID(ctx, dormID)
	if err != nil {
		return nil, err
	}
	// The row order is a business rule of this endpoint: buildings by
	// sort_order (id as tie-break), rooms by number within a building.
	// The repositories cannot express that composite order in one query,
	// so it is finalized here.
	sort.SliceStable(buildings, func(i, j int) bool {
		if buildings[i].SortOrder != buildings[j].SortOrder {
			return buildings[i].SortOrder < buildings[j].SortOrder
		}
		return buildings[i].ID < buildings[j].ID
	})
	rooms, err := s.rooms.List(ctx, repository.RoomListFilter{DormID: &dormID})
	if err != nil {
		return nil, err
	}
	roomsByBuilding := make(map[uint][]*model.Room, len(buildings))
	for i := range rooms {
		room := &rooms[i]
		roomsByBuilding[room.BuildingID] = append(roomsByBuilding[room.BuildingID], room)
	}
	for _, group := range roomsByBuilding {
		group := group
		sort.SliceStable(group, func(i, j int) bool { return group[i].Number < group[j].Number })
	}

	tenantByRoom := make(map[uint]string, len(rooms))
	contracts, _, err := s.contracts.List(ctx, repository.ContractListFilter{
		DormID: &dormID,
		Status: model.ContractStatusActive,
	})
	if err != nil {
		return nil, err
	}
	for i := range contracts {
		if _, ok := tenantByRoom[contracts[i].RoomID]; !ok {
			tenantByRoom[contracts[i].RoomID] = contracts[i].Name
		}
	}

	currentByRoom := make(map[uint]*model.MeterReading, len(rooms))
	readings, err := s.meters.ListByDormAndPeriod(ctx, dormID, period)
	if err != nil {
		return nil, err
	}
	for i := range readings {
		currentByRoom[readings[i].RoomID] = &readings[i]
	}

	entries := make([]dto.MeterRoomEntry, 0, len(rooms))
	for i := range buildings {
		for _, room := range roomsByBuilding[buildings[i].ID] {
			prev, err := s.meters.FindLatestBeforePeriod(ctx, room.ID, period)
			if err != nil {
				return nil, err
			}
			entries = append(entries, dto.MeterRoomEntryFromParts(room, tenantByRoom[room.ID], prev, currentByRoom[room.ID]))
		}
	}
	return &dto.MeterStatusResponse{Period: period, Rooms: entries}, nil
}

type MeterReadingInput struct {
	RoomID   uint
	Water    uint
	Electric uint
}

type SaveMetersInput struct {
	Period   string
	Readings []MeterReadingInput
}

// SaveMeters upserts every reading of one period in a single transaction.
// A reading may not go backwards below the latest reading before the
// period, and every room must belong to the dorm.
func (s *BillingService) SaveMeters(ctx context.Context, actorID, dormID uint, in SaveMetersInput) (*dto.SaveMetersResponse, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.MetersManage); err != nil {
		return nil, err
	}
	period, err := validatePeriod(in.Period)
	if err != nil {
		return nil, err
	}
	if len(in.Readings) == 0 {
		return nil, ErrEmptyReadings
	}
	if len(in.Readings) > MaxMeterReadings {
		return nil, ErrTooManyReadings
	}

	rooms := make(map[uint]*model.Room, len(in.Readings))
	prevByRoom := make(map[uint]*model.MeterReading, len(in.Readings))
	for i := range in.Readings {
		reading := &in.Readings[i]
		if _, ok := rooms[reading.RoomID]; !ok {
			room, err := s.billingRoomInDorm(ctx, dormID, reading.RoomID)
			if err != nil {
				return nil, err
			}
			rooms[reading.RoomID] = room
		}
		if _, ok := prevByRoom[reading.RoomID]; !ok {
			prev, err := s.meters.FindLatestBeforePeriod(ctx, reading.RoomID, period)
			if err != nil {
				return nil, err
			}
			prevByRoom[reading.RoomID] = prev
		}
		if prev := prevByRoom[reading.RoomID]; prev != nil {
			if reading.Water < prev.Water || reading.Electric < prev.Electric {
				return nil, ErrMeterReversed
			}
		}
	}

	var readings []model.MeterReading
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		for i := range in.Readings {
			reading := &in.Readings[i]
			row := &model.MeterReading{
				RoomID:   reading.RoomID,
				Period:   period,
				Water:    reading.Water,
				Electric: reading.Electric,
			}
			if err := s.meters.Upsert(ctx, row); err != nil {
				return err
			}
			saved, err := s.meters.FindByRoomAndPeriod(ctx, reading.RoomID, period)
			if err != nil {
				return err
			}
			if saved == nil {
				saved = row
			}
			saved.Room = rooms[reading.RoomID]
			readings = append(readings, *saved)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	out := make([]dto.MeterReadingResponse, 0, len(readings))
	for i := range readings {
		out = append(out, dto.MeterReadingFromModel(&readings[i]))
	}
	return &dto.SaveMetersResponse{Readings: out}, nil
}
