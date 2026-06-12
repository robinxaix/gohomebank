package xhb

import (
	"github.com/robinxaix/gohomebank/internal/upgrade"
	"testing"
)

func TestParseVersion(t *testing.T) {
	tests := []struct {
		v, d       string
		wantFV     float64
		wantDV     int
	}{
		{"1.6", "051000", 1.6, 51000},
		{"1.3", "050100", 1.3, 50100},
		{"0.9", "0", 0.9, 0},
		{"0.1", "", 0.1, 0},
		{"", "", 0.1, 0},           // empty v => 0.0 => 0.1
		{"0.0", "", 0.1, 0},        // 0.0 => 0.1
		{"5.0", "50000", 1.0, 50000}, // 5.0 => 1.0 (historical mistake)
		{"1.0", "50000", 1.0, 50000},
		{"1.4", "50300", 1.4, 50300},
	}

	for _, tt := range tests {
		got := upgrade.ParseVersion(tt.v, tt.d)
		if got.FileVersion != tt.wantFV {
			t.Errorf("ParseVersion(%q, %q).FileVersion = %f, want %f", tt.v, tt.d, got.FileVersion, tt.wantFV)
		}
		if got.DataVersion != tt.wantDV {
			t.Errorf("ParseVersion(%q, %q).DataVersion = %d, want %d", tt.v, tt.d, got.DataVersion, tt.wantDV)
		}
	}
}

func TestParseVersionWhitespace(t *testing.T) {
	got := upgrade.ParseVersion(" 1.6 ", " 51000 ")
	if got.FileVersion != 1.6 {
		t.Errorf("FileVersion = %f, want 1.6", got.FileVersion)
	}
	if got.DataVersion != 51000 {
		t.Errorf("DataVersion = %d, want 51000", got.DataVersion)
	}
}
