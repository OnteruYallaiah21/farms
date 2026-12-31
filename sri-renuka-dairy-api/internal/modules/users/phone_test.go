package users

import "testing"

func TestNormalizePhone_StripsNonDigits(t *testing.T) {
	got := normalizePhone("+91 98765 43210")
	if got == nil || *got != "919876543210" {
		t.Fatalf("phone = %v", got)
	}
}
