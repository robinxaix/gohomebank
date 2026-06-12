package importer

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/robinxaix/gohomebank/internal/money"
)

type QIFTransactionRow struct {
	Date     string
	Amount   money.Amount
	Number   string
	Payee    string
	Memo     string
	Category string
	Splits   []QIFSplitRow
	Status   int
}

type QIFSplitRow struct {
	Category string
	Amount   money.Amount
	Memo     string
}

type QIFAccount struct {
	Name string
	Type int
}

func QIFTransactionsToCSVRows(qifRows []QIFTransactionRow) ([]TransactionCSVRow, error) {
	rows := make([]TransactionCSVRow, 0, len(qifRows))
	for i, qifRow := range qifRows {
		date, err := parseQIFDate(qifRow.Date)
		if err != nil {
			return nil, fmt.Errorf("qif row %d date: %w", i+1, err)
		}
		category := parseQIFCategory(qifRow.Category)
		rows = append(rows, TransactionCSVRow{
			Date:     date,
			Payee:    qifRow.Payee,
			Category: category.Name,
			Amount:   qifRow.Amount,
			Memo:     qifMemo(qifRow.Memo, category.TransferAccount),
			Number:   qifRow.Number,
		})
	}
	return rows, nil
}

func QIFTransactionsToExpandedCSVRows(qifRows []QIFTransactionRow) ([]TransactionCSVRow, error) {
	rows := []TransactionCSVRow{}
	for i, qifRow := range qifRows {
		if len(qifRow.Splits) == 0 {
			plainRows, err := QIFTransactionsToCSVRows([]QIFTransactionRow{qifRow})
			if err != nil {
				return nil, err
			}
			rows = append(rows, plainRows...)
			continue
		}

		date, err := parseQIFDate(qifRow.Date)
		if err != nil {
			return nil, fmt.Errorf("qif row %d date: %w", i+1, err)
		}
		for _, split := range qifRow.Splits {
			category := parseQIFCategory(split.Category)
			rows = append(rows, TransactionCSVRow{
				Date:       date,
				Payee:      qifRow.Payee,
				Category:   category.Name,
				Amount:     split.Amount,
				Memo:       qifMemo(split.Memo, category.TransferAccount),
				ParentMemo: qifRow.Memo,
				Number:     qifRow.Number,
			})
		}
	}
	return rows, nil
}

type qifCategory struct {
	Name            string
	TransferAccount string
}

func parseQIFCategory(value string) qifCategory {
	text := strings.TrimSpace(value)
	if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
		accountName := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(text, "["), "]"))
		return qifCategory{TransferAccount: accountName}
	}

	parts := strings.Split(text, ":")
	for index := len(parts) - 1; index >= 0; index-- {
		part := strings.TrimSpace(parts[index])
		if part != "" {
			return qifCategory{Name: part}
		}
	}
	return qifCategory{}
}

func QIFTransferAccountName(category string) string {
	return parseQIFCategory(category).TransferAccount
}

func qifMemo(memo string, transferAccount string) string {
	if transferAccount == "" {
		return memo
	}
	transferMemo := "Transfer: " + transferAccount
	if strings.TrimSpace(memo) == "" {
		return transferMemo
	}
	return memo + "; " + transferMemo
}

func parseQIFDate(value string) (int, error) {
	text := strings.TrimSpace(value)
	for _, layout := range []string{"01/02/2006", "01/02/06", "2006-01-02"} {
		parsed, err := time.Parse(layout, text)
		if err == nil {
			if parsed.Year() < 100 {
				parsed = parsed.AddDate(2000, 0, 0)
			}
			return gregorianOrdinal(parsed), nil
		}
	}
	return 0, fmt.Errorf("invalid QIF date %q", value)
}

func gregorianOrdinal(date time.Time) int {
	return date.YearDay() + daysBeforeYear(date.Year())
}

func daysBeforeYear(year int) int {
	previous := year - 1
	return previous*365 + previous/4 - previous/100 + previous/400
}

func ReadQIFTransactions(r io.Reader, amountScale int) ([]QIFTransactionRow, error) {
	result, err := ReadQIFFile(r, amountScale)
	if err != nil {
		return nil, err
	}
	return result.Transactions, nil
}

type QIFFile struct {
	Account      QIFAccount
	Transactions []QIFTransactionRow
}

func ReadQIFFile(r io.Reader, amountScale int) (QIFFile, error) {
	scanner := bufio.NewScanner(r)
	rows := []QIFTransactionRow{}
	current := QIFTransactionRow{}
	inRecord := false
	seenType := false
	inAccount := false
	account := QIFAccount{}

	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "!") {
			seenType = true
			if line == "!Account" || line == "!account" {
				inAccount = true
			} else {
				inAccount = false
			}
			continue
		}
		if !seenType {
			return QIFFile{}, fmt.Errorf("line %d: missing QIF type header", lineNumber)
		}

		// Handle !Account block fields
		if inAccount {
			if line == "^" {
				inAccount = false
				continue
			}
			if len(line) < 2 {
				continue
			}
			field := line[0]
			value := strings.TrimSpace(line[1:])
			switch field {
			case 'N':
				account.Name = value
			case 'T':
				account.Type = mapQIFAccountType(value)
			}
			continue
		}

		if line == "^" {
			if !inRecord {
				continue
			}
			rows = append(rows, current)
			current = QIFTransactionRow{}
			inRecord = false
			continue
		}

		if len(line) < 2 {
			continue
		}
		inRecord = true
		field := line[0]
		value := strings.TrimSpace(line[1:])
		switch field {
		case 'D':
			current.Date = value
		case 'T':
			amount, err := money.Parse(value, amountScale)
			if err != nil {
				return QIFFile{}, fmt.Errorf("line %d: amount: %w", lineNumber, err)
			}
			current.Amount = amount
		case 'N':
			current.Number = value
		case 'P':
			current.Payee = value
		case 'M':
			current.Memo = value
		case 'L':
			current.Category = value
		case 'C':
			current.Status = mapQIFStatus(value)
		case 'S':
			current.Splits = append(current.Splits, QIFSplitRow{Category: value})
		case '$':
			if len(current.Splits) == 0 {
				return QIFFile{}, fmt.Errorf("line %d: split amount without split category", lineNumber)
			}
			amount, err := money.Parse(value, amountScale)
			if err != nil {
				return QIFFile{}, fmt.Errorf("line %d: split amount: %w", lineNumber, err)
			}
			current.Splits[len(current.Splits)-1].Amount = amount
		case 'E':
			if len(current.Splits) == 0 {
				return QIFFile{}, fmt.Errorf("line %d: split memo without split category", lineNumber)
			}
			current.Splits[len(current.Splits)-1].Memo = value
		}
	}
	if err := scanner.Err(); err != nil {
		return QIFFile{}, err
	}
	if inRecord {
		return QIFFile{}, fmt.Errorf("unterminated QIF transaction record")
	}

	return QIFFile{
		Account:      account,
		Transactions: rows,
	}, nil
}

func mapQIFAccountType(typ string) int {
	switch strings.ToLower(strings.TrimSpace(typ)) {
	case "bank":
		return 1
	case "oth a":
		return 2
	case "cash":
		return 3
	case "ccard":
		return 4
	case "invst":
		return 5
	case "oth l":
		return 6
	default:
		return 0
	}
}

func mapQIFStatus(value string) int {
	switch strings.TrimSpace(value) {
	case "X", "R":
		return 2
	case "*", "c":
		return 1
	default:
		return 0
	}
}
