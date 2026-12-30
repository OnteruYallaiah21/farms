package money

import "testing"

func TestFromRupeesPaise(t *testing.T) {
	got, err := FromRupeesPaise(420, 50)
	if err != nil {
		t.Fatal(err)
	}
	if got.Paise() != 42050 {
		t.Fatalf("paise = %d, want 42050", got.Paise())
	}
}

func TestFromRupeesPaise_RejectsInvalidPaise(t *testing.T) {
	if _, err := FromRupeesPaise(1, 100); err == nil {
		t.Fatal("expected error")
	}
}
