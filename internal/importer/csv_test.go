package importer

import (
	"strings"
	"testing"

	"github.com/robinxaix/gohomebank/internal/model"
)

func TestReadTransactionsCSVParsesRows(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags,number",
		"738522,Checking,Local Store,Groceries,-42.25,6,2,\"Groceries, weekly\",errands,CHK-42",
		"",
	}, "\n"))

	rows, err := ReadTransactionsCSV(input, 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	row := rows[0]
	if row.Date != 738522 {
		t.Fatalf("Date = %d, want 738522", row.Date)
	}
	if row.Account != "Checking" {
		t.Fatalf("Account = %q, want Checking", row.Account)
	}
	if row.Payee != "Local Store" {
		t.Fatalf("Payee = %q, want Local Store", row.Payee)
	}
	if row.Category != "Groceries" {
		t.Fatalf("Category = %q, want Groceries", row.Category)
	}
	if got := row.Amount.String(); got != "-42.25" {
		t.Fatalf("Amount = %q, want -42.25", got)
	}
	if row.Paymode != 6 {
		t.Fatalf("Paymode = %d, want 6", row.Paymode)
	}
	if row.Status != 2 {
		t.Fatalf("Status = %d, want 2", row.Status)
	}
	if row.Memo != "Groceries, weekly" {
		t.Fatalf("Memo = %q, want quoted memo with comma", row.Memo)
	}
	if row.Tags != "errands" {
		t.Fatalf("Tags = %q, want errands", row.Tags)
	}
	if row.Number != "CHK-42" {
		t.Fatalf("Number = %q, want CHK-42", row.Number)
	}
}

func TestReadTransactionsCSVParsesTransferColumns(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags,number,destination_account,destination_amount",
		"738522,Checking,,,-42.25,0,0,Transfer,,TR-1,Savings,42.25",
	}, "\n"))

	rows, err := ReadTransactionsCSV(input, 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	row := rows[0]
	if row.DestinationAccount != "Savings" {
		t.Fatalf("DestinationAccount = %q, want Savings", row.DestinationAccount)
	}
	if !row.HasDestinationAmount {
		t.Fatal("HasDestinationAmount = false, want true")
	}
	if got := row.DestinationAmount.String(); got != "42.25" {
		t.Fatalf("DestinationAmount = %q, want 42.25", got)
	}
}

func TestReadTransactionsCSVDetectsTransferHintMetadata(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags,number,destination_account,destination_amount",
		"738522,Checking,,,-42.25,0,0,Transfer,,TR-1,Savings,",
		"738523,Checking,Local Store,Groceries,-12.00,6,2,Groceries,errands,CHK-12,,",
	}, "\n"))

	rows, err := ReadTransactionsCSV(input, 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	if !rows[0].HasTransferHint {
		t.Fatal("first HasTransferHint = false, want true for destination account")
	}
	if rows[1].HasTransferHint {
		t.Fatal("second HasTransferHint = true, want false without destination columns")
	}
}

func TestReadTransactionsCSVParsesHomeBankNative8ColumnFormat(t *testing.T) {
	// HomeBank's native CSV format is headerless with 8 fixed columns:
	// date;paymode;info;payee;wording;amount;category;tags
	input := strings.NewReader(strings.Join([]string{
		"738522;6;CHK-42;Local Store;Groceries;-42.25;Groceries;errands",
		"",
	}, "\n"))

	rows, err := ReadTransactionsCSV(input, 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	row := rows[0]
	if row.Date != 738522 {
		t.Fatalf("Date = %d, want 738522", row.Date)
	}
	if row.Paymode != 6 {
		t.Fatalf("Paymode = %d, want 6", row.Paymode)
	}
	if row.Number != "CHK-42" {
		t.Fatalf("Number = %q, want CHK-42 (info column maps to number)", row.Number)
	}
	if row.Payee != "Local Store" {
		t.Fatalf("Payee = %q, want Local Store", row.Payee)
	}
	if row.Memo != "Groceries" {
		t.Fatalf("Memo = %q, want Groceries (wording column maps to memo)", row.Memo)
	}
	if got := row.Amount.String(); got != "-42.25" {
		t.Fatalf("Amount = %q, want -42.25", got)
	}
	if row.Category != "Groceries" {
		t.Fatalf("Category = %q, want Groceries", row.Category)
	}
	if row.Tags != "errands" {
		t.Fatalf("Tags = %q, want errands", row.Tags)
	}
}

func TestReadTransactionsCSVDetectsHeaderRowVsNativeFormat(t *testing.T) {
	// A header row like "date,account,..." should NOT be detected as native format.
	headerInput := strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags",
		"738522,Checking,Local Store,Groceries,-42.25,6,2,Groceries,errands",
	}, "\n"))

	rows, err := ReadTransactionsCSV(headerInput, 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1 (header row should be skipped)", len(rows))
	}
}

