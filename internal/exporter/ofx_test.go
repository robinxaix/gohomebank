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

func TestWriteTransactionsOFXExportsAccountTransactions(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[0].Number = "CHK-42"

	var out bytes.Buffer
	if err := WriteTransactionsOFX(&out, book, 1); err != nil {
		t.Fatalf("WriteTransactionsOFX returned error: %v", err)
	}

	output := out.String()
	for _, want := range []string{
		"OFXHEADER:100",
		"<OFX>",
		"<BANKID>Test Bank",
		"<ACCTID>CHK-1",
		"<CURDEF>EUR",
		"<BANKTRANLIST>",
		"<DTSTART>20230102",
		"<DTEND>20230105",
		"<TRNTYPE>DEBIT",
		"<DTPOSTED>20230102",
		"<TRNAMT>-42.25",
		"<FITID>1-738522-0",
		"<CHECKNUM>CHK-42",
		"<NAME>Local Store",
		"<MEMO>Groceries",
		"<TRNTYPE>DEBIT",
		"<TRNAMT>-10.50",
		"<FITID>1-738525-3",
		"<MEMO>EUR to JPY transfer",
		"</OFX>",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("OFX output missing %q:\n%s", want, output)
		}
	}
	if strings.Contains(output, "<TRNAMT>100") {
		t.Fatalf("OFX output included transaction from another account:\n%s", output)
	}
}

func TestWriteTransactionsOFXExportsLedgerBalance(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var out bytes.Buffer
	if err := WriteTransactionsOFX(&out, book, 1); err != nil {
		t.Fatalf("WriteTransactionsOFX returned error: %v", err)
	}

	output := out.String()
	for _, want := range []string{
		"<LEDGERBAL>",
		"<BALAMT>47.75",
		"<DTASOF>20230105",
		"</LEDGERBAL>",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("OFX output missing ledger balance %q:\n%s", want, output)
		}
	}
}

func TestWriteTransactionsOFXExportsSignonMetadata(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var out bytes.Buffer
	if err := WriteTransactionsOFX(&out, book, 1); err != nil {
		t.Fatalf("WriteTransactionsOFX returned error: %v", err)
	}

	output := out.String()
	for _, want := range []string{
		"<SIGNONMSGSRSV1>",
		"<SONRS>",
		"<STATUS>",
		"<CODE>0",
		"<SEVERITY>INFO",
		"</STATUS>",
		"<DTSERVER>20230105",
		"<LANGUAGE>ENG",
		"</SONRS>",
		"</SIGNONMSGSRSV1>",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("OFX output missing signon metadata %q:\n%s", want, output)
		}
	}
}

func TestWriteTransactionsOFXExportsFinancialInstitutionMetadata(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var out bytes.Buffer
	if err := WriteTransactionsOFX(&out, book, 1); err != nil {
		t.Fatalf("WriteTransactionsOFX returned error: %v", err)
	}

	output := out.String()
	for _, want := range []string{
		"<FI>",
		"<ORG>Test Bank",
		"<FID>CHK-1",
		"</FI>",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("OFX output missing financial institution metadata %q:\n%s", want, output)
		}
	}
}

func TestWriteTransactionsOFXExportsCreditCardStatement(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Accounts = append(book.Accounts, model.Account{
		Key:           4,
		Type:          4,
		CurrencyID:    1,
		Name:          "Visa",
		Number:        "VISA-1",
		InitialAmount: money.NewMinorUnits(0, 2),
	})
	book.Transactions = append(book.Transactions, model.Transaction{
		Date:         738526,
		Amount:       "-25.00",
		ParsedAmount: money.NewMinorUnits(-2500, 2),
		AccountID:    4,
		Memo:         "Card lunch",
	})

	var out bytes.Buffer
	if err := WriteTransactionsOFX(&out, book, 4); err != nil {
		t.Fatalf("WriteTransactionsOFX returned error: %v", err)
	}

	output := out.String()
	for _, want := range []string{
		"<CREDITCARDMSGSRSV1>",
		"<CCSTMTTRNRS>",
		"<CCSTMTRS>",
		"<CCACCTFROM>",
		"<ACCTID>VISA-1",
		"</CCACCTFROM>",
		"<TRNAMT>-25.00",
		"<MEMO>Card lunch",
		"</CCSTMTRS>",
		"</CCSTMTTRNRS>",
		"</CREDITCARDMSGSRSV1>",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("credit card OFX output missing %q:\n%s", want, output)
		}
	}
	for _, unwanted := range []string{
		"<BANKMSGSRSV1>",
		"<BANKACCTFROM>",
		"<ACCTTYPE>CHECKING",
	} {
		if strings.Contains(output, unwanted) {
			t.Fatalf("credit card OFX output included %q:\n%s", unwanted, output)
		}
	}
}

func TestWriteTransactionsOFXExportsSavingsAccountType(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Accounts[1].Type = 7
	book.Accounts[1].Number = "SAV-1"

	var out bytes.Buffer
	if err := WriteTransactionsOFX(&out, book, 2); err != nil {
		t.Fatalf("WriteTransactionsOFX returned error: %v", err)
	}

	output := out.String()
	for _, want := range []string{
		"<BANKACCTFROM>",
		"<ACCTID>SAV-1",
		"<ACCTTYPE>SAVINGS",
		"</BANKACCTFROM>",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("savings OFX output missing %q:\n%s", want, output)
		}
	}
}
