package upgrade

import (
	"testing"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

func TestApplyRejectsFutureFileVersion(t *testing.T) {
	book := &model.Book{Version: "2.0", DataVersion: "051000"}
	_, err := Apply(book)
	if err == nil {
		t.Fatal("Apply should reject files with version > 1.6")
	}
}

func TestApplyNoUpgradeForCurrentVersion(t *testing.T) {
	book := &model.Book{Version: "1.6", DataVersion: "051000"}
	result, err := Apply(book)
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}
	if len(result.UpgradesApplied) != 0 {
		t.Errorf("UpgradesApplied = %v, want empty for current version", result.UpgradesApplied)
	}
	if result.SanityNeeded {
		t.Error("SanityNeeded should be false for current version")
	}
}

func TestApplyV10FlagToStatusMigration(t *testing.T) {
	// Use v="0.9" with DataVersion="50900" so v14_59 does NOT re-run.
	// This isolates the v10 flag-to-status migration.
	book := &model.Book{
		Version:     "0.9",
		DataVersion: "50900",
		Accounts:    []model.Account{{Key: 1, Name: "Checking"}},
		Transactions: []model.Transaction{
			{AccountID: 1, Flags: model.OLDF_VALID, ParsedAmount: money.NewMinorUnits(1000, 2)},
			{AccountID: 1, Flags: model.OLDF_REMIND, ParsedAmount: money.NewMinorUnits(-500, 2)},
			{AccountID: 1, Flags: 0, ParsedAmount: money.NewMinorUnits(2000, 2)},
		},
	}
	_, err := Apply(book)
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}

	// OLDF_VALID -> TXN_STATUS_RECONCILED
	if book.Transactions[0].Status != model.TXN_STATUS_RECONCILED {
		t.Errorf("txn[0].Status = %d, want TXN_STATUS_RECONCILED", book.Transactions[0].Status)
	}
	if book.Transactions[0].Flags&model.OLDF_VALID != 0 {
		t.Error("OLDF_VALID should have been cleared")
	}

	// OLDF_REMIND -> TXN_OLDSTATUS_REMIND (3)
	if book.Transactions[1].Status != model.TXN_OLDSTATUS_REMIND {
		t.Errorf("txn[1].Status = %d, want TXN_OLDSTATUS_REMIND", book.Transactions[1].Status)
	}
	if book.Transactions[1].Flags&model.OLDF_REMIND != 0 {
		t.Error("OLDF_REMIND should have been cleared from flags")
	}

	// No flags -> NONE
	if book.Transactions[2].Status != model.TXN_STATUS_NONE {
		t.Errorf("txn[2].Status = %d, want TXN_STATUS_NONE", book.Transactions[2].Status)
	}
}

func TestApplyV11FlagToStatusForFavorites(t *testing.T) {
	book := &model.Book{
		Version:  "1.0",
		Accounts: []model.Account{{Key: 1, Name: "Checking"}},
		Favorites: []model.Favorite{
			{AccountID: 1, Flags: model.OLDF_VALID, ParsedAmount: money.NewMinorUnits(1000, 2)},
		},
	}
	_, err := Apply(book)
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}
	if book.Favorites[0].Status != model.TXN_STATUS_RECONCILED {
		t.Errorf("fav[0].Status = %d, want TXN_STATUS_RECONCILED", book.Favorites[0].Status)
	}
}

func TestApplyV14PaymodeMigration(t *testing.T) {
	book := &model.Book{
		Version:     "1.3",
		DataVersion: "50900",
		Accounts:    []model.Account{{Key: 1, Name: "Checking"}, {Key: 2, Name: "Savings"}},
		Transactions: []model.Transaction{
			{AccountID: 1, DstAccountID: 2, Paymode: model.OLDPAYMODE_INTXFER, ParsedAmount: money.NewMinorUnits(-1000, 2)},
		},
		Favorites: []model.Favorite{
			{AccountID: 1, DstAccountID: 2, Paymode: model.OLDPAYMODE_INTXFER, ParsedAmount: money.NewMinorUnits(-500, 2)},
		},
		Assignments: []model.Assignment{
			{Key: 3, Position: 0},
		},
	}
	_, err := Apply(book)
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}

	// After v14: paymode=5 -> OF_INTXFER flag + PAYMODE_NONE
	if book.Transactions[0].Flags&model.OF_INTXFER == 0 {
		t.Error("txn should have OF_INTXFER flag set")
	}
	if book.Transactions[0].Paymode != model.PAYMODE_NONE {
		t.Errorf("txn paymode = %d, want PAYMODE_NONE", book.Transactions[0].Paymode)
	}

	if book.Favorites[0].Flags&model.OF_INTXFER == 0 {
		t.Error("fav should have OF_INTXFER flag set")
	}
	if book.Favorites[0].Paymode != model.PAYMODE_NONE {
		t.Errorf("fav paymode = %d, want PAYMODE_NONE", book.Favorites[0].Paymode)
	}

	if book.Assignments[0].Position != 3 {
		t.Errorf("assignment position = %d, want 3 (from key)", book.Assignments[0].Position)
	}
}