func TestReadTransactionsCSVNativeFormatWithMultipleRows(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"738522;0;;Employer;Salary;100.00;Income;income",
		"738523;3;;ATM Withdrawal;Cash;-50.00;Cash;withdrawal",
	}, "\n"))

	rows, err := ReadTransactionsCSV(input, 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("row count = %d, want 2", len(rows))
	}
	if rows[0].Memo != "Salary" {
		t.Fatalf("first row Memo = %q, want Salary", rows[0].Memo)
	}
	if rows[0].Paymode != 0 {
		t.Fatalf("first row Paymode = %d, want 0", rows[0].Paymode)
	}
	if rows[1].Memo != "Cash" {
		t.Fatalf("second row Memo = %q, want Cash", rows[1].Memo)
	}
	if rows[1].Paymode != 3 {
		t.Fatalf("second row Paymode = %d, want 3 (ATM)", rows[1].Paymode)
	}
}

func TestReadTransactionsCSVRejectsMissingRequiredColumn(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"date,account,amount",
		"738522,Checking,-42.25",
	}, "\n"))

	_, err := ReadTransactionsCSV(input, 2)
	if err == nil {
		t.Fatal("ReadTransactionsCSV returned nil error, want missing column error")
	}
}

func TestReadTransactionsCSVRejectsInvalidAmount(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags",
		"738522,Checking,Local Store,Groceries,not-money,6,2,Groceries,errands",
	}, "\n"))

	_, err := ReadTransactionsCSV(input, 2)
	if err == nil {
		t.Fatal("ReadTransactionsCSV returned nil error, want invalid amount error")
	}
}

func TestApplyTransactionsCSVRowsWritesTransferFields(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{
			{Key: 1, Name: "Checking", CurrencyID: 1},
			{Key: 2, Name: "Savings", CurrencyID: 1},
		},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags,destination_account,destination_amount",
		"738522,Checking,,,-42.25,0,0,Transfer,,Savings,42.25",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRows(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRows returned error: %v", err)
	}

	if result.TransactionsAdded != 1 {
		t.Fatalf("TransactionsAdded = %d, want 1", result.TransactionsAdded)
	}
	transaction := book.Transactions[0]
	if transaction.DstAccountID != 2 {
		t.Fatalf("DstAccountID = %d, want Savings account 2", transaction.DstAccountID)
	}
	if transaction.XferAmount != "42.25" {
		t.Fatalf("XferAmount = %q, want 42.25", transaction.XferAmount)
	}
	if got := transaction.ParsedXferAmount.String(); got != "42.25" {
		t.Fatalf("ParsedXferAmount = %q, want 42.25", got)
	}
	if transaction.Flags&0x08 == 0 {
		t.Fatalf("Flags = %d, want OF_INTXFER (0x08) flag set", transaction.Flags)
	}
	if transaction.Flags&0x10 == 0 {
		t.Fatalf("Flags = %d, want OF_ADVXFER (0x10) flag set", transaction.Flags)
	}
}

