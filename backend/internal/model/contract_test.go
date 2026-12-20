package model

import "testing"

func TestIsValidContractStatus(t *testing.T) {
	t.Parallel()

	for _, status := range []string{ContractStatusActive, ContractStatusEnded} {
		if !IsValidContractStatus(status) {
			t.Fatalf("expected %q to be valid", status)
		}
	}

	for _, status := range []string{"", "ACTIVE", "Ended", "pending", "closed", "active "} {
		if IsValidContractStatus(status) {
			t.Fatalf("expected %q to be invalid", status)
		}
	}
}
