package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"backend/internal/authz"
	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/repository"
)

// ListSlips returns the dorm's slip submissions, newest first, joined with
// their bills so each row carries room and tenant context.
func (s *BillingService) ListSlips(ctx context.Context, actorID, dormID uint, status string, page, pageSize int) (*dto.FindSlipsResponse, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.SlipsRead); err != nil {
		return nil, err
	}
	status = strings.TrimSpace(status)
	if status != "" && !model.IsValidSlipStatus(status) {
		return nil, ErrInvalidSlipStatus
	}
	page, pageSize = normalizePagination(page, pageSize)
	slips, total, err := s.slips.List(ctx, repository.SlipListFilter{
		DormID: &dormID,
		Status: status,
		Offset: (page - 1) * pageSize,
		Limit:  pageSize,
	})
	if err != nil {
		return nil, err
	}
	out := make([]dto.SlipResponse, 0, len(slips))
	for i := range slips {
		out = append(out, dto.SlipFromModel(&slips[i]))
	}
	return &dto.FindSlipsResponse{Slips: out, Page: page, PageSize: pageSize, Total: total}, nil
}

type ReviewSlipInput struct {
	Action       string
	RejectReason string
}

// ReviewSlip approves or rejects a pending slip of this dorm. Approving
// marks the bill paid with paid_at; rejecting clears it back to issued so
// the tenant can resubmit. Both run in one transaction.
func (s *BillingService) ReviewSlip(ctx context.Context, actorID, dormID, slipID uint, in ReviewSlipInput) (*dto.SlipResponse, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.SlipsReview); err != nil {
		return nil, err
	}
	slip, err := s.slips.FindByID(ctx, slipID)
	if err != nil {
		return nil, err
	}
	if slip == nil {
		return nil, ErrSlipNotFound
	}
	bill, err := s.bills.FindByID(ctx, slip.BillID)
	if err != nil {
		return nil, err
	}
	if bill == nil || bill.DormID != dormID {
		return nil, ErrSlipNotFound
	}

	var approve bool
	switch strings.TrimSpace(in.Action) {
	case "approve":
		approve = true
	case "reject":
		approve = false
	default:
		return nil, ErrInvalidSlipAction
	}
	if slip.Status != model.SlipStatusPending {
		return nil, ErrSlipStatusConflict
	}
	if bill.Status != model.BillStatusPendingSlip {
		return nil, ErrBillStatusConflict
	}

	now := time.Now()
	if approve {
		err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
			slip.Status = model.SlipStatusApproved
			slip.RejectReason = nil
			if err := s.slips.Save(ctx, slip); err != nil {
				return err
			}
			bill.Status = model.BillStatusPaid
			bill.PaidAt = &now
			return s.bills.Save(ctx, bill)
		})
	} else {
		reason := strings.TrimSpace(in.RejectReason)
		if reason == "" || utf8.RuneCountInString(reason) > MaxRejectReasonLen {
			return nil, ErrInvalidRejectReason
		}
		err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
			slip.Status = model.SlipStatusRejected
			slip.RejectReason = &reason
			if err := s.slips.Save(ctx, slip); err != nil {
				return err
			}
			bill.Status = model.BillStatusIssued
			return s.bills.Save(ctx, bill)
		})
	}
	if err != nil {
		return nil, err
	}

	slip.Bill = bill
	resp := dto.SlipFromModel(slip)
	return &resp, nil
}

// SlipFile returns the stored slip row for the owner/admin file download.
func (s *BillingService) SlipFile(ctx context.Context, actorID, dormID, slipID uint) (*model.PaymentSlip, error) {
	if _, _, err := s.requireAccessibleDorm(ctx, actorID, dormID, authz.SlipsRead); err != nil {
		return nil, err
	}
	slip, err := s.slips.FindByID(ctx, slipID)
	if err != nil {
		return nil, err
	}
	if slip == nil || slip.Bill == nil || slip.Bill.DormID != dormID {
		return nil, ErrSlipNotFound
	}
	return slip, nil
}

