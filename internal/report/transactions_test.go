package report

import (
	"path/filepath"
	"testing"

	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestTransactionRowsInCurrencyConvertsRows(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	rows, err := TransactionRowsInCurrency(book, TransactionFilter{AccountIDs: []int{1}}, 2)
	if err != nil {
		t.Fatalf("TransactionRowsInCurrency returned error: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("row count = %d, want 2", len(rows))
	}
	if rows[0].AccountName != "Checking" {
		t.Fatalf("first AccountName = %q, want Checking", rows[0].AccountName)
	}
	if got := rows[0].Amount.String(); got != "-45.63" {
		t.Fatalf("first USD Amount = %q, want -45.63", got)
	}
	if got := rows[1].Amount.String(); got != "-11.34" {
		t.Fatalf("transfer USD Amount = %q, want -11.34", got)
	}
	if !rows[1].HasDestinationAmount {
		t.Fatal("transfer HasDestinationAmount = false, want true")
	}
	if got := rows[1].DestinationAmount.String(); got != "10.25" {
		t.Fatalf("transfer USD DestinationAmount = %q, want 10.25", got)
	}
}

func TestTransactionRowsExpandedSplitsInCurrencyConvertsSplitRows(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	rows, err := TransactionRowsExpandedSplitsInCurrency(book, TransactionFilter{AccountIDs: []int{1}}, 2)
	if err != nil {
		t.Fatalf("TransactionRowsExpandedSplitsInCurrency returned error: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3 with two split rows and one transfer row", len(rows))
	}
	if rows[0].CategoryName != "Food" {
		t.Fatalf("first CategoryName = %q, want Food", rows[0].CategoryName)
	}
	if got := rows[0].Amount.String(); got != "-21.60" {
		t.Fatalf("first split USD Amount = %q, want -21.60", got)
	}
	if rows[1].CategoryName != "Groceries" {
		t.Fatalf("second CategoryName = %q, want Groceries", rows[1].CategoryName)
	}
	if got := rows[1].Amount.String(); got != "-24.03" {
		t.Fatalf("second split USD Amount = %q, want -24.03", got)
	}
	if got := rows[2].Amount.String(); got != "-11.34" {
		t.Fatalf("transfer USD Amount = %q, want -11.34", got)
	}
	if !rows[2].HasDestinationAmount {
		t.Fatal("transfer HasDestinationAmount = false, want true")
	}
	if got := rows[2].DestinationAmount.String(); got != "10.25" {
		t.Fatalf("transfer USD DestinationAmount = %q, want 10.25", got)
	}
}
