package importer

import (
	"strings"
	"testing"

	"github.com/robinxaix/gohomebank/internal/money"
)

func TestReadOFXTransactionsParsesStatementRecords(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"OFXHEADER:100",
		"DATA:OFXSGML",
		"<OFX>",
		"<BANKTRANLIST>",
		"<STMTTRN>",
		"<TRNTYPE>DEBIT",
		"<DTPOSTED>20260605120000[-5:EST]",
		"<TRNAMT>-42.25",
		"<FITID>abc-123",
		"<CHECKNUM>CHK-42",
		"<NAME>Local Store",
		"<MEMO>Groceries, weekly",
		"</STMTTRN>",
		"<STMTTRN>",
		"<TRNTYPE>CREDIT",
		"<DTPOSTED>20260606",
		"<TRNAMT>100.00",
		"<FITID>def-456",
		"<NAME>Employer",
		"</STMTTRN>",
		"</BANKTRANLIST>",
		"</OFX>",
	}, "\n"))

	rows, err := ReadOFXTransactions(input, 2)
	if err != nil {
		t.Fatalf("ReadOFXTransactions returned error: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("row count = %d, want 2", len(rows))
	}
	first := rows[0]
	if first.Date != "20260605120000[-5:EST]" {
		t.Fatalf("Date = %q, want 20260605120000[-5:EST]", first.Date)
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
	if first.FitID != "abc-123" {
		t.Fatalf("FitID = %q, want abc-123", first.FitID)
	}
	if first.Number != "CHK-42" {
		t.Fatalf("Number = %q, want CHK-42", first.Number)
	}
}

func TestReadOFXStatementParsesAccountID(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"<OFX>",
		"<BANKACCTFROM>",
		"<ACCTID>Savings",
		"</BANKACCTFROM>",
		"<STMTTRN>",
		"<DTPOSTED>20260605120000[-5:EST]",
		"<TRNAMT>-42.25",
		"<NAME>Local Store",
		"</STMTTRN>",
		"</OFX>",
	}, "\n"))

	statement, err := ReadOFXStatement(input, 2)
	if err != nil {
		t.Fatalf("ReadOFXStatement returned error: %v", err)
	}

	if statement.AccountID != "Savings" {
		t.Fatalf("AccountID = %q, want Savings", statement.AccountID)
	}
	if len(statement.Transactions) != 1 {
		t.Fatalf("transaction count = %d, want 1", len(statement.Transactions))
	}
}

