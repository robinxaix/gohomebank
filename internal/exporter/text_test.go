package exporter

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestWriteTransactionsTextExportsTabSeparatedRows(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[0].Number = "CHK-42"

	var out bytes.Buffer
	if err := WriteTransactionsText(&out, book); err != nil {
		t.Fatalf("WriteTransactionsText returned error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 5 {
		t.Fatalf("line count = %d, want 5 including header", len(lines))
	}
	if lines[0] != "date\taccount\tpayee\tcategory\tamount\tpaymode\tstatus\tmemo\ttags\tnumber\tdestination_account\tdestination_amount" {
		t.Fatalf("header = %q", lines[0])
	}
	if !strings.Contains(lines[1], "738522\tChecking\tLocal Store\tGroceries\t-42.25\t6\t2\tGroceries\terrands\tCHK-42\t\t") {
		t.Fatalf("first transaction line = %q, want resolved tab-separated fields", lines[1])
	}
	if !strings.Contains(lines[4], "738525\tChecking\t\t\t-10.50\t0\t0\tEUR to JPY transfer\t\t\tJapan Cash\t1500") {
		t.Fatalf("transfer line = %q, want destination account and amount", lines[4])
	}
}

func TestWriteTransactionsTextFormattedUsesISODateAndAmountText(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[0].Number = "CHK-42"

	var out bytes.Buffer
	if err := WriteTransactionsTextFormatted(&out, book); err != nil {
		t.Fatalf("WriteTransactionsTextFormatted returned error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 5 {
		t.Fatalf("line count = %d, want 5 including header", len(lines))
	}
	if lines[0] != "date\taccount\tpayee\tcategory\tamount\tpaymode\tstatus\tmemo\ttags\tnumber\tdestination_account\tdestination_amount" {
		t.Fatalf("header = %q", lines[0])
	}
	if lines[1] != "2023-01-02\tChecking\tLocal Store\tGroceries\t-42.25\t6\t2\tGroceries\terrands\tCHK-42\t\t" {
		t.Fatalf("first transaction line = %q, want ISO date and formatted amount text", lines[1])
	}
	if strings.HasPrefix(lines[1], "738522\t") {
		t.Fatalf("first transaction line = %q, want formatted date instead of raw ordinal", lines[1])
	}
}

func TestWriteTransactionsTextExpandedSplitsExportsSplitRows(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[0].Number = "CHK-42"

	var out bytes.Buffer
	if err := WriteTransactionsTextExpandedSplits(&out, book); err != nil {
		t.Fatalf("WriteTransactionsTextExpandedSplits returned error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 6 {
		t.Fatalf("line count = %d, want 6 including header and expanded split rows", len(lines))
	}
	if lines[1] != "738522\tChecking\tLocal Store\tFood\t-20.00\t6\t2\tProduce\terrands\tCHK-42\t\t" {
		t.Fatalf("first split line = %q", lines[1])
	}
	if lines[2] != "738522\tChecking\tLocal Store\tGroceries\t-22.25\t6\t2\tPantry\terrands\tCHK-42\t\t" {
		t.Fatalf("second split line = %q", lines[2])
	}
}

func TestWriteTransactionsTextFormattedExpandedSplitsUsesISODateAndSplitRows(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[0].Number = "CHK-42"

	var out bytes.Buffer
	if err := WriteTransactionsTextFormattedExpandedSplits(&out, book); err != nil {
		t.Fatalf("WriteTransactionsTextFormattedExpandedSplits returned error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 6 {
		t.Fatalf("line count = %d, want 6 including header and expanded split rows", len(lines))
	}
	if lines[1] != "2023-01-02\tChecking\tLocal Store\tFood\t-20.00\t6\t2\tProduce\terrands\tCHK-42\t\t" {
		t.Fatalf("first split line = %q", lines[1])
	}
	if lines[2] != "2023-01-02\tChecking\tLocal Store\tGroceries\t-22.25\t6\t2\tPantry\terrands\tCHK-42\t\t" {
		t.Fatalf("second split line = %q", lines[2])
	}

	var rawOut bytes.Buffer
	if err := WriteTransactionsTextExpandedSplits(&rawOut, book); err != nil {
		t.Fatalf("WriteTransactionsTextExpandedSplits returned error: %v", err)
	}
	rawLines := strings.Split(strings.TrimSpace(rawOut.String()), "\n")
	if rawLines[1] != "738522\tChecking\tLocal Store\tFood\t-20.00\t6\t2\tProduce\terrands\tCHK-42\t\t" {
		t.Fatalf("raw split line = %q, want raw ordinal date unchanged", rawLines[1])
	}
}
