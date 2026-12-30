package animals

import "testing"

func TestParseMoney(t *testing.T) {
	got, err := parseMoney("85000")
	if err != nil {
		t.Fatal(err)
	}
	if got != "85000.00" {
		t.Fatalf("got %s", got)
	}
	if _, err := parseMoney("0"); err == nil {
		t.Fatal("expected zero money to fail")
	}
}
