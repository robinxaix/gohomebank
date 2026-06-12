package money

import "testing"

func TestParseStoresFixedPrecisionMinorUnits(t *testing.T) {
	tests := []struct {
		input      string
		scale      int
		minorUnits int64
		formatted  string
	}{
		{input: "100.50", scale: 2, minorUnits: 10050, formatted: "100.50"},
		{input: "-42.25", scale: 2, minorUnits: -4225, formatted: "-42.25"},
		{input: "5", scale: 2, minorUnits: 500, formatted: "5.00"},
		{input: "0.41999999999999998", scale: 2, minorUnits: 42, formatted: "0.42"},
		{input: "158.141717", scale: 6, minorUnits: 158141717, formatted: "158.141717"},
	}

	for _, tt := range tests {
		amount, err := Parse(tt.input, tt.scale)
		if err != nil {
			t.Fatalf("Parse(%q, %d) returned error: %v", tt.input, tt.scale, err)
		}
		if amount.MinorUnits() != tt.minorUnits {
			t.Fatalf("Parse(%q, %d).MinorUnits = %d, want %d", tt.input, tt.scale, amount.MinorUnits(), tt.minorUnits)
		}
		if amount.String() != tt.formatted {
			t.Fatalf("Parse(%q, %d).String = %q, want %q", tt.input, tt.scale, amount.String(), tt.formatted)
		}
	}
}

func TestParseRoundsHalfAwayFromZero(t *testing.T) {
	tests := []struct {
		input      string
		minorUnits int64
		formatted  string
	}{
		{input: "1.004", minorUnits: 100, formatted: "1.00"},
		{input: "1.005", minorUnits: 101, formatted: "1.01"},
		{input: "-1.005", minorUnits: -101, formatted: "-1.01"},
	}

	for _, tt := range tests {
		amount, err := Parse(tt.input, 2)
		if err != nil {
			t.Fatalf("Parse(%q, 2) returned error: %v", tt.input, err)
		}
		if amount.MinorUnits() != tt.minorUnits {
			t.Fatalf("Parse(%q, 2).MinorUnits = %d, want %d", tt.input, amount.MinorUnits(), tt.minorUnits)
		}
		if amount.String() != tt.formatted {
			t.Fatalf("Parse(%q, 2).String = %q, want %q", tt.input, amount.String(), tt.formatted)
		}
	}
}

func TestAddRequiresMatchingScale(t *testing.T) {
	left, err := Parse("0.10", 2)
	if err != nil {
		t.Fatalf("Parse left returned error: %v", err)
	}
	right, err := Parse("0.20", 2)
	if err != nil {
		t.Fatalf("Parse right returned error: %v", err)
	}

	sum, err := left.Add(right)
	if err != nil {
		t.Fatalf("Add returned error: %v", err)
	}
	if sum.String() != "0.30" {
		t.Fatalf("sum.String = %q, want 0.30", sum.String())
	}

	otherScale, err := Parse("0.300", 3)
	if err != nil {
		t.Fatalf("Parse otherScale returned error: %v", err)
	}
	if _, err := sum.Add(otherScale); err == nil {
		t.Fatal("Add with mismatched scale returned nil error")
	}
}

func TestParseRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"", "abc", "1.2.3", "--1"} {
		if _, err := Parse(input, 2); err == nil {
			t.Fatalf("Parse(%q, 2) returned nil error", input)
		}
	}
}
