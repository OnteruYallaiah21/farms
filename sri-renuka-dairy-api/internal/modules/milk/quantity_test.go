package milk

import "testing"

func TestParseTemperatureC(t *testing.T) {
	got, err := ParseTemperatureC("38.2")
	if err != nil || got != "38.200" {
		t.Fatalf("ParseTemperatureC: got %q err %v", got, err)
	}
}

func TestNormalizeSession(t *testing.T) {
	tests := []struct {
		in    string
		want  string
		isErr bool
	}{
		{"morning", "MORNING", false},
		{"mid-day", "MIDDAY", false},
		{"mid day", "MIDDAY", false},
		{"LUNCH", "LUNCH", false},
		{"evening", "EVENING", false},
		{"other", "OTHER", false},
		{"", "", true},
	}
	for _, tc := range tests {
		got, err := NormalizeSession(tc.in)
		if tc.isErr {
			if err == nil {
				t.Fatalf("NormalizeSession(%q) expected error", tc.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("NormalizeSession(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("NormalizeSession(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
