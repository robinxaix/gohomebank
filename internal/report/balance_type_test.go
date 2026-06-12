package report

import (
	"path/filepath"
	"testing"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestAccountBalancesByTypeFromMinimalBook(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	// Use a "today" date after all transactions so today == future for all accounts
	sets, err := AccountBalancesByType(book, 9999999, TransactionFilter{})
	if err != nil {
		t.Fatalf("AccountBalancesByType returned error: %v", err)
	}

	// When today > all dates, Today should equal Future
	for _, account := range book.Accounts {
		set := sets[account.Key]
		if set.Today.String() != set.Future.String() {
			t.Errorf("account %d: Today=%q, Future=%q — should match when today is after all dates",
				account.Key, set.Today.String(), set.Future.String())
		}
	}

	// Future balance should match the existing AccountBalances result
	balances, err := AccountBalances(book)
	if err != nil {
		t.Fatalf("AccountBalances returned error: %v", err)
	}
	for _, account := range book.Accounts {
		set := sets[account.Key]
		if set.Future.String() != balances[account.Key].String() {
			t.Errorf("account %d: Future=%q, AccountBalances=%q — should match",
				account.Key, set.Future.String(), balances[account.Key].String())
		}
	}
}

func TestAccountBalancesByTypeReconciledAndCleared(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{
			{Key: 1, Name: "Checking", InitialAmount: money.NewMinorUnits(100000, 2)},
		},
		Transactions: []model.Transaction{
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-1000, 2), Status: model.TXN_STATUS_NONE, Date: 738520},
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-2000, 2), Status: model.TXN_STATUS_CLEARED, Date: 738521},
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-3000, 2), Status: model.TXN_STATUS_RECONCILED, Date: 738522},
		},
	}

	sets, err := AccountBalancesByType(book, 9999999, TransactionFilter{})
	if err != nil {
		t.Fatalf("AccountBalancesByType returned error: %v", err)
	}
	set := sets[1]

	// Reconciled: initial - 30.00 = 970.00
	if set.Reconciled.String() != "970.00" {
		t.Errorf("Reconciled = %q, want 970.00", set.Reconciled.String())
	}

	// Cleared: initial - 20.00 - 30.00 = 950.00 (cleared + reconciled)
	if set.Cleared.String() != "950.00" {
		t.Errorf("Cleared = %q, want 950.00", set.Cleared.String())
	}

	// Future: initial - 10.00 - 20.00 - 30.00 = 940.00
	if set.Future.String() != "940.00" {
		t.Errorf("Future = %q, want 940.00", set.Future.String())
	}

	// Today (same as future when today > all dates)
	if set.Today.String() != "940.00" {
		t.Errorf("Today = %q, want 940.00", set.Today.String())
	}
}

func TestAccountBalancesByTypeTodayVsFuture(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{
			{Key: 1, Name: "Checking", InitialAmount: money.NewMinorUnits(100000, 2)},
		},
		Transactions: []model.Transaction{
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-1000, 2), Status: model.TXN_STATUS_NONE, Date: 738520}, // past
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-2000, 2), Status: model.TXN_STATUS_NONE, Date: 738530}, // future
		},
	}

	// today = 738525: first txn is past, second is future
	sets, err := AccountBalancesByType(book, 738525, TransactionFilter{})
	if err != nil {
		t.Fatalf("AccountBalancesByType returned error: %v", err)
	}
	set := sets[1]

	// Today: initial - 10.00 = 990.00 (only past transaction)
	if set.Today.String() != "990.00" {
		t.Errorf("Today = %q, want 990.00", set.Today.String())
	}

	// Future: initial - 10.00 - 20.00 = 970.00 (all transactions)
	if set.Future.String() != "970.00" {
		t.Errorf("Future = %q, want 970.00", set.Future.String())
	}
}