func TestApplyV14_59RemindMigration(t *testing.T) {
	book := &model.Book{
		Version:     "1.4",
		DataVersion: "50800",
		Accounts:    []model.Account{{Key: 1, Name: "Checking"}},
		Transactions: []model.Transaction{
			{AccountID: 1, Status: model.TXN_OLDSTATUS_REMIND, ParsedAmount: money.NewMinorUnits(-100, 2)},
			{AccountID: 1, Status: model.TXN_OLDSTATUS_VOID, ParsedAmount: money.NewMinorUnits(-200, 2)},
		},
		Favorites: []model.Favorite{
			{AccountID: 1, Flags: model.OLDF_AUTO | model.OLDF_LIMIT, RecurrenceFlags: 0, ParsedAmount: money.NewMinorUnits(-50, 2)},
		},
	}
	_, err := Apply(book)
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}

	// Remind: status=3 -> OF_REMIND flag, status=0
	if book.Transactions[0].Flags&model.OF_REMIND == 0 {
		t.Error("txn[0] should have OF_REMIND flag")
	}
	if book.Transactions[0].Status != 0 {
		t.Errorf("txn[0].Status = %d, want 0", book.Transactions[0].Status)
	}

	// Void: status=4 -> status=3
	if book.Transactions[1].Status != model.TXN_STATUS_VOID {
		t.Errorf("txn[1].Status = %d, want TXN_STATUS_VOID (3)", book.Transactions[1].Status)
	}

	// Favorite: OLDF_AUTO|OLDF_LIMIT moved to RecurrenceFlags
	if book.Favorites[0].RecurrenceFlags&model.TF_RECUR == 0 {
		t.Error("fav should have TF_RECUR")
	}
	if book.Favorites[0].RecurrenceFlags&model.TF_LIMIT == 0 {
		t.Error("fav should have TF_LIMIT")
	}
	if book.Favorites[0].Flags&(model.OLDF_AUTO|model.OLDF_LIMIT) != 0 {
		t.Error("OLDF_AUTO/OLDF_LIMIT should have been cleared from fav.Flags")
	}
}

func TestApplyV12BaseCurrency(t *testing.T) {
	book := &model.Book{
		Version:     "1.1",
		DataVersion: "0",
		Currencies:  []model.Currency{{Key: 5, ISOCode: "EUR"}},
	}
	_, err := Apply(book)
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}
	if book.BaseCurrencyID != 5 {
		t.Errorf("BaseCurrencyID = %d, want 5", book.BaseCurrencyID)
	}
}

func TestApplyV12_7ClosedAccountFlags(t *testing.T) {
	book := &model.Book{
		Version:   "1.4",
		DataVersion: "50100",
		Accounts: []model.Account{
			{Key: 1, Name: "Closed", Flags: model.AF_CLOSED},
			{Key: 2, Name: "Open", Flags: 0},
		},
	}
	_, err := Apply(book)
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}

	closed := book.Accounts[0]
	if closed.Flags&model.AF_NOSUMMARY == 0 {
		t.Error("closed account should have AF_NOSUMMARY")
	}
	if closed.Flags&model.AF_NOBUDGET == 0 {
		t.Error("closed account should have AF_NOBUDGET")
	}
	if closed.Flags&model.AF_NOREPORT == 0 {
		t.Error("closed account should have AF_NOREPORT")
	}

	open := book.Accounts[1]
	if open.Flags&(model.AF_NOSUMMARY|model.AF_NOBUDGET|model.AF_NOREPORT) != 0 {
		t.Error("open account should not have exclusion flags")
	}
}

