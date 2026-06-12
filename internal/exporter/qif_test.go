package exporter

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestWriteQIFAccountExportsTransactionsForSingleAccount(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var out bytes.Buffer
	if err := WriteQIFAccount(&out, book, 1); err != nil {
		t.Fatalf("WriteQIFAccount returned error: %v", err)
	}

	output := out.String()
	for _, want := range []string{
		"!Type:Bank",
		"D2023-01-02",
		"T-42.25",
		"PLocal Store",
		"^",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("QIF output missing %q:\n%s", want, output)
		}
	}
}

func TestWriteQIFAccountExportsTransferAsCategory(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var out bytes.Buffer
	if err := WriteQIFAccount(&out, book, 1); err != nil {
		t.Fatalf("WriteQIFAccount returned error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "L[Japan Cash]") {
		t.Fatalf("QIF output missing transfer category L[Japan Cash]:\n%s", output)
	}
}

func TestWriteQIFAllAccountsWritesAccountBlocks(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var out bytes.Buffer
	if err := WriteQIFAllAccounts(&out, book); err != nil {
		t.Fatalf("WriteQIFAllAccounts returned error: %v", err)
	}

	output := out.String()
	for _, want := range []string{
		"!Account",
		"NChecking",
		"TBank",
		"NSavings",
		"NJapan Cash",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("QIF output missing %q:\n%s", want, output)
		}
	}

	// Count !Account blocks
	accountCount := strings.Count(output, "!Account")
	if accountCount < 3 {
		t.Fatalf("expected at least 3 !Account blocks, got %d:\n%s", accountCount, output)
	}
}

func TestWriteQIFAccountExportsSplits(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var out bytes.Buffer
	if err := WriteQIFAccount(&out, book, 1); err != nil {
		t.Fatalf("WriteQIFAccount returned error: %v", err)
	}

	output := out.String()
	// Split category: cat 1 = Food (no parent), cat 2 = Groceries (parent=1/Food)
	for _, want := range []string{
		"SFood",
		"SFood:Groceries",
		"EProduce",
		"EPantry",
		"$-20.00",
		"$-22.25",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("QIF output missing split field %q:\n%s", want, output)
		}
	}
}

func TestWriteQIFAccountExportsCheckNumber(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	// Set paymode=1 (check) and a check number on the first transaction
	book.Transactions[0].Paymode = 1
	book.Transactions[0].Number = "1042"

	var out bytes.Buffer
	if err := WriteQIFAccount(&out, book, 1); err != nil {
		t.Fatalf("WriteQIFAccount returned error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "N1042") {
		t.Fatalf("QIF output missing check number N1042:\n%s", output)
	}
}

func TestWriteQIFAccountExportsStatus(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	// Transaction 1 (account 1): status=2 (reconciled) → CR
	// Transaction 4 (account 1): status=0 (none) → no C line

	var out bytes.Buffer
	if err := WriteQIFAccount(&out, book, 1); err != nil {
		t.Fatalf("WriteQIFAccount returned error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "CR") {
		t.Fatalf("QIF output missing reconciled status CR:\n%s", output)
	}

	// Test cleared status by modifying a transaction
	book.Transactions[3].Status = 1 // transfer transaction, set to cleared

	var out2 bytes.Buffer
	if err := WriteQIFAccount(&out2, book, 1); err != nil {
		t.Fatalf("WriteQIFAccount returned error: %v", err)
	}

	output2 := out2.String()
	if !strings.Contains(output2, "Cc") {
		t.Fatalf("QIF output missing cleared status Cc:\n%s", output2)
	}
}

func TestWriteQIFAccountReturnsErrorForMissingAccount(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var out bytes.Buffer
	err = WriteQIFAccount(&out, book, 999)
	if err == nil {
		t.Fatal("expected error for missing account, got nil")
	}
}

func TestWriteQIFAllAccountsIncludesAllAccountTypes(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	// Add different account types
	book.Accounts = append(book.Accounts, model.Account{
		Key:  4,
		Type: 2, // Cash
		Name: "Wallet",
	})
	book.Accounts = append(book.Accounts, model.Account{
		Key:  5,
		Type: 4, // Credit Card
		Name: "Visa",
	})

	var out bytes.Buffer
	if err := WriteQIFAllAccounts(&out, book); err != nil {
		t.Fatalf("WriteQIFAllAccounts returned error: %v", err)
	}

	output := out.String()
	for _, want := range []string{
		"TCash",
		"TCCard",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("QIF output missing account type %q:\n%s", want, output)
		}
	}
}

func TestQIFAccountTypeMapping(t *testing.T) {
	tests := []struct {
		accountType int
		want        string
	}{
		{1, "Bank"},
		{2, "Cash"},
		{3, "Oth A"},
		{4, "CCard"},
		{5, "Oth L"},
		{0, "Bank"},
		{99, "Bank"},
	}
	for _, tt := range tests {
		got := qifAccountType(tt.accountType)
		if got != tt.want {
			t.Errorf("qifAccountType(%d) = %q, want %q", tt.accountType, got, tt.want)
		}
	}
}

func TestCategoryFullName(t *testing.T) {
	categories := []model.Category{
		{Key: 1, ParentID: 0, Name: "Food"},
		{Key: 2, ParentID: 1, Name: "Groceries"},
		{Key: 3, ParentID: 2, Name: "Organic"},
	}

	tests := []struct {
		categoryID int
		want       string
	}{
		{0, ""},
		{1, "Food"},
		{2, "Food:Groceries"},
		{3, "Food:Groceries:Organic"},
		{99, ""},
	}

	for _, tt := range tests {
		got := categoryFullName(categories, tt.categoryID)
		if got != tt.want {
			t.Errorf("categoryFullName(%d) = %q, want %q", tt.categoryID, got, tt.want)
		}
	}
}

func TestWriteQIFAccountSkipsPositiveAmountTransfers(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	// Add a positive-amount transfer to account 1
	book.Transactions = append(book.Transactions, model.Transaction{
		Date:         738530,
		Amount:       "50.00",
		ParsedAmount: money.NewMinorUnits(5000, 2),
		AccountID:    1,
		DstAccountID: 2,
		Memo:         "Positive transfer",
	})

	var out bytes.Buffer
	if err := WriteQIFAccount(&out, book, 1); err != nil {
		t.Fatalf("WriteQIFAccount returned error: %v", err)
	}

	output := out.String()
	if strings.Contains(output, "Positive transfer") {
		t.Fatalf("QIF output should skip positive-amount transfer but included it:\n%s", output)
	}
}

func TestWriteQIFAllAccountsIncludesPositiveAmountTransfers(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	// Add a positive-amount transfer to account 1
	book.Transactions = append(book.Transactions, model.Transaction{
		Date:         738530,
		Amount:       "50.00",
		ParsedAmount: money.NewMinorUnits(5000, 2),
		AccountID:    1,
		DstAccountID: 2,
		Memo:         "Positive transfer",
	})

	var out bytes.Buffer
	if err := WriteQIFAllAccounts(&out, book); err != nil {
		t.Fatalf("WriteQIFAllAccounts returned error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "Positive transfer") {
		t.Fatalf("QIF output should include positive-amount transfer with allxfer=true:\n%s", output)
	}
}
