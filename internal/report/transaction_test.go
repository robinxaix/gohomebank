package report

import (
	"path/filepath"
	"testing"

	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestTransactionRowsResolveNamesAndFilterTransactions(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	rows := TransactionRows(book, TransactionFilter{AccountIDs: []int{1}})

	if len(rows) != 2 {
		t.Fatalf("row count = %d, want 2", len(rows))
	}
	first := rows[0]
	if first.Date != 738522 {
		t.Fatalf("first Date = %d, want 738522", first.Date)
	}
	if first.AccountName != "Checking" {
		t.Fatalf("first AccountName = %q, want Checking", first.AccountName)
	}
	if first.PayeeName != "Local Store" {
		t.Fatalf("first PayeeName = %q, want Local Store", first.PayeeName)
	}
	if first.CategoryName != "Groceries" {
		t.Fatalf("first CategoryName = %q, want Groceries", first.CategoryName)
	}
	if got := first.Amount.String(); got != "-42.25" {
		t.Fatalf("first Amount = %q, want -42.25", got)
	}
	if first.Memo != "Groceries" {
		t.Fatalf("first Memo = %q, want Groceries", first.Memo)
	}

	second := rows[1]
	if second.Date != 738525 {
		t.Fatalf("second Date = %d, want 738525", second.Date)
	}
	if second.AccountName != "Checking" {
		t.Fatalf("second AccountName = %q, want Checking", second.AccountName)
	}
	if second.DestinationAccountName != "Japan Cash" {
		t.Fatalf("second DestinationAccountName = %q, want Japan Cash", second.DestinationAccountName)
	}
	if got := second.Amount.String(); got != "-10.50" {
		t.Fatalf("second Amount = %q, want -10.50", got)
	}
	if !second.HasDestinationAmount {
		t.Fatal("second HasDestinationAmount = false, want true")
	}
	if got := second.DestinationAmount.String(); got != "1500" {
		t.Fatalf("second DestinationAmount = %q, want 1500", got)
	}
	if second.Memo != "EUR to JPY transfer" {
		t.Fatalf("second Memo = %q, want EUR to JPY transfer", second.Memo)
	}
}

func TestTransactionRowsInBaseCurrencyConvertsAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	rows, err := TransactionRowsInBaseCurrency(book, TransactionFilter{AccountIDs: []int{2}})
	if err != nil {
		t.Fatalf("TransactionRowsInBaseCurrency returned error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	if rows[0].AccountName != "Savings" {
		t.Fatalf("AccountName = %q, want Savings", rows[0].AccountName)
	}
	if got := rows[0].Amount.String(); got != "92.59" {
		t.Fatalf("base Amount = %q, want 92.59", got)
	}
}

func TestTransactionRowsExpandedSplitsUsesSplitCategoryAmountAndMemo(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	rows := TransactionRowsExpandedSplits(book, TransactionFilter{AccountIDs: []int{1}})

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3 with two split rows and one transfer row", len(rows))
	}
	first := rows[0]
	if first.CategoryName != "Food" {
		t.Fatalf("first CategoryName = %q, want Food", first.CategoryName)
	}
	if got := first.Amount.String(); got != "-20.00" {
		t.Fatalf("first Amount = %q, want -20.00", got)
	}
	if first.Memo != "Produce" {
		t.Fatalf("first Memo = %q, want Produce", first.Memo)
	}

	second := rows[1]
	if second.CategoryName != "Groceries" {
		t.Fatalf("second CategoryName = %q, want Groceries", second.CategoryName)
	}
	if got := second.Amount.String(); got != "-22.25" {
		t.Fatalf("second Amount = %q, want -22.25", got)
	}
	if second.Memo != "Pantry" {
		t.Fatalf("second Memo = %q, want Pantry", second.Memo)
	}

	third := rows[2]
	if third.DestinationAccountName != "Japan Cash" {
		t.Fatalf("third DestinationAccountName = %q, want Japan Cash", third.DestinationAccountName)
	}
	if got := third.Amount.String(); got != "-10.50" {
		t.Fatalf("third Amount = %q, want -10.50", got)
	}
}

func TestTransactionRowsExpandedSplitsInBaseCurrencyConvertsAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	rows, err := TransactionRowsExpandedSplitsInBaseCurrency(book, TransactionFilter{AccountIDs: []int{1}})
	if err != nil {
		t.Fatalf("TransactionRowsExpandedSplitsInBaseCurrency returned error: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3 with two split rows and one transfer row", len(rows))
	}
	if rows[0].CategoryName != "Food" {
		t.Fatalf("first CategoryName = %q, want Food", rows[0].CategoryName)
	}
	if got := rows[0].Amount.String(); got != "-20.00" {
		t.Fatalf("first base Amount = %q, want -20.00", got)
	}
	if rows[1].CategoryName != "Groceries" {
		t.Fatalf("second CategoryName = %q, want Groceries", rows[1].CategoryName)
	}
	if got := rows[1].Amount.String(); got != "-22.25" {
		t.Fatalf("second base Amount = %q, want -22.25", got)
	}
	if rows[2].DestinationAccountName != "Japan Cash" {
		t.Fatalf("third DestinationAccountName = %q, want Japan Cash", rows[2].DestinationAccountName)
	}
	if !rows[2].HasDestinationAmount {
		t.Fatal("third HasDestinationAmount = false, want true")
	}
	if got := rows[2].DestinationAmount.String(); got != "9.49" {
		t.Fatalf("third base DestinationAmount = %q, want 9.49", got)
	}
}

func TestTransactionRowsFallsBackToNumericIDs(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[0].PayeeID = 99
	book.Transactions[0].CategoryID = 88

	rows := TransactionRows(book, TransactionFilter{PayeeIDs: []int{99}})

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	if rows[0].PayeeName != "99" {
		t.Fatalf("PayeeName = %q, want 99", rows[0].PayeeName)
	}
	if rows[0].CategoryName != "88" {
		t.Fatalf("CategoryName = %q, want 88", rows[0].CategoryName)
	}
}
