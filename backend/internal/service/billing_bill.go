package service

import (
	"context"
	"strings"
	"time"

	"backend/internal/authz"
	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/repository"
)

// meterUnits and utilityCharge mirror frontend/lib/owner-billing.ts so an
// issued bill matches the preview the owner saw on the billing page.
func meterUnits(prev, current uint) uint {
	if current < prev {
		return 0
	}
	return current - prev
}

func utilityCharge(units, ratePerUnit uint) uint {
	if units == 0 || ratePerUnit == 0 {
		return 0
	}
	return units * ratePerUnit
}

type IssueBillsInput struct {
	Period  string
	RoomIDs []uint
	DueDate *time.Time
}

// IssueBills creates one bill per requested room for the period, skipping
// rooms without an active contract, without a meter reading, or with an
// existing bill. Fees follow the settings at issue time; rent comes from
// the room. late_fee stays 0 in v1 (never auto-computed). due_date
// defaults to the 5th of the month after the period.
func (s *BillingService) IssueBills(ctx context.Context, actorID, dormID uint, in IssueBillsInput) (*dto.IssueBillsResponse, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.BillsIssue); err != nil {
		return nil, err
	}
	period, err := validatePeriod(in.Period)
	if err != nil {
		return nil, err
	}
	if len(in.RoomIDs) == 0 {
		return nil, ErrEmptyRoomIDs
	}
	if len(in.RoomIDs) > MaxIssueRoomIDs {
		return nil, ErrTooManyRoomIDs
	}
	roomIDs := dedupeIDs(in.RoomIDs)

	rooms := make(map[uint]*model.Room, len(roomIDs))
	for _, id := range roomIDs {
		room, err := s.billingRoomInDorm(ctx, dormID, id)
		if err != nil {
			return nil, err
		}
		rooms[id] = room
	}

	settings, err := s.settings.FindByDormID(ctx, dormID)
	if err != nil {
		return nil, err
	}
	if settings == nil {
		return nil, ErrSettingsNotFound
	}

	dueDate := defaultDueDate(period)
	if in.DueDate != nil {
		dueDate = *in.DueDate
	}

	drafts := make([]*model.Bill, 0, len(roomIDs))
	skipped := make([]dto.SkippedRoomResponse, 0)
	for _, id := range roomIDs {
		room := rooms[id]
		contract, err := s.contracts.FindActiveByRoomID(ctx, id)
		if err != nil {
			return nil, err
		}
		if contract == nil {
			skipped = append(skipped, dto.SkippedRoomResponse{RoomID: id, RoomCode: roomCode(room), Reason: SkipReasonNoActiveContract})
			continue
		}
		reading, err := s.meters.FindByRoomAndPeriod(ctx, id, period)
		if err != nil {
			return nil, err
		}
		if reading == nil {
			skipped = append(skipped, dto.SkippedRoomResponse{RoomID: id, RoomCode: roomCode(room), Reason: SkipReasonMeterNotRecorded})
			continue
		}
		existing, err := s.bills.FindByRoomAndPeriod(ctx, id, period)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			skipped = append(skipped, dto.SkippedRoomResponse{RoomID: id, RoomCode: roomCode(room), Reason: SkipReasonBillExists})
			continue
		}
		prev, err := s.meters.FindLatestBeforePeriod(ctx, id, period)
		if err != nil {
			return nil, err
		}
		waterPrev, electricPrev := uint(0), uint(0)
		if prev != nil {
			waterPrev, electricPrev = prev.Water, prev.Electric
		}

		waterUnits := meterUnits(waterPrev, reading.Water)
		electricUnits := meterUnits(electricPrev, reading.Electric)
		waterFee := utilityCharge(waterUnits, settings.WaterPerUnit)
		electricFee := utilityCharge(electricUnits, settings.ElectricPerUnit)
		commonFee := settings.CommonFee
		rent := room.Rent
		lateFee := uint(0)
		total := rent + waterFee + electricFee + commonFee
		for _, amount := range []uint{rent, waterFee, electricFee, commonFee, total} {
			if amount > MaxMoneySatang {
				return nil, ErrInvalidMoney
			}
		}

		drafts = append(drafts, &model.Bill{
			DormID:        dormID,
			RoomID:        room.ID,
			ContractID:    contract.ID,
			Period:        period,
			DueDate:       dueDate,
			Status:        model.BillStatusIssued,
			Rent:          rent,
			WaterFee:      waterFee,
			ElectricFee:   electricFee,
			CommonFee:     commonFee,
			LateFee:       lateFee,
			WaterUnits:    waterUnits,
			ElectricUnits: electricUnits,
			Total:         total,
			Room:          room,
			Contract:      contract,
		})
	}

	created := make([]*model.Bill, 0, len(drafts))
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		for _, bill := range drafts {
			if err := s.bills.Create(ctx, bill); err != nil {
				if isDuplicateKey(err) {
					// A concurrent request won the (room, period) race:
					// report it as a skip instead of failing the batch.
					skipped = append(skipped, dto.SkippedRoomResponse{
						RoomID:   bill.RoomID,
						RoomCode: roomCode(bill.Room),
						Reason:   SkipReasonBillExists,
					})
					continue
				}
				return err
			}
			created = append(created, bill)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	ref := today()
	bills := make([]dto.BillResponse, 0, len(created))
	for _, bill := range created {
		bills = append(bills, dto.BillFromModel(bill, nil, ref))
	}
	return &dto.IssueBillsResponse{Period: period, Bills: bills, Skipped: skipped}, nil
}

