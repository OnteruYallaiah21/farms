package feed

import "testing"

func TestNormalizeFeedType(t *testing.T) {
	got, err := NormalizeFeedType("dry fodder")
	if err != nil {
		t.Fatal(err)
	}
	if got != "DRY_FODDER" {
		t.Fatalf("feed type = %s", got)
	}
}

func TestParseQuantity(t *testing.T) {
	got, err := ParseQuantity("quantity_kg", "4.5")
	if err != nil {
		t.Fatal(err)
	}
	if got != "4.500" {
		t.Fatalf("quantity = %s", got)
	}
}
