package animals

import "testing"

func TestFormatAnimalNo_BuffaloAndCattle(t *testing.T) {
	if got := FormatAnimalNo("BUFFALO", 1); got != "BF-001" {
		t.Fatalf("buffalo = %s", got)
	}
	if got := FormatAnimalNo("CATTLE", 12); got != "CT-012" {
		t.Fatalf("cattle = %s", got)
	}
	if got := FormatAnimalNo("BUFFALO", 1000); got != "BF-1000" {
		t.Fatalf("wide serial = %s", got)
	}
}