func TestOFXTransactionsToCSVRowsConvertsDatesAndMemo(t *testing.T) {
	ofxRows, err := ReadOFXTransactions(strings.NewReader(strings.Join([]string{
		"<OFX>",
		"<STMTTRN>",
		"<DTPOSTED>20260605120000[-5:EST]",
		"<TRNAMT>-42.25",
		"<CHECKNUM>CHK-42",
		"<NAME>Local Store",
		"<CATEGORY>Groceries",
		"<MEMO>Groceries",
		"</STMTTRN>",
		"</OFX>",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadOFXTransactions returned error: %v", err)
	}

	rows, err := OFXTransactionsToCSVRows(ofxRows)
	if err != nil {
		t.Fatalf("OFXTransactionsToCSVRows returned error: %v", err)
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
	if row.Memo != "Groceries" {
		t.Fatalf("Memo = %q, want Groceries", row.Memo)
	}
	if got := row.Amount.String(); got != "-42.25" {
		t.Fatalf("Amount = %q, want -42.25", got)
	}
	if row.Number != "CHK-42" {
		t.Fatalf("Number = %q, want CHK-42", row.Number)
	}
}

func TestOFXTransactionsToCSVRowsUsesCATEGIDLeafWhenCategoryIsMissing(t *testing.T) {
	ofxRows, err := ReadOFXTransactions(strings.NewReader(strings.Join([]string{
		"<OFX>",
		"<STMTTRN>",
		"<DTPOSTED>20260605120000[-5:EST]",
		"<TRNAMT>-42.25",
		"<NAME>Local Store",
		"<CATEGID>Food:Groceries",
		"<MEMO>Groceries",
		"</STMTTRN>",
		"</OFX>",
	}, "\n")), 2)
	if err != nil {
		t.Fatalf("ReadOFXTransactions returned error: %v", err)
	}

	rows, err := OFXTransactionsToCSVRows(ofxRows)
	if err != nil {
		t.Fatalf("OFXTransactionsToCSVRows returned error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	if rows[0].Category != "Groceries" {
		t.Fatalf("Category = %q, want Groceries", rows[0].Category)
	}
}

func TestReadOFXTransactionsPreservesCategoryPath(t *testing.T) {
	tests := []struct {
		name  string
		field string
	}{
		{name: "category", field: "<CATEGORY>Household:Food:Groceries"},
		{name: "categid", field: "<CATEGID>Household:Food:Groceries"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ofxRows, err := ReadOFXTransactions(strings.NewReader(strings.Join([]string{
				"<OFX>",
				"<STMTTRN>",
				"<DTPOSTED>20260605120000[-5:EST]",
				"<TRNAMT>-42.25",
				"<NAME>Local Store",
				tt.field,
				"<MEMO>Groceries",
				"</STMTTRN>",
				"</OFX>",
			}, "\n")), 2)
			if err != nil {
				t.Fatalf("ReadOFXTransactions returned error: %v", err)
			}

			if len(ofxRows) != 1 {
				t.Fatalf("row count = %d, want 1", len(ofxRows))
			}
			if ofxRows[0].CategoryPath != "Household:Food:Groceries" {
				t.Fatalf("CategoryPath = %q, want Household:Food:Groceries", ofxRows[0].CategoryPath)
			}

			rows, err := OFXTransactionsToCSVRows(ofxRows)
			if err != nil {
				t.Fatalf("OFXTransactionsToCSVRows returned error: %v", err)
			}
			if rows[0].Category != "Groceries" {
				t.Fatalf("CSV Category = %q, want Groceries", rows[0].Category)
			}
		})
	}
}

func TestReadOFXTransactionsRejectsInvalidAmount(t *testing.T) {
	input := strings.NewReader(strings.Join([]string{
		"<OFX>",
		"<STMTTRN>",
		"<DTPOSTED>20260605",
		"<TRNAMT>not-money",
		"</STMTTRN>",
		"</OFX>",
	}, "\n"))

	_, err := ReadOFXTransactions(input, 2)
	if err == nil {
		t.Fatal("ReadOFXTransactions returned nil error, want invalid amount error")
	}
}

func TestOFXTransactionsToCSVRowsRejectsInvalidDate(t *testing.T) {
	_, err := OFXTransactionsToCSVRows([]OFXTransactionRow{
		{Date: "bad-date"},
	})
	if err == nil {
		t.Fatal("OFXTransactionsToCSVRows returned nil error, want invalid date error")
	}
}

func TestMapOFXPaymodeMapsAllTypes(t *testing.T) {
	tests := []struct {
		trnType string
		want    int
	}{
		{"CREDIT", 0},
		{"DEBIT", 0},
		{"ATM", 3},
		{"CHECK", 1},
		{"POS", 4},
		{"XFER", 6},
		{"INT", 2},
		{"DIV", 0},
		{"DIRECTDEP", 5},
		{"RECURPMT", 7},
		{"OTHER", 0},
		{"PAYMENT", 0},
		{"CASH", 2},
	}
	for _, tt := range tests {
		t.Run(tt.trnType, func(t *testing.T) {
			if got := mapOFXPaymode(tt.trnType); got != tt.want {
				t.Errorf("mapOFXPaymode(%q) = %d, want %d", tt.trnType, got, tt.want)
			}
		})
	}
}

func TestCorrectOFXAmountSignForcesPositiveForCredit(t *testing.T) {
	neg := money.NewMinorUnits(-4225, 2)
	result := correctOFXAmountSign("CREDIT", neg)
	if result.MinorUnits() < 0 {
		t.Errorf("correctOFXAmountSign(CREDIT, negative) = %d, want positive", result.MinorUnits())
	}
	pos := money.NewMinorUnits(4225, 2)
	result = correctOFXAmountSign("CREDIT", pos)
	if result.MinorUnits() != 4225 {
		t.Errorf("correctOFXAmountSign(CREDIT, positive) = %d, want unchanged 4225", result.MinorUnits())
	}
}

func TestCorrectOFXAmountSignForcesNegativeForDebit(t *testing.T) {
	pos := money.NewMinorUnits(4225, 2)
	result := correctOFXAmountSign("DEBIT", pos)
	if result.MinorUnits() > 0 {
		t.Errorf("correctOFXAmountSign(DEBIT, positive) = %d, want negative", result.MinorUnits())
	}
	neg := money.NewMinorUnits(-4225, 2)
	result = correctOFXAmountSign("DEBIT", neg)
	if result.MinorUnits() != -4225 {
		t.Errorf("correctOFXAmountSign(DEBIT, negative) = %d, want unchanged -4225", result.MinorUnits())
	}
}