func TestApplyV14_12AutoScheduleMode(t *testing.T) {
	tests := []struct {
		smode      int
		days       int
		wantSmode  int
	}{
		{0, 0, model.ARC_POSTMODE_PAYOUT},
		{1, 0, model.ARC_POSTMODE_DUEDATE},
		{1, 5, model.ARC_POSTMODE_ADVANCE},
	}
	for _, tt := range tests {
		book := &model.Book{
			Version:           "1.4",
			DataVersion:       "50500",
			AutoScheduleMode:  tt.smode,
			AutoScheduleDays:  tt.days,
		}
		_, err := Apply(book)
		if err != nil {
			t.Fatalf("Apply returned error: %v", err)
		}
		if book.AutoScheduleMode != tt.wantSmode {
			t.Errorf("smode=%d days=%d: got %d, want %d", tt.smode, tt.days, book.AutoScheduleMode, tt.wantSmode)
		}
	}
}

func TestApplyV02AccountKeyShift(t *testing.T) {
	// Use DataVersion="50904" to prevent later upgrades from interfering.
	book := &model.Book{
		Version:     "0.1",
		DataVersion: "50904",
		Accounts:    []model.Account{{Key: 1, Name: "Checking", Position: 1}, {Key: 2, Name: "Savings", Position: 2}},
		Transactions: []model.Transaction{
			{AccountID: 1, DstAccountID: 2, Flags: model.OF_INTXFER, ParsedAmount: money.NewMinorUnits(-100, 2)},
		},
		Favorites: []model.Favorite{
			{AccountID: 1, DstAccountID: 2, Flags: model.OF_INTXFER, ParsedAmount: money.NewMinorUnits(-50, 2)},
		},
	}
	_, err := Apply(book)
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}

	if book.Accounts[0].Key != 2 {
		t.Errorf("Account[0] key = %d, want 2 (shifted +1)", book.Accounts[0].Key)
	}
	if book.Accounts[1].Key != 3 {
		t.Errorf("Account[1] key = %d, want 3 (shifted +1)", book.Accounts[1].Key)
	}
	if book.Transactions[0].AccountID != 2 {
		t.Errorf("Transaction AccountID = %d, want 2", book.Transactions[0].AccountID)
	}
	if book.Transactions[0].DstAccountID != 3 {
		t.Errorf("Transaction DstAccountID = %d, want 3", book.Transactions[0].DstAccountID)
	}
	if book.Favorites[0].AccountID != 2 {
		t.Errorf("Favorite AccountID = %d, want 2", book.Favorites[0].AccountID)
	}
}

func TestApplyV07BudgetFlagInversion(t *testing.T) {
	book := &model.Book{
		Version: "0.6",
		Accounts: []model.Account{
			{Key: 1, Name: "Included", Flags: model.AF_OLDBUDGET},
			{Key: 2, Name: "Excluded", Flags: 0},
		},
	}
	_, err := Apply(book)
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}

	// Had AF_OLDBUDGET -> was included -> just clear old flag
	if book.Accounts[0].Flags&model.AF_NOBUDGET != 0 {
		t.Error("account with AF_OLDBUDGET should NOT have AF_NOBUDGET")
	}
	if book.Accounts[0].Flags&model.AF_OLDBUDGET != 0 {
		t.Error("AF_OLDBUDGET should have been cleared")
	}

	// No AF_OLDBUDGET -> was excluded -> set AF_NOBUDGET
	if book.Accounts[1].Flags&model.AF_NOBUDGET == 0 {
		t.Error("account without AF_OLDBUDGET should have AF_NOBUDGET")
	}
}

func TestApplyV13SequentialFavoriteKeys(t *testing.T) {
	book := &model.Book{
		Version: "1.2",
		Accounts: []model.Account{{Key: 1, Name: "Checking"}},
		Favorites: []model.Favorite{
			{AccountID: 1, Key: 10, ParsedAmount: money.NewMinorUnits(-50, 2)},
			{AccountID: 1, Key: 20, ParsedAmount: money.NewMinorUnits(-30, 2)},
		},
	}
	_, err := Apply(book)
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}
	if book.Favorites[0].Key != 1 || book.Favorites[1].Key != 2 {
		t.Errorf("favorite keys = %d, %d; want 1, 2", book.Favorites[0].Key, book.Favorites[1].Key)
	}
}
