package report

import (
	"path/filepath"
	"testing"

	"github.com/robinxaix/gohomebank/internal/money"
	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestAmountToBaseCurrencyConvertsUsingCurrencyRate(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	amount := money.NewMinorUnits(10800, 2)

	converted, err := AmountToBaseCurrency(book, amount, 2)
	if err != nil {
		t.Fatalf("AmountToBaseCurrency returned error: %v", err)
	}

	if got := converted.String(); got != "100.00" {
		t.Fatalf("converted amount = %q, want 100.00", got)
	}
}

func TestAmountToBaseCurrencyLeavesBaseCurrencyUnchanged(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	amount := money.NewMinorUnits(1234, 2)

	converted, err := AmountToBaseCurrency(book, amount, 1)
	if err != nil {
		t.Fatalf("AmountToBaseCurrency returned error: %v", err)
	}

	if got := converted.String(); got != "12.34" {
		t.Fatalf("converted amount = %q, want 12.34", got)
	}
}

func TestAmountToCurrencyConvertsViaBaseCurrency(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	amount := money.NewMinorUnits(4775, 2)

	converted, err := AmountToCurrency(book, amount, 1, 2)
	if err != nil {
		t.Fatalf("AmountToCurrency returned error: %v", err)
	}

	if got := converted.String(); got != "51.57" {
		t.Fatalf("converted amount = %q, want 51.57", got)
	}
}
