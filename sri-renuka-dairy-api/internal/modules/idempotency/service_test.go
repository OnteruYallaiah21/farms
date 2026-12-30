package idempotency

import "testing"

func TestHashPayloadIsStableForSameDecodedBody(t *testing.T) {
	first, err := HashPayload("POST", "/api/v1/financial-entries", map[string]any{
		"amount_inr": "2500.00",
		"category":   "FEED",
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := HashPayload("post", "/api/v1/financial-entries", map[string]any{
		"category":   "FEED",
		"amount_inr": "2500.00",
	})
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("hash mismatch: %s vs %s", first, second)
	}
	changed, err := HashPayload("POST", "/api/v1/financial-entries", map[string]any{
		"amount_inr": "2500.01",
		"category":   "FEED",
	})
	if err != nil {
		t.Fatal(err)
	}
	if changed == first {
		t.Fatal("changed payload produced the same hash")
	}
}

func TestNormalizeKeyRejectsShortValues(t *testing.T) {
	if _, err := normalizeKey("short"); err == nil {
		t.Fatal("expected validation error")
	}
	if _, err := normalizeKey("  finance-01  "); err != nil {
		t.Fatalf("valid key rejected: %v", err)
	}
}
