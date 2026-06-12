package exporter

import (
	"bytes"
	"encoding/csv"
	"path/filepath"
	"testing"

	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestWriteTransactionsCSVExportsResolvedRows(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[0].Number = "CHK-42"

	var out bytes.Buffer
	if err := WriteTransactionsCSV(&out, book); err != nil {
		t.Fatalf("WriteTransactionsCSV returned error: %v", err)
	}

	rows, err := csv.NewReader(bytes.NewReader(out.Bytes())).ReadAll()
	if err != nil {
		t.Fatalf("CSV output could not be parsed: %v", err)
	}

	if len(rows) != 5 {
		t.Fatalf("row count = %d, want 5 including header", len(rows))
	}
	expectedHeader := []string{"date", "account", "payee", "category", "amount", "paymode", "status", "memo", "tags"}
	for i, want := range expectedHeader {
		if rows[0][i] != want {
			t.Fatalf("header[%d] = %q, want %q", i, rows[0][i], want)
		}
	}

	groceries := rows[1]
	if groceries[1] != "Checking" {
		t.Fatalf("account = %q, want Checking", groceries[1])
	}
	if groceries[2] != "Local Store" {
		t.Fatalf("payee = %q, want Local Store", groceries[2])
	}
	if groceries[3] != "Groceries" {
		t.Fatalf("category = %q, want Groceries", groceries[3])
	}
	if groceries[4] != "-42.25" {
		t.Fatalf("amount = %q, want -42.25", groceries[4])
	}
	if groceries[7] != "Groceries" {
		t.Fatalf("memo = %q, want Groceries", groceries[7])
	}
	if len(groceries) <= 9 {
		t.Fatalf("column count = %d, want number column", len(groceries))
	}
	if groceries[9] != "CHK-42" {
		t.Fatalf("number = %q, want CHK-42", groceries[9])
	}
}

func TestWriteTransactionsCSVExpandedSplitsExportsSplitRows(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[0].Number = "CHK-42"

	var out bytes.Buffer
	if err := WriteTransactionsCSVExpandedSplits(&out, book); err != nil {
		t.Fatalf("WriteTransactionsCSVExpandedSplits returned error: %v", err)
	}

	rows, err := csv.NewReader(bytes.NewReader(out.Bytes())).ReadAll()
	if err != nil {
		t.Fatalf("CSV output could not be parsed: %v", err)
	}

	if len(rows) != 6 {
		t.Fatalf("row count = %d, want 6 including header and expanded split rows", len(rows))
	}
	firstSplit := rows[1]
	if firstSplit[3] != "Food" {
		t.Fatalf("first split category = %q, want Food", firstSplit[3])
	}
	if firstSplit[4] != "-20.00" {
		t.Fatalf("first split amount = %q, want -20.00", firstSplit[4])
	}
	if firstSplit[7] != "Produce" {
		t.Fatalf("first split memo = %q, want Produce", firstSplit[7])
	}
	if firstSplit[9] != "CHK-42" {
		t.Fatalf("first split number = %q, want CHK-42", firstSplit[9])
	}
	secondSplit := rows[2]
	if secondSplit[3] != "Groceries" {
		t.Fatalf("second split category = %q, want Groceries", secondSplit[3])
	}
	if secondSplit[4] != "-22.25" {
		t.Fatalf("second split amount = %q, want -22.25", secondSplit[4])
	}
	if secondSplit[7] != "Pantry" {
		t.Fatalf("second split memo = %q, want Pantry", secondSplit[7])
	}
	if secondSplit[9] != "CHK-42" {
		t.Fatalf("second split number = %q, want CHK-42", secondSplit[9])
	}
}

func TestWriteTransactionsCSVExportsTransferColumns(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var out bytes.Buffer
	if err := WriteTransactionsCSV(&out, book); err != nil {
		t.Fatalf("WriteTransactionsCSV returned error: %v", err)
	}

	rows, err := csv.NewReader(bytes.NewReader(out.Bytes())).ReadAll()
	if err != nil {
		t.Fatalf("CSV output could not be parsed: %v", err)
	}

	if len(rows[0]) != 12 {
		t.Fatalf("header column count = %d, want 12 with transfer columns", len(rows[0]))
	}
	if rows[0][10] != "destination_account" {
		t.Fatalf("header[10] = %q, want destination_account", rows[0][10])
	}
	if rows[0][11] != "destination_amount" {
		t.Fatalf("header[11] = %q, want destination_amount", rows[0][11])
	}

	transfer := rows[4]
	if len(transfer) != 12 {
		t.Fatalf("transfer column count = %d, want 12 with transfer columns", len(transfer))
	}
	if transfer[1] != "Checking" {
		t.Fatalf("transfer account = %q, want Checking", transfer[1])
	}
	if transfer[10] != "Japan Cash" {
		t.Fatalf("transfer destination account = %q, want Japan Cash", transfer[10])
	}
	if transfer[11] != "1500" {
		t.Fatalf("transfer destination amount = %q, want 1500", transfer[11])
	}
}

func TestWriteTransactionsCSVUsesIDsWhenNamesAreMissing(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[0].PayeeID = 99
	book.Transactions[0].CategoryID = 88

	var out bytes.Buffer
	if err := WriteTransactionsCSV(&out, book); err != nil {
		t.Fatalf("WriteTransactionsCSV returned error: %v", err)
	}

	rows, err := csv.NewReader(bytes.NewReader(out.Bytes())).ReadAll()
	if err != nil {
		t.Fatalf("CSV output could not be parsed: %v", err)
	}

	if rows[1][2] != "99" {
		t.Fatalf("missing payee value = %q, want 99", rows[1][2])
	}
	if rows[1][3] != "88" {
		t.Fatalf("missing category value = %q, want 88", rows[1][3])
	}
}

func TestWriteTransactionsCSVWithSeparatorUsesSemicolon(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var out bytes.Buffer
	if err := WriteTransactionsCSVWithSeparator(&out, book, ';', false); err != nil {
		t.Fatalf("WriteTransactionsCSVWithSeparator returned error: %v", err)
	}

	reader := csv.NewReader(bytes.NewReader(out.Bytes()))
	reader.Comma = ';'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("CSV output with semicolon separator could not be parsed: %v", err)
	}

	if len(rows) != 5 {
		t.Fatalf("row count = %d, want 5 including header", len(rows))
	}

	if rows[0][0] != "date" {
		t.Fatalf("header column 0 = %q, want date", rows[0][0])
	}
}

func TestWriteTransactionsCSVWithSeparatorExpandedUsesSemicolon(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var out bytes.Buffer
	if err := WriteTransactionsCSVWithSeparatorExpanded(&out, book, ';'); err != nil {
		t.Fatalf("WriteTransactionsCSVWithSeparatorExpanded returned error: %v", err)
	}

	reader := csv.NewReader(bytes.NewReader(out.Bytes()))
	reader.Comma = ';'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("CSV output with semicolon separator could not be parsed: %v", err)
	}

	// Split transactions expand into multiple rows, so we should have more than 5 rows.
	if len(rows) < 5 {
		t.Fatalf("row count = %d, want at least 5 including header", len(rows))
	}
}
