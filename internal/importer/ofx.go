package importer

import (
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/robinxaix/gohomebank/internal/money"
)

type OFXTransactionRow struct {
	Type         string
	Date         string
	Amount       money.Amount
	FitID        string
	Number       string
	Payee        string
	Category     string
	CategoryPath string
	Memo         string
	Paymode      int
}

type OFXStatement struct {
	AccountID    string
	Transactions []OFXTransactionRow
}

func ReadOFXTransactions(r io.Reader, amountScale int) ([]OFXTransactionRow, error) {
	statement, err := ReadOFXStatement(r, amountScale)
	if err != nil {
		return nil, err
	}
	return statement.Transactions, nil
}

func ReadOFXStatement(r io.Reader, amountScale int) (OFXStatement, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return OFXStatement{}, err
	}

	text := string(data)
	records := statementTransactionBlocks(text)
	rows := make([]OFXTransactionRow, 0, len(records))
	for index, record := range records {
		categoryPath := ofxCategoryPath(record)
		row := OFXTransactionRow{
			Type:         ofxField(record, "TRNTYPE"),
			Date:         ofxField(record, "DTPOSTED"),
			FitID:        ofxField(record, "FITID"),
			Number:       ofxField(record, "CHECKNUM"),
			Payee:        ofxField(record, "NAME"),
			Category:     leafCategoryName(categoryPath),
			CategoryPath: categoryPath,
			Memo:         ofxField(record, "MEMO"),
			Paymode:      mapOFXPaymode(ofxField(record, "TRNTYPE")),
		}
		amountText := ofxField(record, "TRNAMT")
		amount, err := money.Parse(amountText, amountScale)
		if err != nil {
			return OFXStatement{}, fmt.Errorf("OFX transaction %d amount: %w", index+1, err)
		}
		row.Amount = correctOFXAmountSign(ofxField(record, "TRNTYPE"), amount)
		rows = append(rows, row)
	}

	return OFXStatement{
		AccountID:    statementAccountID(text),
		Transactions: rows,
	}, nil
}

func statementAccountID(data string) string {
	blocks := regexp.MustCompile(`(?is)<(?:BANKACCTFROM|CCACCTFROM)\b[^>]*>(.*?)</(?:BANKACCTFROM|CCACCTFROM)>`).FindAllStringSubmatch(data, -1)
	for _, block := range blocks {
		accountID := ofxField(block[1], "ACCTID")
		if accountID != "" {
			return accountID
		}
	}
	return ofxField(data, "ACCTID")
}

func ofxCategory(record string) string {
	return leafCategoryName(ofxCategoryPath(record))
}

func ofxCategoryPath(record string) string {
	if category := ofxField(record, "CATEGORY"); category != "" {
		return category
	}
	return ofxField(record, "CATEGID")
}

func leafCategoryName(value string) string {
	text := strings.TrimSpace(value)
	for _, separator := range []string{":", "/"} {
		parts := strings.Split(text, separator)
		for index := len(parts) - 1; index >= 0; index-- {
			part := strings.TrimSpace(parts[index])
			if part != "" {
				return part
			}
		}
	}
	return text
}

func OFXTransactionsToCSVRows(ofxRows []OFXTransactionRow) ([]TransactionCSVRow, error) {
	rows := make([]TransactionCSVRow, 0, len(ofxRows))
	for i, ofxRow := range ofxRows {
		date, err := parseOFXDate(ofxRow.Date)
		if err != nil {
			return nil, fmt.Errorf("ofx row %d date: %w", i+1, err)
		}
		rows = append(rows, TransactionCSVRow{
			Date:     date,
			Payee:    ofxRow.Payee,
			Category: ofxRow.Category,
			Amount:   ofxRow.Amount,
			Memo:     ofxRow.Memo,
			Number:   ofxRow.Number,
		})
	}
	return rows, nil
}

func statementTransactionBlocks(data string) []string {
	re := regexp.MustCompile(`(?is)<STMTTRN\b[^>]*>(.*?)</STMTTRN>`)
	matches := re.FindAllStringSubmatch(data, -1)
	blocks := make([]string, 0, len(matches))
	for _, match := range matches {
		blocks = append(blocks, match[1])
	}
	return blocks
}

func ofxField(record string, name string) string {
	quoted := regexp.QuoteMeta(name)
	closed := regexp.MustCompile(`(?is)<` + quoted + `\b[^>]*>(.*?)</` + quoted + `>`)
	if match := closed.FindStringSubmatch(record); len(match) > 1 {
		return strings.TrimSpace(stripOFXTags(match[1]))
	}

	open := regexp.MustCompile(`(?is)<` + quoted + `\b[^>]*>([^<\r\n]*)`)
	if match := open.FindStringSubmatch(record); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}

	return ""
}

func stripOFXTags(value string) string {
	re := regexp.MustCompile(`(?is)<[^>]+>`)
	return re.ReplaceAllString(value, "")
}

func parseOFXDate(value string) (int, error) {
	text := strings.TrimSpace(value)
	if len(text) < 8 {
		return 0, fmt.Errorf("invalid OFX date %q", value)
	}
	parsed, err := time.Parse("20060102", text[:8])
	if err != nil {
		return 0, fmt.Errorf("invalid OFX date %q", value)
	}
	return gregorianOrdinal(parsed), nil
}

func mapOFXPaymode(trnType string) int {
	switch strings.ToUpper(strings.TrimSpace(trnType)) {
	case "CHECK":
		return 1
	case "CASH", "INT":
		return 2
	case "ATM":
		return 3
	case "POS":
		return 4
	case "DIRECTDEP":
		return 5
	case "XFER":
		return 6
	case "RECURPMT":
		return 7
	default:
		return 0
	}
}

func correctOFXAmountSign(trnType string, amount money.Amount) money.Amount {
	typ := strings.ToUpper(strings.TrimSpace(trnType))
	switch typ {
	case "CREDIT", "INT", "DIRECTDEP":
		if amount.MinorUnits() < 0 {
			return money.NewMinorUnits(-amount.MinorUnits(), amount.Scale())
		}
	case "DEBIT", "ATM", "CHECK", "POS", "RECURPMT", "PAYMENT", "CASH":
		if amount.MinorUnits() > 0 {
			return money.NewMinorUnits(-amount.MinorUnits(), amount.Scale())
		}
	}
	return amount
}
