package report

import (
	"path/filepath"
	"testing"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestAccountBalancesFromMinimalBook(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	balances, err := AccountBalances(book)
	if err != nil {
		t.Fatalf("AccountBalances returned error: %v", err)
	}

	tests := []struct {
		accountID int
		minorUnit int64
		formatted string
	}{
		{accountID: 1, minorUnit: 4775, formatted: "47.75"},
		{accountID: 2, minorUnit: 35000, formatted: "350.00"},
		{accountID: 3, minorUnit: 1750, formatted: "1750"},
	}

	for _, tt := range tests {
		balance, ok := balances[tt.accountID]
		if !ok {
			t.Fatalf("missing balance for account %d", tt.accountID)
		}
		if balance.MinorUnits() != tt.minorUnit {
			t.Fatalf("account %d minor units = %d, want %d", tt.accountID, balance.MinorUnits(), tt.minorUnit)
		}
		if balance.String() != tt.formatted {
			t.Fatalf("account %d balance = %q, want %q", tt.accountID, balance.String(), tt.formatted)
		}
	}
}

func TestAccountBalancesWithFilterAppliesTransactionStatusFilter(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	balances, err := AccountBalancesWithFilter(book, TransactionFilter{Statuses: []int{2}})
	if err != nil {
		t.Fatalf("AccountBalancesWithFilter returned error: %v", err)
	}

	tests := []struct {
		accountID int
		formatted string
	}{
		{accountID: 1, formatted: "58.25"},
		{accountID: 2, formatted: "250.00"},
		{accountID: 3, formatted: "500"},
	}

	for _, tt := range tests {
		balance, ok := balances[tt.accountID]
		if !ok {
			t.Fatalf("missing balance for account %d", tt.accountID)
		}
		if balance.String() != tt.formatted {
			t.Fatalf("account %d filtered balance = %q, want %q", tt.accountID, balance.String(), tt.formatted)
		}
	}
}

func TestAccountBalancesWithFilterAppliesDateRangeFilter(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	balances, err := AccountBalancesWithFilter(book, TransactionFilter{MinDate: 738522, MaxDate: 738522})
	if err != nil {
		t.Fatalf("AccountBalancesWithFilter returned error: %v", err)
	}

	tests := []struct {
		accountID int
		formatted string
	}{
		{accountID: 1, formatted: "58.25"},
		{accountID: 2, formatted: "250.00"},
		{accountID: 3, formatted: "500"},
	}

	for _, tt := range tests {
		balance, ok := balances[tt.accountID]
		if !ok {
			t.Fatalf("missing balance for account %d", tt.accountID)
		}
		if balance.String() != tt.formatted {
			t.Fatalf("account %d date-filtered balance = %q, want %q", tt.accountID, balance.String(), tt.formatted)
		}
	}
}

func TestAccountBalancesRejectsMismatchedScales(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[0].ParsedAmount = book.Accounts[2].InitialAmount

	if _, err := AccountBalances(book); err == nil {
		t.Fatal("AccountBalances returned nil error for mismatched account transaction scale")
	}
}

func TestAccountBalancesInBaseCurrencyConvertsAccountBalances(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	balances, err := AccountBalancesInBaseCurrency(book)
	if err != nil {
		t.Fatalf("AccountBalancesInBaseCurrency returned error: %v", err)
	}

	tests := []struct {
		accountID int
		formatted string
	}{
		{accountID: 1, formatted: "47.75"},
		{accountID: 2, formatted: "324.07"},
		{accountID: 3, formatted: "11.07"},
	}

	for _, tt := range tests {
		balance, ok := balances[tt.accountID]
		if !ok {
			t.Fatalf("missing balance for account %d", tt.accountID)
		}
		if balance.String() != tt.formatted {
			t.Fatalf("account %d base balance = %q, want %q", tt.accountID, balance.String(), tt.formatted)
		}
	}
}

func TestAccountBalancesInBaseCurrencyWithFilterConvertsFilteredBalances(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	balances, err := AccountBalancesInBaseCurrencyWithFilter(book, TransactionFilter{Statuses: []int{2}})
	if err != nil {
		t.Fatalf("AccountBalancesInBaseCurrencyWithFilter returned error: %v", err)
	}

	tests := []struct {
		accountID int
		formatted string
	}{
		{accountID: 1, formatted: "58.25"},
		{accountID: 2, formatted: "231.48"},
		{accountID: 3, formatted: "3.16"},
	}

	for _, tt := range tests {
		balance, ok := balances[tt.accountID]
		if !ok {
			t.Fatalf("missing balance for account %d", tt.accountID)
		}
		if balance.String() != tt.formatted {
			t.Fatalf("account %d filtered base balance = %q, want %q", tt.accountID, balance.String(), tt.formatted)
		}
	}
}

func TestAccountBalancesInCurrencyConvertsAccountBalancesToSelectedCurrency(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	balances, err := AccountBalancesInCurrency(book, 2)
	if err != nil {
		t.Fatalf("AccountBalancesInCurrency returned error: %v", err)
	}

	tests := []struct {
		accountID int
		formatted string
	}{
		{accountID: 1, formatted: "51.57"},
		{accountID: 2, formatted: "350.00"},
		{accountID: 3, formatted: "11.96"},
	}

	for _, tt := range tests {
		balance, ok := balances[tt.accountID]
		if !ok {
			t.Fatalf("missing balance for account %d", tt.accountID)
		}
		if balance.String() != tt.formatted {
			t.Fatalf("account %d selected-currency balance = %q, want %q", tt.accountID, balance.String(), tt.formatted)
		}
	}
}

func TestAccountBalanceRowsInCurrencyReturnsSortedRows(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	rows, err := AccountBalanceRowsInCurrency(book, 2)
	if err != nil {
		t.Fatalf("AccountBalanceRowsInCurrency returned error: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3", len(rows))
	}
	if rows[0].AccountName != "Checking" || rows[0].Balance.String() != "51.57" {
		t.Fatalf("first row = %+v, want Checking 51.57", rows[0])
	}
	if rows[1].AccountName != "Savings" || rows[1].Balance.String() != "350.00" {
		t.Fatalf("second row = %+v, want Savings 350.00", rows[1])
	}
	if rows[2].AccountName != "Japan Cash" || rows[2].Balance.String() != "11.96" {
		t.Fatalf("third row = %+v, want Japan Cash 11.96", rows[2])
	}
}

func TestAccountBalanceRowsResolveNamesAndSortByPosition(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Accounts[0].Position = 2
	book.Accounts[1].Position = 1
	book.Accounts[2].Position = 3

	rows, err := AccountBalanceRows(book)
	if err != nil {
		t.Fatalf("AccountBalanceRows returned error: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3", len(rows))
	}
	if rows[0].AccountID != 2 || rows[0].AccountName != "Savings" || rows[0].Balance.String() != "350.00" {
		t.Fatalf("first row = %+v, want Savings 350.00", rows[0])
	}
	if rows[1].AccountID != 1 || rows[1].AccountName != "Checking" || rows[1].Balance.String() != "47.75" {
		t.Fatalf("second row = %+v, want Checking 47.75", rows[1])
	}
	if rows[2].AccountID != 3 || rows[2].AccountName != "Japan Cash" || rows[2].Balance.String() != "1750" {
		t.Fatalf("third row = %+v, want Japan Cash 1750", rows[2])
	}
}

func TestAccountBalanceRowsWithFilterResolveStatusScopedRows(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	rows, err := AccountBalanceRowsWithFilter(book, TransactionFilter{Statuses: []int{2}})
	if err != nil {
		t.Fatalf("AccountBalanceRowsWithFilter returned error: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3", len(rows))
	}
	if rows[0].AccountName != "Checking" || rows[0].Balance.String() != "58.25" {
		t.Fatalf("first row = %+v, want Checking 58.25", rows[0])
	}
}

func TestAccountBalanceRowsInBaseCurrencyWithFilterResolveFilteredRows(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	rows, err := AccountBalanceRowsInBaseCurrencyWithFilter(book, TransactionFilter{MinDate: 738522, MaxDate: 738522})
	if err != nil {
		t.Fatalf("AccountBalanceRowsInBaseCurrencyWithFilter returned error: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3", len(rows))
	}
	if rows[0].AccountName != "Checking" || rows[0].Balance.String() != "58.25" {
		t.Fatalf("first row = %+v, want Checking 58.25", rows[0])
	}
	if rows[1].AccountName != "Savings" || rows[1].Balance.String() != "231.48" {
		t.Fatalf("second row = %+v, want Savings 231.48", rows[1])
	}
	if rows[2].AccountName != "Japan Cash" || rows[2].Balance.String() != "3.16" {
		t.Fatalf("third row = %+v, want Japan Cash 3.16", rows[2])
	}
}

func TestAccountBalancesExcludesVoidTransactions(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{
			{Key: 1, Name: "Checking", InitialAmount: money.NewMinorUnits(10000, 2)},
		},
		Transactions: []model.Transaction{
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-1000, 2), Status: model.TXN_STATUS_NONE},
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-2000, 2), Status: model.TXN_STATUS_VOID},
		},
	}

	balances, err := AccountBalances(book)
	if err != nil {
		t.Fatalf("AccountBalances returned error: %v", err)
	}

	// Void transaction should be excluded: 100.00 - 10.00 = 90.00
	if balances[1].String() != "90.00" {
		t.Errorf("balance = %q, want 90.00 (void excluded)", balances[1].String())
	}
}

