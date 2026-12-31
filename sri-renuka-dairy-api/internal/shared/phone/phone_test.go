package phone

import "testing"

func TestOptional_NormalizesDigits(t *testing.T) {
	got, err := Optional("+91 98765 43210", "vendor_phone")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || *got != "919876543210" {
		t.Fatalf("phone = %v", got)
	}
}

func TestOptional_EmptyIsNil(t *testing.T) {
	got, err := Optional("  ", "seller_phone")
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatalf("phone = %v", got)
	}
}
