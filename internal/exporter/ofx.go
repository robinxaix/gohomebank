package exporter

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/report"
)

func WriteTransactionsOFX(w io.Writer, book *model.Book, accountID int) error {
	account, ok := accountByID(book.Accounts, accountID)
	if !ok {
		return fmt.Errorf("account %d not found", accountID)
	}
	currencyISO := currencyISOByID(book.Currencies, account.CurrencyID)
	if currencyISO == "" {
		currencyISO = book.BaseCurrencyISO()
	}

	transactions := make([]indexedTransaction, 0)
	for index, transaction := range book.Transactions {
		if transaction.AccountID == accountID {
			transactions = append(transactions, indexedTransaction{
				Index:       index,
				Transaction: transaction,
			})
		}
	}
	payeeNames := payeeNameMap(book.Payees)

	startDate, endDate := ofxDateRange(transactions)
	balances, err := report.AccountBalances(book)
	if err != nil {
		return err
	}
	ledgerBalance := balances[accountID]

	if _, err := fmt.Fprintln(w, "OFXHEADER:100"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "DATA:OFXSGML"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "VERSION:102"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "SECURITY:NONE"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "ENCODING:UTF-8"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "CHARSET:UTF-8"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}

	profile := ofxAccountProfile(account)
	fmt.Fprintln(w, "<OFX>")
	writeOFXSignon(w, endDate, account)
	fmt.Fprintf(w, "<%s>\n", profile.MessageSet)
	fmt.Fprintf(w, "<%s>\n", profile.Response)
	fmt.Fprintf(w, "<%s>\n", profile.Statement)
	fmt.Fprintf(w, "<CURDEF>%s\n", ofxEscape(currencyISO))
	fmt.Fprintf(w, "<%s>\n", profile.AccountFrom)
	if profile.IncludeBankID {
		fmt.Fprintf(w, "<BANKID>%s\n", ofxEscape(account.BankName))
	}
	fmt.Fprintf(w, "<ACCTID>%s\n", ofxEscape(ofxAccountID(account)))
	if profile.AccountType != "" {
		fmt.Fprintf(w, "<ACCTTYPE>%s\n", profile.AccountType)
	}
	fmt.Fprintf(w, "</%s>\n", profile.AccountFrom)
	fmt.Fprintln(w, "<BANKTRANLIST>")
	if startDate != "" {
		fmt.Fprintf(w, "<DTSTART>%s\n", startDate)
		fmt.Fprintf(w, "<DTEND>%s\n", endDate)
	}
	for _, item := range transactions {
		writeOFXTransaction(w, item, payeeNames)
	}
	fmt.Fprintln(w, "</BANKTRANLIST>")
	writeOFXLedgerBalance(w, ledgerBalance.String(), endDate)
	fmt.Fprintf(w, "</%s>\n", profile.Statement)
	fmt.Fprintf(w, "</%s>\n", profile.Response)
	fmt.Fprintf(w, "</%s>\n", profile.MessageSet)
	fmt.Fprintln(w, "</OFX>")
	return nil
}

func writeOFXSignon(w io.Writer, serverDate string, account model.Account) {
	fmt.Fprintln(w, "<SIGNONMSGSRSV1>")
	fmt.Fprintln(w, "<SONRS>")
	fmt.Fprintln(w, "<STATUS>")
	fmt.Fprintln(w, "<CODE>0")
	fmt.Fprintln(w, "<SEVERITY>INFO")
	fmt.Fprintln(w, "</STATUS>")
	if serverDate != "" {
		fmt.Fprintf(w, "<DTSERVER>%s\n", serverDate)
	}
	fmt.Fprintln(w, "<LANGUAGE>ENG")
	writeOFXFinancialInstitution(w, account)
	fmt.Fprintln(w, "</SONRS>")
	fmt.Fprintln(w, "</SIGNONMSGSRSV1>")
}

func writeOFXFinancialInstitution(w io.Writer, account model.Account) {
	fmt.Fprintln(w, "<FI>")
	fmt.Fprintf(w, "<ORG>%s\n", ofxEscape(ofxOrganization(account)))
	fmt.Fprintf(w, "<FID>%s\n", ofxEscape(ofxAccountID(account)))
	fmt.Fprintln(w, "</FI>")
}

func ofxOrganization(account model.Account) string {
	if strings.TrimSpace(account.BankName) != "" {
		return account.BankName
	}
	if strings.TrimSpace(account.Name) != "" {
		return account.Name
	}
	return "GoHomeBank"
}

