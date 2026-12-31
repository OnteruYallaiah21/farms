package dailyactivity

import (
	"testing"
)

func TestNormalizeSession(t *testing.T) {
	tests := []struct {
		in    string
		want  string
		isErr bool
	}{
		{"morning", "MORNING", false},
		{" EVENING ", "EVENING", false},
		{"mid day", "MIDDAY", false},
		{"LUNCH", "LUNCH", false},
		{"other", "OTHER", false},
		{"invalid", "", true},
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