func TestAccountBalancesExcludesRemindedTransactions(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{
			{Key: 1, Name: "Checking", InitialAmount: money.NewMinorUnits(10000, 2)},
		},
		Transactions: []model.Transaction{
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-1000, 2)},
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-3000, 2), Flags: model.OF_REMIND},
		},
	}

	// Default: reminded excluded
	balances, err := AccountBalances(book)
	if err != nil {
		t.Fatalf("AccountBalances returned error: %v", err)
	}
	if balances[1].String() != "90.00" {
		t.Errorf("balance = %q, want 90.00 (reminded excluded)", balances[1].String())
	}

	// With IncludeRemind: reminded included
	balancesWith, err := AccountBalancesWithFilter(book, TransactionFilter{IncludeRemind: true})
	if err != nil {
		t.Fatalf("AccountBalancesWithFilter returned error: %v", err)
	}
	if balancesWith[1].String() != "60.00" {
		t.Errorf("balance = %q, want 60.00 (reminded included)", balancesWith[1].String())
	}
}

func TestAccountBalancesExcludesImportedTransactions(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{
			{Key: 1, Name: "Checking", InitialAmount: money.NewMinorUnits(10000, 2)},
		},
		Transactions: []model.Transaction{
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-1000, 2)},
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-4000, 2), Flags: model.OF_ISIMPORT},
		},
	}

	balances, err := AccountBalances(book)
	if err != nil {
		t.Fatalf("AccountBalances returned error: %v", err)
	}

	// Imported transaction should always be excluded: 100.00 - 10.00 = 90.00
	if balances[1].String() != "90.00" {
		t.Errorf("balance = %q, want 90.00 (imported excluded)", balances[1].String())
	}
}