func TestApplyTransactionsCSVRowsMapsExistingEntitiesAndCreatesMissingOnes(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{{Key: 1, Name: "Checking", CurrencyID: 1}},
		Payees: []model.Payee{
			{Key: 1, Name: "Local Store"},
		},
		Categories: []model.Category{
			{Key: 2, Name: "Groceries"},
		},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags",
		"738522,Checking,Local Store,Groceries,-42.25,6,2,Groceries,errands",
		"738523,Savings,Employer,Salary,100.00,0,1,Deposit,income",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRows(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRows returned error: %v", err)
	}

	if result.TransactionsAdded != 2 {
		t.Fatalf("TransactionsAdded = %d, want 2", result.TransactionsAdded)
	}
	if result.AccountsCreated != 1 {
		t.Fatalf("AccountsCreated = %d, want 1", result.AccountsCreated)
	}
	if result.PayeesCreated != 1 {
		t.Fatalf("PayeesCreated = %d, want 1", result.PayeesCreated)
	}
	if result.CategoriesCreated != 1 {
		t.Fatalf("CategoriesCreated = %d, want 1", result.CategoriesCreated)
	}
	if len(book.Transactions) != 2 {
		t.Fatalf("transaction count = %d, want 2", len(book.Transactions))
	}

	first := book.Transactions[0]
	if first.AccountID != 1 {
		t.Fatalf("first AccountID = %d, want 1", first.AccountID)
	}
	if first.PayeeID != 1 {
		t.Fatalf("first PayeeID = %d, want 1", first.PayeeID)
	}
	if first.CategoryID != 2 {
		t.Fatalf("first CategoryID = %d, want 2", first.CategoryID)
	}
	if first.Amount != "-42.25" {
		t.Fatalf("first Amount = %q, want -42.25", first.Amount)
	}
	if first.Number != "" {
		t.Fatalf("first Number = %q, want empty for CSV without number column", first.Number)
	}

	second := book.Transactions[1]
	if second.AccountID != 2 {
		t.Fatalf("second AccountID = %d, want 2", second.AccountID)
	}
	if second.PayeeID != 2 {
		t.Fatalf("second PayeeID = %d, want 2", second.PayeeID)
	}
	if second.CategoryID != 3 {
		t.Fatalf("second CategoryID = %d, want 3", second.CategoryID)
	}
	if got := second.ParsedAmount.String(); got != "100.00" {
		t.Fatalf("second ParsedAmount = %q, want 100.00", got)
	}
	if book.Accounts[1].CurrencyID != 1 {
		t.Fatalf("new account CurrencyID = %d, want 1", book.Accounts[1].CurrencyID)
	}
}