// SubmitSlip stores a tenant's payment slip for one of their bills and
// flips that bill to pending_slip, in one transaction. The file must be a
// JPEG, PNG, or WebP of at most 5 MB; it is stored under a random object
// key so the original filename never touches the storage layer. If the
// transaction fails after the object was written, it is removed again.
func (s *BillingService) SubmitSlip(ctx context.Context, userID, billID uint, file multipart.File, header *multipart.FileHeader, transferredAt *time.Time) (*dto.SlipResponse, error) {
	contract, err := s.requireActiveContract(ctx, userID, authz.TenantBillsSubmitSlip)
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
	switch bill.Status {
	case model.BillStatusPaid:
		return nil, ErrBillAlreadyPaid
	case model.BillStatusPendingSlip:
		return nil, ErrSlipAlreadyPending
	}

	if file == nil || header == nil {
		return nil, ErrInvalidFile
	}
	if header.Size < 0 || header.Size > MaxSlipFileSize {
		return nil, ErrInvalidFile
	}
	data, err := io.ReadAll(io.LimitReader(file, MaxSlipFileSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > MaxSlipFileSize {
		return nil, ErrInvalidFile
	}
	ext, ok := detectSlipImageExt(data)
	if !ok {
		return nil, ErrInvalidFile
	}

	name, err := randomSlipFileName(ext)
	if err != nil {
		return nil, err
	}
	if err := s.store.Put(ctx, name, SlipContentType(name), data); err != nil {
		return nil, err
	}

	userIDPtr := userID
	slip := &model.PaymentSlip{
		BillID:        bill.ID,
		UserID:        &userIDPtr,
		FilePath:      name,
		OriginalName:  sanitizeSlipName(header.Filename),
		TransferredAt: transferredAt,
		Status:        model.SlipStatusPending,
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.slips.Create(ctx, slip); err != nil {
			return err
		}
		bill.Status = model.BillStatusPendingSlip
		return s.bills.Save(ctx, bill)
	})
	if err != nil {
		_ = s.store.Delete(ctx, name)
		return nil, err
	}

	slip.Bill = bill
	resp := dto.SlipFromModel(slip)
	return &resp, nil
}

// MySlipFile returns the latest slip of one of the caller's bills.
func (s *BillingService) MySlipFile(ctx context.Context, userID, billID uint) (*model.PaymentSlip, error) {
	contract, err := s.requireActiveContract(ctx, userID, authz.TenantSlipsReadOwn)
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
	if slip == nil {
		return nil, ErrSlipNotFound
	}
	return slip, nil
}

// detectSlipImageExt sniffs the magic bytes of the three accepted image
// formats and returns the file extension to store.
func detectSlipImageExt(data []byte) (string, bool) {
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return "jpg", true
	}
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}) {
		return "png", true
	}
	if len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")) {
		return "webp", true
	}
	return "", false
}

// randomSlipFileName generates "<32 hex chars>.<ext>" from 16 random bytes
// so stored names never collide and never carry user input.
func randomSlipFileName(ext string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf) + "." + ext, nil
}

// SlipContentType maps a stored slip key to the HTTP content type of its
// image format, for both the object metadata on upload and the download
// response.
func SlipContentType(key string) string {
	switch strings.ToLower(strings.TrimPrefix(filepath.Ext(key), ".")) {
	case "jpg", "jpeg":
		return "image/jpeg"
	case "png":
		return "image/png"
	case "webp":
		return "image/webp"
	default:
		return "application/octet-stream"
	}
}

// sanitizeSlipName reduces an uploaded filename to its base name, capped
// to the VARCHAR(255) column.
func sanitizeSlipName(name string) string {
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	if r := []rune(name); len(r) > MaxSlipNameLen {
		return string(r[:MaxSlipNameLen])
	}
	return name
}
