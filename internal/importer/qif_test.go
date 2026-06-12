package importer

import (
	"strings"
	"testing"
)

func TestReadQIFTransactionsParsesBankRecords(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"!Type:Bank",
		"D06/05/2026",
		"T-42.25",
		"NCHK-42",
		"PLocal Store",
		"MGroceries, weekly",
		"LGroceries",
		"^",
		"D06/06/2026",
		"T100.00",
		"PEmployer",
		"MSalary",
		"LSalary",
		"^",
	}, "\n"))

	rows, err := ReadQIFTransactions(input, 2)
	if err != nil {
		t.Fatalf("ReadQIFTransactions returned error: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("row count = %d, want 2", len(rows))
	}

	first := rows[0]
	if first.Date != "06/05/2026" {
		t.Fatalf("Date = %q, want 06/05/2026", first.Date)
	}
	if got := first.Amount.String(); got != "-42.25" {
		t.Fatalf("Amount = %q, want -42.25", got)
	}
	if first.Payee != "Local Store" {
		t.Fatalf("Payee = %q, want Local Store", first.Payee)
	}
	if first.Memo != "Groceries, weekly" {
		t.Fatalf("Memo = %q, want Groceries, weekly", first.Memo)
	}
	if first.Category != "Groceries" {
		t.Fatalf("Category = %q, want Groceries", first.Category)
	}
	if first.Number != "CHK-42" {
		t.Fatalf("Number = %q, want CHK-42", first.Number)
	}
}

func TestQIFTransferAccountNameExtractsBracketedAccount(t *testing.T) {
	if got := QIFTransferAccountName("[Savings]"); got != "Savings" {
		t.Fatalf("QIFTransferAccountName = %q, want Savings", got)
	}
	if got := QIFTransferAccountName("Food:Groceries"); got != "" {
		t.Fatalf("QIFTransferAccountName = %q, want empty for category", got)
	}
}

func TestReadQIFTransactionsParsesSplitRecords(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"!Type:Bank",
		"D06/05/2026",
		"T-42.25",
		"PLocal Store",
		"MGroceries, weekly",
		"SFood",
		"$-20.00",
		"EProduce",
		"SFood:Groceries",
		"$-22.25",
		"EPantry",
		"^",
	}, "\n"))

	rows, err := ReadQIFTransactions(input, 2)
	if err != nil {
		t.Fatalf("ReadQIFTransactions returned error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	splits := rows[0].Splits
	if len(splits) != 2 {
		t.Fatalf("split count = %d, want 2", len(splits))
	}
	if splits[0].Category != "Food" || splits[0].Amount.String() != "-20.00" || splits[0].Memo != "Produce" {
		t.Fatalf("first split = %+v, want Food -20.00 Produce", splits[0])
	}
	if splits[1].Category != "Food:Groceries" || splits[1].Amount.String() != "-22.25" || splits[1].Memo != "Pantry" {
		t.Fatalf("second split = %+v, want Food:Groceries -22.25 Pantry", splits[1])
	}
}

func TestReadQIFTransactionsRejectsInvalidAmount(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"!Type:Bank",
		"D06/05/2026",
		"Tnot-money",
		"^",
	}, "\n"))

	_, err := ReadQIFTransactions(input, 2)
	if err == nil {
		t.Fatal("ReadQIFTransactions returned nil error, want invalid amount error")
	}
}

func TestReadQIFTransactionsRejectsSplitAmountWithoutSplitCategory(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"!Type:Bank",
		"D06/05/2026",
		"T-42.25",
		"$-20.00",
		"^",
	}, "\n"))

	_, err := ReadQIFTransactions(input, 2)
	if err == nil {
		t.Fatal("ReadQIFTransactions returned nil error, want split amount without category error")
	}
}

func TestReadQIFTransactionsRejectsUnterminatedRecord(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"!Type:Bank",
		"D06/05/2026",
		"T-42.25",
	}, "\n"))

	_, err := ReadQIFTransactions(input, 2)
	if err == nil {
		t.Fatal("ReadQIFTransactions returned nil error, want unterminated record error")
	}
}