func TestAccountBalancesExcludesPastDueTransactions(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{
			{Key: 1, Name: "Checking", InitialAmount: money.NewMinorUnits(10000, 2)},
		},
		Transactions: []model.Transaction{
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-1000, 2)},
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-5000, 2), Flags: model.OF_ISPAST},
		},
	}

	balances, err := AccountBalances(book)
	if err != nil {
		t.Fatalf("AccountBalances returned error: %v", err)
	}

	// Past-due transaction should always be excluded
	if balances[1].String() != "90.00" {
		t.Errorf("balance = %q, want 90.00 (past-due excluded)", balances[1].String())
	}
}

func TestFilterTransactionsExcludeNonBalanceable(t *testing.T) {
	transactions := []model.Transaction{
		{AccountID: 1, ParsedAmount: money.NewMinorUnits(-1000, 2), Status: model.TXN_STATUS_NONE},
		{AccountID: 1, ParsedAmount: money.NewMinorUnits(-2000, 2), Status: model.TXN_STATUS_VOID},
		{AccountID: 1, ParsedAmount: money.NewMinorUnits(-3000, 2), Flags: model.OF_REMIND},
		{AccountID: 1, ParsedAmount: money.NewMinorUnits(-4000, 2), Flags: model.OF_ISIMPORT},
	}

	filtered := FilterTransactions(transactions, TransactionFilter{ExcludeNonBalanceable: true})
	if len(filtered) != 1 {
		t.Errorf("got %d transactions, want 1 (only normal)", len(filtered))
	}

	filteredWithRemind := FilterTransactions(transactions, TransactionFilter{ExcludeNonBalanceable: true, IncludeRemind: true})
	if len(filteredWithRemind) != 2 {
		t.Errorf("got %d transactions, want 2 (normal + reminded)", len(filteredWithRemind))
	}

	// Without ExcludeNonBalanceable, all pass through
	allFiltered := FilterTransactions(transactions, TransactionFilter{})
	if len(allFiltered) != 4 {
		t.Errorf("got %d transactions, want 4 (all)", len(allFiltered))
	}
}