func TestApplyTransactionsCSVRowsReusesEntitiesWithCaseInsensitiveNames(t *testing.T) {
	book := &model.Book{
		Accounts:   []model.Account{{Key: 1, Name: "Checking", CurrencyID: 1}},
		Payees:     []model.Payee{{Key: 1, Name: "Local Store"}},
		Categories: []model.Category{{Key: 2, Name: "Groceries"}},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags",
		"738522, checking ,local store, groceries ,-42.25,6,2,Groceries,errands",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRows(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRows returned error: %v", err)
	}

	if result.AccountsCreated != 0 {
		t.Fatalf("AccountsCreated = %d, want 0", result.AccountsCreated)
	}
	if result.PayeesCreated != 0 {
		t.Fatalf("PayeesCreated = %d, want 0", result.PayeesCreated)
	}
	if result.CategoriesCreated != 0 {
		t.Fatalf("CategoriesCreated = %d, want 0", result.CategoriesCreated)
	}
	if len(book.Accounts) != 1 {
		t.Fatalf("account count = %d, want 1", len(book.Accounts))
	}
	transaction := book.Transactions[0]
	if transaction.AccountID != 1 {
		t.Fatalf("AccountID = %d, want 1", transaction.AccountID)
	}
	if transaction.PayeeID != 1 {
		t.Fatalf("PayeeID = %d, want 1", transaction.PayeeID)
	}
	if transaction.CategoryID != 2 {
		t.Fatalf("CategoryID = %d, want 2", transaction.CategoryID)
	}
}

func TestApplyTransactionsCSVRowsPreservesTransactionNumber(t *testing.T) {
	book := &model.Book{
		Accounts:   []model.Account{{Key: 1, Name: "Checking", CurrencyID: 1}},
		Payees:     []model.Payee{{Key: 1, Name: "Local Store"}},
		Categories: []model.Category{{Key: 2, Name: "Groceries"}},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags,number",
		"738522,Checking,Local Store,Groceries,-42.25,6,2,Groceries,errands,CHK-42",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	_, err = ApplyTransactionsCSVRows(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRows returned error: %v", err)
	}

	if book.Transactions[0].Number != "CHK-42" {
		t.Fatalf("Number = %q, want CHK-42", book.Transactions[0].Number)
	}
}

func TestApplyTransactionsCSVRowsSkipsDuplicateRowsInBatch(t *testing.T) {
	book := &model.Book{
		Accounts:   []model.Account{{Key: 1, Name: "Checking", CurrencyID: 1}},
		Payees:     []model.Payee{{Key: 1, Name: "Local Store"}},
		Categories: []model.Category{{Key: 2, Name: "Groceries"}},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags",
		"738522,Checking,Local Store,Groceries,-42.25,6,2,Groceries,errands",
		"738522,Checking,Local Store,Groceries,-42.25,6,2,Groceries,errands",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRows(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRows returned error: %v", err)
	}

	if result.TransactionsAdded != 1 {
		t.Fatalf("TransactionsAdded = %d, want 1", result.TransactionsAdded)
	}
	if result.DuplicatesSkipped != 1 {
		t.Fatalf("DuplicatesSkipped = %d, want 1", result.DuplicatesSkipped)
	}
	if len(book.Transactions) != 1 {
		t.Fatalf("transaction count = %d, want 1", len(book.Transactions))
	}
}

func TestApplyTransactionsCSVRowsSkipsRowsAlreadyInBook(t *testing.T) {
	book := &model.Book{
		Accounts:   []model.Account{{Key: 1, Name: "Checking", CurrencyID: 1}},
		Payees:     []model.Payee{{Key: 1, Name: "Local Store"}},
		Categories: []model.Category{{Key: 2, Name: "Groceries"}},
		Transactions: []model.Transaction{
			{
				Date:       738522,
				Amount:     "-42.25",
				AccountID:  1,
				PayeeID:    1,
				CategoryID: 2,
				Paymode:    6,
				Status:     2,
				Memo:       "Groceries",
				Tags:       "errands",
			},
		},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags",
		"738522,Checking,Local Store,Groceries,-42.25,6,2,Groceries,errands",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRows(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRows returned error: %v", err)
	}

	if result.TransactionsAdded != 0 {
		t.Fatalf("TransactionsAdded = %d, want 0", result.TransactionsAdded)
	}
	if result.DuplicatesSkipped != 1 {
		t.Fatalf("DuplicatesSkipped = %d, want 1", result.DuplicatesSkipped)
	}
	if len(book.Transactions) != 1 {
		t.Fatalf("transaction count = %d, want existing transaction only", len(book.Transactions))
	}
}

func TestApplyTransactionsCSVRowsSkipsRowsAlreadyInBookWithCaseInsensitiveNames(t *testing.T) {
	book := &model.Book{
		Accounts:   []model.Account{{Key: 1, Name: "Checking", CurrencyID: 1}},
		Payees:     []model.Payee{{Key: 1, Name: "Local Store"}},
		Categories: []model.Category{{Key: 2, Name: "Groceries"}},
		Transactions: []model.Transaction{
			{
				Date:       738522,
				Amount:     "-42.25",
				AccountID:  1,
				PayeeID:    1,
				CategoryID: 2,
				Paymode:    6,
				Status:     2,
				Memo:       "Groceries",
				Tags:       "errands",
			},
		},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags",
		"738522, checking ,local store, groceries ,-42.25,6,2,Groceries,errands",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRows(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRows returned error: %v", err)
	}

	if result.TransactionsAdded != 0 {
		t.Fatalf("TransactionsAdded = %d, want 0", result.TransactionsAdded)
	}
	if result.DuplicatesSkipped != 1 {
		t.Fatalf("DuplicatesSkipped = %d, want 1", result.DuplicatesSkipped)
	}
	if len(book.Transactions) != 1 {
		t.Fatalf("transaction count = %d, want existing transaction only", len(book.Transactions))
	}
}

func TestApplyTransactionsCSVRowsExpandedSplitsGroupsAdjacentSplitRows(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{{Key: 1, Name: "Checking", CurrencyID: 1}},
		Payees:   []model.Payee{{Key: 1, Name: "Local Store"}},
		Categories: []model.Category{
			{Key: 1, Name: "Food"},
			{Key: 2, Name: "Groceries"},
		},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags,number",
		"738522,Checking,Local Store,Food,-20.00,6,2,Produce,errands,CHK-42",
		"738522,Checking,Local Store,Groceries,-22.25,6,2,Pantry,errands,CHK-42",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRowsExpandedSplits(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRowsExpandedSplits returned error: %v", err)
	}

	if result.TransactionsAdded != 1 {
		t.Fatalf("TransactionsAdded = %d, want 1", result.TransactionsAdded)
	}
	if len(book.Transactions) != 1 {
		t.Fatalf("transaction count = %d, want 1", len(book.Transactions))
	}
	transaction := book.Transactions[0]
	if got := transaction.ParsedAmount.String(); got != "-42.25" {
		t.Fatalf("transaction amount = %q, want -42.25", got)
	}
	if len(transaction.Splits) != 2 {
		t.Fatalf("split count = %d, want 2", len(transaction.Splits))
	}
	if transaction.Splits[0].CategoryID != 1 || transaction.Splits[0].Amount != "-20.00" || transaction.Splits[0].Memo != "Produce" {
		t.Fatalf("first split = %+v, want Food -20.00 Produce", transaction.Splits[0])
	}
	if transaction.Splits[1].CategoryID != 2 || transaction.Splits[1].Amount != "-22.25" || transaction.Splits[1].Memo != "Pantry" {
		t.Fatalf("second split = %+v, want Groceries -22.25 Pantry", transaction.Splits[1])
	}
	if transaction.SplitCategory != "1||2" {
		t.Fatalf("SplitCategory = %q, want 1||2", transaction.SplitCategory)
	}
	if transaction.SplitAmount != "-20.00||-22.25" {
		t.Fatalf("SplitAmount = %q, want -20.00||-22.25", transaction.SplitAmount)
	}
	if transaction.SplitMemo != "Produce||Pantry" {
		t.Fatalf("SplitMemo = %q, want Produce||Pantry", transaction.SplitMemo)
	}
	if transaction.Number != "CHK-42" {
		t.Fatalf("Number = %q, want CHK-42", transaction.Number)
	}
}

func TestApplyTransactionsCSVRowsExpandedSplitsUsesTransactionIDToSeparateAdjacentIdenticalGroups(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{{Key: 1, Name: "Checking", CurrencyID: 1}},
		Payees:   []model.Payee{{Key: 1, Name: "Local Store"}},
		Categories: []model.Category{
			{Key: 1, Name: "Food"},
			{Key: 2, Name: "Groceries"},
		},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"transaction_id,date,account,payee,category,amount,paymode,status,memo,tags,number",
		"txn-1,738522,Checking,Local Store,Food,-20.00,6,2,Produce,errands,CHK-42",
		"txn-1,738522,Checking,Local Store,Groceries,-22.25,6,2,Pantry,errands,CHK-42",
		"txn-2,738522,Checking,Local Store,Food,-20.00,6,2,Produce,errands,CHK-42",
		"txn-2,738522,Checking,Local Store,Groceries,-22.25,6,2,Pantry,errands,CHK-42",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRowsExpandedSplits(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRowsExpandedSplits returned error: %v", err)
	}

	if result.TransactionsAdded != 2 {
		t.Fatalf("TransactionsAdded = %d, want 2", result.TransactionsAdded)
	}
	if len(book.Transactions) != 2 {
		t.Fatalf("transaction count = %d, want 2", len(book.Transactions))
	}
	for index, transaction := range book.Transactions {
		if got := transaction.ParsedAmount.String(); got != "-42.25" {
			t.Fatalf("transaction %d amount = %q, want -42.25", index, got)
		}
		if len(transaction.Splits) != 2 {
			t.Fatalf("transaction %d split count = %d, want 2", index, len(transaction.Splits))
		}
	}
}

func TestApplyTransactionsCSVRowsExpandedSplitsWritesSingleRowTransferFields(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{
			{Key: 1, Name: "Checking", CurrencyID: 1},
			{Key: 2, Name: "Savings", CurrencyID: 1},
		},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags,destination_account,destination_amount",
		"738522,Checking,,,-42.25,0,0,Expanded transfer,,Savings,42.25",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRowsExpandedSplits(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRowsExpandedSplits returned error: %v", err)
	}

	if result.TransactionsAdded != 1 {
		t.Fatalf("TransactionsAdded = %d, want 1", result.TransactionsAdded)
	}
	transaction := book.Transactions[0]
	if transaction.DstAccountID != 2 {
		t.Fatalf("DstAccountID = %d, want Savings account 2", transaction.DstAccountID)
	}
	if transaction.XferAmount != "42.25" {
		t.Fatalf("XferAmount = %q, want 42.25", transaction.XferAmount)
	}
	if got := transaction.ParsedXferAmount.String(); got != "42.25" {
		t.Fatalf("ParsedXferAmount = %q, want 42.25", got)
	}
	if transaction.Flags&0x08 == 0 {
		t.Fatalf("Flags = %d, want OF_INTXFER (0x08) flag set", transaction.Flags)
	}
	if transaction.Flags&0x10 == 0 {
		t.Fatalf("Flags = %d, want OF_ADVXFER (0x10) flag set", transaction.Flags)
	}
}

func TestApplyTransactionsCSVRowsExpandedSplitsReusesEntitiesWithCaseInsensitiveNames(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{{Key: 1, Name: "Checking", CurrencyID: 1}},
		Payees:   []model.Payee{{Key: 1, Name: "Local Store"}},
		Categories: []model.Category{
			{Key: 1, Name: "Food"},
			{Key: 2, Name: "Groceries"},
		},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags,number",
		"738522, checking ,local store, food ,-20.00,6,2,Produce,errands,CHK-42",
		"738522, checking ,local store, groceries ,-22.25,6,2,Pantry,errands,CHK-42",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRowsExpandedSplits(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRowsExpandedSplits returned error: %v", err)
	}

	if result.AccountsCreated != 0 {
		t.Fatalf("AccountsCreated = %d, want 0", result.AccountsCreated)
	}
	if result.PayeesCreated != 0 {
		t.Fatalf("PayeesCreated = %d, want 0", result.PayeesCreated)
	}
	if result.CategoriesCreated != 0 {
		t.Fatalf("CategoriesCreated = %d, want 0", result.CategoriesCreated)
	}
	transaction := book.Transactions[0]
	if transaction.AccountID != 1 {
		t.Fatalf("AccountID = %d, want 1", transaction.AccountID)
	}
	if transaction.PayeeID != 1 {
		t.Fatalf("PayeeID = %d, want 1", transaction.PayeeID)
	}
	if transaction.Splits[0].CategoryID != 1 {
		t.Fatalf("first split CategoryID = %d, want 1", transaction.Splits[0].CategoryID)
	}
	if transaction.Splits[1].CategoryID != 2 {
		t.Fatalf("second split CategoryID = %d, want 2", transaction.Splits[1].CategoryID)
	}
}

func TestApplyTransactionsCSVRowsExpandedSplitsGroupsRowsWithCaseInsensitiveAccountAndPayee(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{{Key: 1, Name: "Checking", CurrencyID: 1}},
		Payees:   []model.Payee{{Key: 1, Name: "Local Store"}},
		Categories: []model.Category{
			{Key: 1, Name: "Food"},
			{Key: 2, Name: "Groceries"},
		},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags,number",
		"738522,Checking,Local Store,Food,-20.00,6,2,Produce,errands,CHK-42",
		"738522,checking,local store,Groceries,-22.25,6,2,Pantry,errands,CHK-42",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRowsExpandedSplits(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRowsExpandedSplits returned error: %v", err)
	}

	if result.TransactionsAdded != 1 {
		t.Fatalf("TransactionsAdded = %d, want 1", result.TransactionsAdded)
	}
	if len(book.Transactions) != 1 {
		t.Fatalf("transaction count = %d, want 1 grouped split transaction", len(book.Transactions))
	}
	if len(book.Transactions[0].Splits) != 2 {
		t.Fatalf("split count = %d, want 2", len(book.Transactions[0].Splits))
	}
}

func TestApplyTransactionsCSVRowsExpandedSplitsSkipsDuplicateGroupsInBatch(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{{Key: 1, Name: "Checking", CurrencyID: 1}},
		Payees:   []model.Payee{{Key: 1, Name: "Local Store"}},
		Categories: []model.Category{
			{Key: 1, Name: "Food"},
			{Key: 2, Name: "Groceries"},
		},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags",
		"738522,Checking,Local Store,Food,-20.00,6,2,Produce,errands",
		"738522,Checking,Local Store,Groceries,-22.25,6,2,Pantry,errands",
		"738523,Checking,Local Store,Food,-20.00,6,2,Produce,errands",
		"738522,Checking,Local Store,Food,-20.00,6,2,Produce,errands",
		"738522,Checking,Local Store,Groceries,-22.25,6,2,Pantry,errands",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRowsExpandedSplits(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRowsExpandedSplits returned error: %v", err)
	}

	if result.TransactionsAdded != 2 {
		t.Fatalf("TransactionsAdded = %d, want 2", result.TransactionsAdded)
	}
	if result.DuplicatesSkipped != 1 {
		t.Fatalf("DuplicatesSkipped = %d, want 1", result.DuplicatesSkipped)
	}
	if len(book.Transactions) != 2 {
		t.Fatalf("transaction count = %d, want 2", len(book.Transactions))
	}
}

func TestApplyTransactionsCSVRowsExpandedSplitsSkipsGroupsAlreadyInBook(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{{Key: 1, Name: "Checking", CurrencyID: 1}},
		Payees:   []model.Payee{{Key: 1, Name: "Local Store"}},
		Categories: []model.Category{
			{Key: 1, Name: "Food"},
			{Key: 2, Name: "Groceries"},
		},
		Transactions: []model.Transaction{
			{
				Date:       738522,
				Amount:     "-42.25",
				AccountID:  1,
				PayeeID:    1,
				CategoryID: 1,
				Paymode:    6,
				Status:     2,
				Tags:       "errands",
				Splits: []model.Split{
					{CategoryID: 1, Amount: "-20.00", Memo: "Produce"},
					{CategoryID: 2, Amount: "-22.25", Memo: "Pantry"},
				},
			},
		},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags",
		"738522,Checking,Local Store,Food,-20.00,6,2,Produce,errands",
		"738522,Checking,Local Store,Groceries,-22.25,6,2,Pantry,errands",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRowsExpandedSplits(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRowsExpandedSplits returned error: %v", err)
	}

	if result.TransactionsAdded != 0 {
		t.Fatalf("TransactionsAdded = %d, want 0", result.TransactionsAdded)
	}
	if result.DuplicatesSkipped != 1 {
		t.Fatalf("DuplicatesSkipped = %d, want 1", result.DuplicatesSkipped)
	}
	if len(book.Transactions) != 1 {
		t.Fatalf("transaction count = %d, want existing split transaction only", len(book.Transactions))
	}
}

func TestApplyTransactionsCSVRowsExpandedSplitsSkipsGroupsAlreadyInBookWithCaseInsensitiveNames(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{{Key: 1, Name: "Checking", CurrencyID: 1}},
		Payees:   []model.Payee{{Key: 1, Name: "Local Store"}},
		Categories: []model.Category{
			{Key: 1, Name: "Food"},
			{Key: 2, Name: "Groceries"},
		},
		Transactions: []model.Transaction{
			{
				Date:       738522,
				Amount:     "-42.25",
				AccountID:  1,
				PayeeID:    1,
				CategoryID: 1,
				Paymode:    6,
				Status:     2,
				Tags:       "errands",
				Splits: []model.Split{
					{CategoryID: 1, Amount: "-20.00", Memo: "Produce"},
					{CategoryID: 2, Amount: "-22.25", Memo: "Pantry"},
				},
			},
		},
	}

	rows, err := ReadTransactionsCSV(strings.NewReader(strings.Join([]string{
		"date,account,payee,category,amount,paymode,status,memo,tags",
		"738522, checking ,local store, food ,-20.00,6,2,Produce,errands",
		"738522, checking ,local store, groceries ,-22.25,6,2,Pantry,errands",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadTransactionsCSV returned error: %v", err)
	}

	result, err := ApplyTransactionsCSVRowsExpandedSplits(book, rows, 1)
	if err != nil {
		t.Fatalf("ApplyTransactionsCSVRowsExpandedSplits returned error: %v", err)
	}

	if result.TransactionsAdded != 0 {
		t.Fatalf("TransactionsAdded = %d, want 0", result.TransactionsAdded)
	}
	if result.DuplicatesSkipped != 1 {
		t.Fatalf("DuplicatesSkipped = %d, want 1", result.DuplicatesSkipped)
	}
	if len(book.Transactions) != 1 {
		t.Fatalf("transaction count = %d, want existing split transaction only", len(book.Transactions))
	}
}