// ListBills returns the dorm's bills, newest period first, filtered by an
// optional period and bill status.
func (s *BillingService) ListBills(ctx context.Context, actorID, dormID uint, period, status string, page, pageSize int) (*dto.FindBillsResponse, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.BillsRead); err != nil {
		return nil, err
	}
	status = strings.TrimSpace(status)
	if status != "" && !model.IsValidBillStatus(status) {
		return nil, ErrInvalidBillStatus
	}
	period = strings.TrimSpace(period)
	if period != "" {
		valid, err := validatePeriod(period)
		if err != nil {
			return nil, err
		}
		period = valid
	}

	page, pageSize = normalizePagination(page, pageSize)
	bills, total, err := s.bills.List(ctx, repository.BillListFilter{
		DormID: &dormID,
		Period: period,
		Status: status,
		Offset: (page - 1) * pageSize,
		Limit:  pageSize,
	})
	if err != nil {
		return nil, err
	}
	out, err := s.billResponses(ctx, bills)
	if err != nil {
		return nil, err
	}
	return &dto.FindBillsResponse{Bills: out, Page: page, PageSize: pageSize, Total: total}, nil
}

// MyBills returns the caller's bills for their active contract, newest
// period first.
func (s *BillingService) MyBills(ctx context.Context, userID uint, page, pageSize int) (*dto.FindBillsResponse, error) {
	contract, err := s.requireActiveContract(ctx, userID, authz.TenantBillsRead)
	if err != nil {
		return nil, err
	}
	page, pageSize = normalizePagination(page, pageSize)
	bills, total, err := s.bills.FindByContractID(ctx, contract.ID, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, err
	}
	out, err := s.billResponses(ctx, bills)
	if err != nil {
		return nil, err
	}
	return &dto.FindBillsResponse{Bills: out, Page: page, PageSize: pageSize, Total: total}, nil
}

// MyBill returns one of the caller's bills; a bill of another contract is
// indistinguishable from a missing one.
func (s *BillingService) MyBill(ctx context.Context, userID, billID uint) (*dto.BillResponse, error) {
	contract, err := s.requireActiveContract(ctx, userID, authz.TenantBillsRead)
	if err != nil {
		return nil, err
	}
	bill, err := s.bills.FindByID(ctx, billID)
	if err != nil {
		return nil, err
	}
	if bill == nil || bill.ContractID != contract.ID {
		return nil, ErrBillNotFound
	}
	slip, err := s.slips.FindLatestByBillID(ctx, bill.ID)
	if err != nil {
		return nil, err
	}
	resp := dto.BillFromModel(bill, slip, today())
	return &resp, nil
}

func (s *BillingService) billResponses(ctx context.Context, bills []model.Bill) ([]dto.BillResponse, error) {
	out := make([]dto.BillResponse, 0, len(bills))
	ref := today()
	for i := range bills {
		slip, err := s.slips.FindLatestByBillID(ctx, bills[i].ID)
		if err != nil {
			return nil, err
		}
		out = append(out, dto.BillFromModel(&bills[i], slip, ref))
	}
	return out, nil
}
