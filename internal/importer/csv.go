package importer

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/robinxaix/gohomebank/internal/money"
)

type TransactionCSVRow struct {
	TransactionID        string
	Date                 int
	Account              string
	Payee                string
	Category             string
	Amount               money.Amount
	Paymode              int
	Status               int
	Memo                 string
	ParentMemo           string
	Tags                 string
	Number               string
	DestinationAccount   string
	DestinationAmount    money.Amount
	HasDestinationAmount bool
	HasTransferHint      bool
}

// homebankNativeColumns defines the fixed column order for HomeBank's native
// 8-column CSV format: date;paymode;info;payee;wording;amount;category;tags
var homebankNativeColumns = []string{"date", "paymode", "info", "payee", "wording", "amount", "category", "tags"}

func ReadTransactionsCSV(r io.Reader, amountScale int) ([]TransactionCSVRow, error) {
	// Read all data so we can detect the separator and format.
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("CSV is empty")
	}

	separator := detectCSVSeparator(data)
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = separator
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("CSV is empty")
	}

	firstRecord := records[0]
	isNative := isHomeBankNativeFormat(firstRecord)

	var header map[string]int
	if isNative {
		header = headerIndexFromColumns(homebankNativeColumns)
	} else {
		header = headerIndex(firstRecord)
		for _, column := range requiredTransactionColumns() {
			if _, ok := header[column]; !ok {
				return nil, fmt.Errorf("missing required column %q", column)
			}
		}
	}

	dataStart := 0
	if !isNative {
		dataStart = 1
	}

	rows := make([]TransactionCSVRow, 0, len(records)-dataStart)
	for rowIndex, record := range records[dataStart:] {
		lineNumber := rowIndex + dataStart + 1
		row, err := parseTransactionCSVRecord(record, header, amountScale, isNative)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNumber, err)
		}
		rows = append(rows, row)
	}

	return rows, nil
}

// detectCSVSeparator determines the CSV field separator by checking the first line.
// HomeBank's native 8-column format uses semicolons. Header-based CSV typically uses commas.
func detectCSVSeparator(data []byte) rune {
	firstLine := data
	if idx := bytes.IndexByte(data, '\n'); idx >= 0 {
		firstLine = data[:idx]
	}
	semicolonCount := bytes.Count(firstLine, []byte{';'})
	commaCount := bytes.Count(firstLine, []byte{','})
	if semicolonCount > commaCount {
		return ';'
	}
	return ','
}

// isHomeBankNativeFormat detects the headerless HomeBank 8-column CSV format.
// The C application uses a fixed column order: date;paymode;info;payee;wording;amount;category;tags
// If the first record has exactly 8 fields and the first field looks like a date (integer),
// treat it as the native format rather than a header row.
func isHomeBankNativeFormat(firstRecord []string) bool {
	if len(firstRecord) != 8 {
		return false
	}
	// In the native format the first column is a date (Julian day integer).
	// Header rows have column names like "date", not numeric values.
	_, err := strconv.Atoi(strings.TrimSpace(firstRecord[0]))
	return err == nil
}

func headerIndexFromColumns(columns []string) map[string]int {
	index := map[string]int{}
	for i, name := range columns {
		index[name] = i
	}
	return index
}

func parseTransactionCSVRecord(record []string, header map[string]int, amountScale int, isNative bool) (TransactionCSVRow, error) {
	date, err := parseIntColumn(record, header, "date")
	if err != nil {
		return TransactionCSVRow{}, err
	}
	amount, err := money.Parse(column(record, header, "amount"), amountScale)
	if err != nil {
		return TransactionCSVRow{}, fmt.Errorf("amount: %w", err)
	}
	paymode, err := parseOptionalIntColumn(record, header, "paymode")
	if err != nil {
		return TransactionCSVRow{}, err
	}
	status, err := parseOptionalIntColumn(record, header, "status")
	if err != nil {
		return TransactionCSVRow{}, err
	}
	destinationAmount, hasDestinationAmount, err := parseOptionalMoneyColumn(record, header, "destination_amount", amountScale)
	if err != nil {
		return TransactionCSVRow{}, err
	}

	// In the native HomeBank format, "info" maps to Number and "wording" maps to Memo.
	// In the header-based format, "info" maps to Number and "wording" is not used.
	number := column(record, header, "info")
	if !isNative {
		number = column(record, header, "number")
	}
	memo := column(record, header, "wording")
	if !isNative {
		memo = column(record, header, "memo")
	}

	return TransactionCSVRow{
		TransactionID:        column(record, header, "transaction_id"),
		Date:                 date,
		Account:              column(record, header, "account"),
		Payee:                column(record, header, "payee"),
		Category:             column(record, header, "category"),
		Amount:               amount,
		Paymode:              paymode,
		Status:               status,
		Memo:                 memo,
		ParentMemo:           column(record, header, "parent_memo"),
		Tags:                 column(record, header, "tags"),
		Number:               number,
		DestinationAccount:   column(record, header, "destination_account"),
		DestinationAmount:    destinationAmount,
		HasDestinationAmount: hasDestinationAmount,
		HasTransferHint:      hasTransferHint(record, header, hasDestinationAmount),
	}, nil
}

func hasTransferHint(record []string, header map[string]int, hasDestinationAmount bool) bool {
	return column(record, header, "destination_account") != "" || hasDestinationAmount
}

func headerIndex(header []string) map[string]int {
	index := map[string]int{}
	for i, name := range header {
		index[strings.ToLower(strings.TrimSpace(name))] = i
	}
	return index
}

func requiredTransactionColumns() []string {
	return []string{"date", "account", "payee", "category", "amount", "paymode", "status", "memo", "tags"}
}

func parseIntColumn(record []string, header map[string]int, name string) (int, error) {
	value := column(record, header, name)
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s: invalid integer %q", name, value)
	}
	return parsed, nil
}

func parseOptionalIntColumn(record []string, header map[string]int, name string) (int, error) {
	value := column(record, header, name)
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s: invalid integer %q", name, value)
	}
	return parsed, nil
}

func parseOptionalMoneyColumn(record []string, header map[string]int, name string, amountScale int) (money.Amount, bool, error) {
	value := column(record, header, name)
	if value == "" {
		return money.Amount{}, false, nil
	}
	parsed, err := money.Parse(value, amountScale)
	if err != nil {
		return money.Amount{}, false, fmt.Errorf("%s: %w", name, err)
	}
	return parsed, true, nil
}

func column(record []string, header map[string]int, name string) string {
	index, ok := header[name]
	if !ok {
		return ""
	}
	if index >= len(record) {
		return ""
	}
	return strings.TrimSpace(record[index])
}