func TestQIFTransactionsToCSVRowsConvertsDates(t *testing.T) {
	qifRows, err := ReadQIFTransactions(strings.NewReader(strings.Join([]string{
		"!Type:Bank",
		"D06/05/2026",
		"T-42.25",
		"NCHK-42",
		"PLocal Store",
		"MGroceries",
		"LGroceries",
		"^",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadQIFTransactions returned error: %v", err)
	}

	rows, err := QIFTransactionsToCSVRows(qifRows)
	if err != nil {
		t.Fatalf("QIFTransactionsToCSVRows returned error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	row := rows[0]
	if row.Date != 739772 {
		t.Fatalf("Date = %d, want 739772", row.Date)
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
	if row.Number != "CHK-42" {
		t.Fatalf("Number = %q, want CHK-42", row.Number)
	}
}

func TestQIFTransactionsToExpandedCSVRowsExpandsSplitRecords(t *testing.T) {
	qifRows, err := ReadQIFTransactions(strings.NewReader(strings.Join([]string{
		"!Type:Bank",
		"D06/05/2026",
		"T-42.25",
		"NCHK-42",
		"PLocal Store",
		"MGroceries, weekly",
		"SFood",
		"$-20.00",
		"EProduce",
		"SFood:Groceries",
		"$-22.25",
		"EPantry",
		"^",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadQIFTransactions returned error: %v", err)
	}

	rows, err := QIFTransactionsToExpandedCSVRows(qifRows)
	if err != nil {
		t.Fatalf("QIFTransactionsToExpandedCSVRows returned error: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("row count = %d, want 2 expanded split rows", len(rows))
	}
	if rows[0].Date != 739772 || rows[0].Payee != "Local Store" || rows[0].Number != "CHK-42" {
		t.Fatalf("first row shared fields = %+v, want converted date/payee/number", rows[0])
	}
	if rows[0].Category != "Food" || rows[0].Amount.String() != "-20.00" || rows[0].Memo != "Produce" {
		t.Fatalf("first row = %+v, want Food -20.00 Produce", rows[0])
	}
	if rows[0].ParentMemo != "Groceries, weekly" {
		t.Fatalf("first row ParentMemo = %q, want Groceries, weekly", rows[0].ParentMemo)
	}
	if rows[1].Category != "Groceries" || rows[1].Amount.String() != "-22.25" || rows[1].Memo != "Pantry" {
		t.Fatalf("second row = %+v, want Groceries -22.25 Pantry", rows[1])
	}
}

func TestQIFTransactionsToCSVRowsUsesLeafCategoryForHierarchies(t *testing.T) {
	qifRows, err := ReadQIFTransactions(strings.NewReader(strings.Join([]string{
		"!Type:Bank",
		"D06/05/2026",
		"T-42.25",
		"PLocal Store",
		"MGroceries",
		"LFood:Groceries",
		"^",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadQIFTransactions returned error: %v", err)
	}

	rows, err := QIFTransactionsToCSVRows(qifRows)
	if err != nil {
		t.Fatalf("QIFTransactionsToCSVRows returned error: %v", err)
	}

	if rows[0].Category != "Groceries" {
		t.Fatalf("Category = %q, want Groceries", rows[0].Category)
	}
}

func TestQIFTransactionsToCSVRowsPreservesTransferMarkersInMemo(t *testing.T) {
	qifRows, err := ReadQIFTransactions(strings.NewReader(strings.Join([]string{
		"!Type:Bank",
		"D06/05/2026",
		"T-42.25",
		"PSavings transfer",
		"MMonthly move",
		"L[Savings]",
		"^",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadQIFTransactions returned error: %v", err)
	}

	rows, err := QIFTransactionsToCSVRows(qifRows)
	if err != nil {
		t.Fatalf("QIFTransactionsToCSVRows returned error: %v", err)
	}

	if rows[0].Category != "" {
		t.Fatalf("Category = %q, want empty transfer category", rows[0].Category)
	}
	if rows[0].Memo != "Monthly move; Transfer: Savings" {
		t.Fatalf("Memo = %q, want transfer target preserved", rows[0].Memo)
	}
}

func TestQIFTransactionsToCSVRowsRejectsInvalidDate(t *testing.T) {
	_, err := QIFTransactionsToCSVRows([]QIFTransactionRow{
		{Date: "not-a-date"},
	})
	if err == nil {
		t.Fatal("QIFTransactionsToCSVRows returned nil error, want invalid date error")
	}
}

func TestReadQIFTransactionsParsesAccountBlock(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"!Account",
		"NChecking Account",
		"TBank",
		"^",
		"!Type:Bank",
		"D06/05/2026",
		"T-42.25",
		"PLocal Store",
		"^",
	}, "\n"))

	result, err := ReadQIFFile(input, 2)
	if err != nil {
		t.Fatalf("ReadQIFFile returned error: %v", err)
	}
	if result.Account.Name != "Checking Account" {
		t.Fatalf("Account.Name = %q, want Checking Account", result.Account.Name)
	}
	if result.Account.Type != 1 {
		t.Fatalf("Account.Type = %d, want 1 (Bank)", result.Account.Type)
	}
	if len(result.Transactions) != 1 {
		t.Fatalf("transaction count = %d, want 1", len(result.Transactions))
	}
}

func TestReadQIFTransactionsParsesClearedField(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"!Type:Bank",
		"D06/05/2026",
		"T-42.25",
		"PLocal Store",
		"C*",
		"^",
	}, "\n"))

	rows, err := ReadQIFTransactions(input, 2)
	if err != nil {
		t.Fatalf("ReadQIFTransactions returned error: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	if rows[0].Status != 1 {
		t.Fatalf("Status = %d, want 1 (cleared)", rows[0].Status)
	}
}

func TestReadQIFTransactionsParsesReconciledField(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{name: "uppercase X", value: "X"},
		{name: "uppercase R", value: "R"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := strings.NewReader(strings.Join([]string{
				"!Type:Bank",
				"D06/05/2026",
				"T-42.25",
				"PLocal Store",
				"C" + tt.value,
				"^",
			}, "\n"))

			rows, err := ReadQIFTransactions(input, 2)
			if err != nil {
				t.Fatalf("ReadQIFTransactions returned error: %v", err)
			}
			if len(rows) != 1 {
				t.Fatalf("row count = %d, want 1", len(rows))
			}
			if rows[0].Status != 2 {
				t.Fatalf("Status = %d, want 2 (reconciled)", rows[0].Status)
			}
		})
	}
}