type ofxAccountProfileSpec struct {
	MessageSet    string
	Response      string
	Statement     string
	AccountFrom   string
	AccountType   string
	IncludeBankID bool
}

func ofxAccountProfileForBank(account model.Account) ofxAccountProfileSpec {
	return ofxAccountProfileSpec{
		MessageSet:    "BANKMSGSRSV1",
		Response:      "STMTTRNRS",
		Statement:     "STMTRS",
		AccountFrom:   "BANKACCTFROM",
		AccountType:   ofxBankAccountType(account.Type),
		IncludeBankID: true,
	}
}

func ofxAccountProfile(account model.Account) ofxAccountProfileSpec {
	const homeBankCreditCard = 4
	if account.Type == homeBankCreditCard {
		return ofxAccountProfileSpec{
			MessageSet:  "CREDITCARDMSGSRSV1",
			Response:    "CCSTMTTRNRS",
			Statement:   "CCSTMTRS",
			AccountFrom: "CCACCTFROM",
		}
	}
	return ofxAccountProfileForBank(account)
}

func ofxBankAccountType(accountType int) string {
	const homeBankSavings = 7
	if accountType == homeBankSavings {
		return "SAVINGS"
	}
	return "CHECKING"
}

type indexedTransaction struct {
	Index       int
	Transaction model.Transaction
}

func writeOFXTransaction(w io.Writer, item indexedTransaction, payeeNames map[int]string) {
	transaction := item.Transaction
	fmt.Fprintln(w, "<STMTTRN>")
	fmt.Fprintf(w, "<TRNTYPE>%s\n", ofxTransactionType(transaction))
	fmt.Fprintf(w, "<DTPOSTED>%s\n", ofxDate(transaction.Date))
	fmt.Fprintf(w, "<TRNAMT>%s\n", ofxEscape(transaction.ParsedAmount.String()))
	fmt.Fprintf(w, "<FITID>%d-%d-%d\n", transaction.AccountID, transaction.Date, item.Index)
	if transaction.Number != "" {
		fmt.Fprintf(w, "<CHECKNUM>%s\n", ofxEscape(transaction.Number))
	}
	if transaction.PayeeID != 0 {
		fmt.Fprintf(w, "<NAME>%s\n", ofxEscape(lookupName(payeeNames, transaction.PayeeID)))
	}
	fmt.Fprintf(w, "<MEMO>%s\n", ofxEscape(transaction.Memo))
	fmt.Fprintln(w, "</STMTTRN>")
}

func writeOFXLedgerBalance(w io.Writer, amount string, asOfDate string) {
	fmt.Fprintln(w, "<LEDGERBAL>")
	fmt.Fprintf(w, "<BALAMT>%s\n", ofxEscape(amount))
	if asOfDate != "" {
		fmt.Fprintf(w, "<DTASOF>%s\n", asOfDate)
	}
	fmt.Fprintln(w, "</LEDGERBAL>")
}

func ofxTransactionType(transaction model.Transaction) string {
	if transaction.ParsedAmount.MinorUnits() < 0 {
		return "DEBIT"
	}
	return "CREDIT"
}

func ofxDateRange(transactions []indexedTransaction) (string, string) {
	if len(transactions) == 0 {
		return "", ""
	}
	minDate := transactions[0].Transaction.Date
	maxDate := transactions[0].Transaction.Date
	for _, item := range transactions[1:] {
		if item.Transaction.Date < minDate {
			minDate = item.Transaction.Date
		}
		if item.Transaction.Date > maxDate {
			maxDate = item.Transaction.Date
		}
	}
	return ofxDate(minDate), ofxDate(maxDate)
}

func ofxDate(ordinal int) string {
	if ordinal <= 0 {
		return ""
	}
	date := time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, ordinal-1)
	return date.Format("20060102")
}

func accountByID(accounts []model.Account, accountID int) (model.Account, bool) {
	for _, account := range accounts {
		if account.Key == accountID {
			return account, true
		}
	}
	return model.Account{}, false
}

func currencyISOByID(currencies []model.Currency, currencyID int) string {
	for _, currency := range currencies {
		if currency.Key == currencyID {
			return currency.ISOCode
		}
	}
	return ""
}

func ofxAccountID(account model.Account) string {
	if strings.TrimSpace(account.Number) != "" {
		return account.Number
	}
	return strconv.Itoa(account.Key)
}

func ofxEscape(value string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
	)
	return replacer.Replace(value)
}
