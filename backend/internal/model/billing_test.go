package model

import "testing"

func TestIsValidBillStatus(t *testing.T) {
	t.Parallel()

	for _, status := range []string{BillStatusIssued, BillStatusPendingSlip, BillStatusPaid} {
		if !IsValidBillStatus(status) {
			t.Fatalf("expected %q to be valid", status)
		}
	}

	for _, status := range []string{"", "ISSUED", "Pending", "pending", "overdue", "issued "} {
		if IsValidBillStatus(status) {
			t.Fatalf("expected %q to be invalid", status)
		}
	}
}

func TestIsValidSlipStatus(t *testing.T) {
	t.Parallel()

	for _, status := range []string{SlipStatusPending, SlipStatusApproved, SlipStatusRejected} {
		if !IsValidSlipStatus(status) {
			t.Fatalf("expected %q to be valid", status)
		}
	}

	for _, status := range []string{"", "PENDING", "Approved", "cancelled", "pending "} {
		if IsValidSlipStatus(status) {
			t.Fatalf("expected %q to be invalid", status)
		}
	}
}
