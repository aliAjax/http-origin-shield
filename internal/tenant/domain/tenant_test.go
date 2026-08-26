package domain

import "testing"

func TestTenantValidateRejectsInvalidID(t *testing.T) {
	if err := (Tenant{ID: "bad id", MaxEntries: 1, MaxBytes: 1}).Validate(); err == nil {
		t.Fatal("expected invalid id error")
	}
}