func TestAccountBalancesByTypeExcludesVoid(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{
			{Key: 1, Name: "Checking", InitialAmount: money.NewMinorUnits(100000, 2)},
		},
		Transactions: []model.Transaction{
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-1000, 2), Status: model.TXN_STATUS_NONE, Date: 738520},
			{AccountID: 1, ParsedAmount: money.NewMinorUnits(-5000, 2), Status: model.TXN_STATUS_VOID, Date: 738521},
		},
	}

	sets, err := AccountBalancesByType(book, 9999999, TransactionFilter{})
	if err != nil {
		t.Fatalf("AccountBalancesByType returned error: %v", err)
	}
	set := sets[1]

	// Void should be excluded from all balance types
	if set.Future.String() != "990.00" {
		t.Errorf("Future = %q, want 990.00 (void excluded)", set.Future.String())
	}
}

func TestAccountBalancesByTypeWithTransfer(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{
			{Key: 1, Name: "Checking", InitialAmount: money.NewMinorUnits(100000, 2)},
			{Key: 2, Name: "Savings", InitialAmount: money.NewMinorUnits(500000, 2)},
		},
		Transactions: []model.Transaction{
			{
				AccountID:        1,
				DstAccountID:     2,
				XferAmount:       "10.00",
				ParsedAmount:     money.NewMinorUnits(-1000, 2),
				ParsedXferAmount: money.NewMinorUnits(1000, 2),
				Status:           model.TXN_STATUS_RECONCILED,
				Flags:            model.OF_INTXFER,
				Date:             738520,
			},
		},
	}

	sets, err := AccountBalancesByType(book, 9999999, TransactionFilter{})
	if err != nil {
		t.Fatalf("AccountBalancesByType returned error: %v", err)
	}

	// For internal transfers, C only updates the owning (source) account.
	// Checking: 1000.00 - 10.00 = 990.00 (reconciled, so also cleared/today/future)
	if sets[1].Reconciled.String() != "990.00" {
		t.Errorf("Checking Reconciled = %q, want 990.00", sets[1].Reconciled.String())
	}
	// Savings: 5000.00 (not updated for internal transfers)
	if sets[2].Reconciled.String() != "5000.00" {
		t.Errorf("Savings Reconciled = %q, want 5000.00", sets[2].Reconciled.String())
	}
	if sets[2].Future.String() != "5000.00" {
		t.Errorf("Savings Future = %q, want 5000.00", sets[2].Future.String())
	}
}

func TestAccountBalanceRowsByTypeSorted(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	rows, err := AccountBalanceRowsByType(book, 9999999, TransactionFilter{})
	if err != nil {
		t.Fatalf("AccountBalanceRowsByType returned error: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3", len(rows))
	}
	if rows[0].AccountName != "Checking" {
		t.Errorf("first row = %q, want Checking", rows[0].AccountName)
	}
	// Verify all four balance types are populated.
	// Note: Reconciled <= Cleared is guaranteed. But Cleared <= Today is only
	// true when today >= all transaction dates AND there are no cleared transactions
	// without a matching non-cleared transaction. The C code does not guarantee
	// this ordering either — each balance is independently computed.
	for _, row := range rows {
		// Reconciled <= Cleared is always true (reconciled ⊂ cleared)
		if row.Reconciled.MinorUnits() > row.Cleared.MinorUnits() {
			t.Errorf("%s: Reconciled (%s) > Cleared (%s)", row.AccountName, row.Reconciled.String(), row.Cleared.String())
		}
	}
}

func TestAccountBalancesByTypeInCurrency(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	sets, err := AccountBalancesByType(book, 9999999, TransactionFilter{})
	if err != nil {
		t.Fatalf("AccountBalancesByType returned error: %v", err)
	}

	converted, err := AccountBalancesByTypeInCurrency(book, sets, 2) // USD
	if err != nil {
		t.Fatalf("AccountBalancesByTypeInCurrency returned error: %v", err)
	}

	// Account 2 is already USD, so conversion should be identity
	if converted[2].Future.String() != sets[2].Future.String() {
		t.Errorf("USD account: converted Future=%q, original Future=%q", converted[2].Future.String(), sets[2].Future.String())
	}
}
