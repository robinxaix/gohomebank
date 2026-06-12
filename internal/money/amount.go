package money

import (
	"fmt"
	"strconv"
	"strings"
)

type Amount struct {
	minorUnits int64
	scale      int
}

func Parse(input string, scale int) (Amount, error) {
	if scale < 0 {
		return Amount{}, fmt.Errorf("scale must be non-negative")
	}

	value := strings.TrimSpace(input)
	if value == "" {
		return Amount{}, fmt.Errorf("amount is empty")
	}

	negative := false
	if strings.HasPrefix(value, "-") {
		negative = true
		value = strings.TrimPrefix(value, "-")
	} else if strings.HasPrefix(value, "+") {
		value = strings.TrimPrefix(value, "+")
	}
	if value == "" || strings.HasPrefix(value, "-") || strings.HasPrefix(value, "+") {
		return Amount{}, fmt.Errorf("invalid amount %q", input)
	}

	parts := strings.Split(value, ".")
	if len(parts) > 2 {
		return Amount{}, fmt.Errorf("invalid amount %q", input)
	}

	whole := parts[0]
	if whole == "" {
		whole = "0"
	}
	if !allDigits(whole) {
		return Amount{}, fmt.Errorf("invalid amount %q", input)
	}

	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
		if !allDigits(fraction) {
			return Amount{}, fmt.Errorf("invalid amount %q", input)
		}
	}

	wholeUnits, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return Amount{}, fmt.Errorf("invalid amount %q: %w", input, err)
	}

	factor := pow10(scale)
	minor := wholeUnits * factor

	scaledFraction, roundUp, err := parseFraction(fraction, scale)
	if err != nil {
		return Amount{}, fmt.Errorf("invalid amount %q: %w", input, err)
	}
	minor += scaledFraction
	if roundUp {
		minor++
	}
	if negative {
		minor = -minor
	}

	return Amount{minorUnits: minor, scale: scale}, nil
}

func NewMinorUnits(minorUnits int64, scale int) Amount {
	return Amount{minorUnits: minorUnits, scale: scale}
}

func (a Amount) MinorUnits() int64 {
	return a.minorUnits
}

func (a Amount) Scale() int {
	return a.scale
}

func (a Amount) String() string {
	negative := a.minorUnits < 0
	value := a.minorUnits
	if negative {
		value = -value
	}

	factor := pow10(a.scale)
	whole := value / factor
	fraction := value % factor

	if a.scale == 0 {
		if negative {
			return fmt.Sprintf("-%d", whole)
		}
		return fmt.Sprintf("%d", whole)
	}

	formatted := fmt.Sprintf("%d.%0*d", whole, a.scale, fraction)
	if negative {
		return "-" + formatted
	}
	return formatted
}

func (a Amount) Add(other Amount) (Amount, error) {
	if a.scale != other.scale {
		return Amount{}, fmt.Errorf("cannot add amounts with scales %d and %d", a.scale, other.scale)
	}
	return Amount{minorUnits: a.minorUnits + other.minorUnits, scale: a.scale}, nil
}

func (a Amount) Negate() Amount {
	return Amount{minorUnits: -a.minorUnits, scale: a.scale}
}

func parseFraction(fraction string, scale int) (int64, bool, error) {
	if scale == 0 {
		if fraction == "" {
			return 0, false, nil
		}
		return 0, fraction[0] >= '5', nil
	}

	padded := fraction
	if len(padded) < scale {
		padded += strings.Repeat("0", scale-len(padded))
	}

	scaledText := padded[:scale]
	scaled, err := strconv.ParseInt(scaledText, 10, 64)
	if err != nil {
		return 0, false, err
	}

	roundUp := len(padded) > scale && padded[scale] >= '5'
	return scaled, roundUp, nil
}

func allDigits(value string) bool {
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

func pow10(scale int) int64 {
	factor := int64(1)
	for i := 0; i < scale; i++ {
		factor *= 10
	}
	return factor
}
