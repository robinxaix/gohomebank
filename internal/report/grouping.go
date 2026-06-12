package report

import (
	"fmt"
	"sort"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

// TransactionType represents the type of a transaction for grouping purposes.
type TransactionType int

const (
	TransactionTypeExpense TransactionType = iota
	TransactionTypeIncome
	TransactionTypeTransfer
	TransactionTypeInternalTransfer
	TransactionTypeOther
)

// TransactionTypeName returns a human-readable name for the transaction type.
func (t TransactionType) String() string {
	switch t {
	case TransactionTypeExpense:
		return "Expense"
	case TransactionTypeIncome:
		return "Income"
	case TransactionTypeTransfer:
		return "Transfer"
	case TransactionTypeInternalTransfer:
		return "Internal Transfer"
	case TransactionTypeOther:
		return "Other"
	default:
		return "Unknown"
	}
}

// TransactionType returns the type of a transaction based on its flags and amount.
func TransactionTypeFromTransaction(txn model.Transaction) TransactionType {
	isTransfer := txn.Flags&(model.OF_INTXFER|model.OF_ADVXFER) != 0

	if isTransfer {
		if txn.Flags&model.OF_INTXFER != 0 {
			return TransactionTypeInternalTransfer
		}
		return TransactionTypeTransfer
	}

	if txn.ParsedAmount.MinorUnits() > 0 {
		return TransactionTypeIncome
	}
	if txn.ParsedAmount.MinorUnits() < 0 {
		return TransactionTypeExpense
	}

	return TransactionTypeOther
}

// AccountTotals returns transaction totals grouped by account.
// This implements the ACCGROUP grouping mode.
func AccountTotals(transactions []model.Transaction) (map[int]money.Amount, error) {
	totals := map[int]money.Amount{}

	for _, transaction := range transactions {
		if transaction.AccountID == 0 {
			continue
		}
		current, ok := totals[transaction.AccountID]
		if !ok {
			totals[transaction.AccountID] = transaction.ParsedAmount
			continue
		}
		next, err := current.Add(transaction.ParsedAmount)
		if err != nil {
			return nil, fmt.Errorf("account %d: %w", transaction.AccountID, err)
		}
		totals[transaction.AccountID] = next
	}

	return totals, nil
}

// AccountTotalsInBaseCurrency returns transaction totals grouped by account in base currency.
func AccountTotalsInBaseCurrency(book *model.Book) (map[int]money.Amount, error) {
	return AccountTotalsInBaseCurrencyWithFilter(book, TransactionFilter{})
}

// AccountTotalsInBaseCurrencyWithFilter returns transaction totals grouped by account in base currency with filter.
func AccountTotalsInBaseCurrencyWithFilter(book *model.Book, filter TransactionFilter) (map[int]money.Amount, error) {
	totals := map[int]money.Amount{}
	if book == nil {
		return totals, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		if transaction.AccountID == 0 {
			continue
		}
		amount, err := AmountToBaseCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID])
		if err != nil {
			return nil, fmt.Errorf("account %d: %w", transaction.AccountID, err)
		}
		current, ok := totals[transaction.AccountID]
		if !ok {
			totals[transaction.AccountID] = amount
			continue
		}
		next, err := current.Add(amount)
		if err != nil {
			return nil, fmt.Errorf("account %d: %w", transaction.AccountID, err)
		}
		totals[transaction.AccountID] = next
	}

	return totals, nil
}

// AccountTotalsInCurrency returns transaction totals grouped by account in specified currency.
func AccountTotalsInCurrency(book *model.Book, targetCurrencyID int) (map[int]money.Amount, error) {
	return AccountTotalsInCurrencyWithFilter(book, targetCurrencyID, TransactionFilter{})
}

// AccountTotalsInCurrencyWithFilter returns transaction totals grouped by account in specified currency with filter.
func AccountTotalsInCurrencyWithFilter(book *model.Book, targetCurrencyID int, filter TransactionFilter) (map[int]money.Amount, error) {
	totals := map[int]money.Amount{}
	if book == nil {
		return totals, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		if transaction.AccountID == 0 {
			continue
		}
		amount, err := AmountToCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID], targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("account %d: %w", transaction.AccountID, err)
		}
		current, ok := totals[transaction.AccountID]
		if !ok {
			totals[transaction.AccountID] = amount
			continue
		}
		next, err := current.Add(amount)
		if err != nil {
			return nil, fmt.Errorf("account %d: %w", transaction.AccountID, err)
		}
		totals[transaction.AccountID] = next
	}

	return totals, nil
}

// TypeTotals returns transaction totals grouped by transaction type (expense, income, transfer).
// This implements the TYPE grouping mode.
func TypeTotals(transactions []model.Transaction) (map[TransactionType]money.Amount, error) {
	totals := map[TransactionType]money.Amount{}

	for _, transaction := range transactions {
		txnType := TransactionTypeFromTransaction(transaction)
		current, ok := totals[txnType]
		if !ok {
			totals[txnType] = transaction.ParsedAmount
			continue
		}
		next, err := current.Add(transaction.ParsedAmount)
		if err != nil {
			return nil, fmt.Errorf("type %s: %w", txnType, err)
		}
		totals[txnType] = next
	}

	return totals, nil
}

// TypeTotalsInBaseCurrency returns transaction totals grouped by type in base currency.
func TypeTotalsInBaseCurrency(book *model.Book) (map[TransactionType]money.Amount, error) {
	return TypeTotalsInBaseCurrencyWithFilter(book, TransactionFilter{})
}

// TypeTotalsInBaseCurrencyWithFilter returns transaction totals grouped by type in base currency with filter.
func TypeTotalsInBaseCurrencyWithFilter(book *model.Book, filter TransactionFilter) (map[TransactionType]money.Amount, error) {
	totals := map[TransactionType]money.Amount{}
	if book == nil {
		return totals, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		txnType := TransactionTypeFromTransaction(transaction)
		amount, err := AmountToBaseCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID])
		if err != nil {
			return nil, fmt.Errorf("transaction account %d date %d: %w", transaction.AccountID, transaction.Date, err)
		}
		current, ok := totals[txnType]
		if !ok {
			totals[txnType] = amount
			continue
		}
		next, err := current.Add(amount)
		if err != nil {
			return nil, fmt.Errorf("type %s: %w", txnType, err)
		}
		totals[txnType] = next
	}

	return totals, nil
}

// TypeTotalsInCurrency returns transaction totals grouped by type in specified currency.
func TypeTotalsInCurrency(book *model.Book, targetCurrencyID int) (map[TransactionType]money.Amount, error) {
	return TypeTotalsInCurrencyWithFilter(book, targetCurrencyID, TransactionFilter{})
}

// TypeTotalsInCurrencyWithFilter returns transaction totals grouped by type in specified currency with filter.
func TypeTotalsInCurrencyWithFilter(book *model.Book, targetCurrencyID int, filter TransactionFilter) (map[TransactionType]money.Amount, error) {
	totals := map[TransactionType]money.Amount{}
	if book == nil {
		return totals, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		txnType := TransactionTypeFromTransaction(transaction)
		amount, err := AmountToCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID], targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("transaction account %d date %d: %w", transaction.AccountID, transaction.Date, err)
		}
		current, ok := totals[txnType]
		if !ok {
			totals[txnType] = amount
			continue
		}
		next, err := current.Add(amount)
		if err != nil {
			return nil, fmt.Errorf("type %s: %w", txnType, err)
		}
		totals[txnType] = next
	}

	return totals, nil
}

// AccountTotalsRow represents a row in the account totals report.
type AccountTotalsRow struct {
	AccountID   int
	AccountName string
	Position    int
	Balance     money.Amount
}

// AccountTotalsRows returns formatted rows for account totals report.
func AccountTotalsRows(book *model.Book, totals map[int]money.Amount) []AccountTotalsRow {
	accountNames := namesByAccountID(book.Accounts)
	accountPositions := positionsByAccountID(book.Accounts)

	rows := make([]AccountTotalsRow, 0, len(totals))
	for accountID, balance := range totals {
		rows = append(rows, AccountTotalsRow{
			AccountID:   accountID,
			AccountName: accountNames[accountID],
			Position:    accountPositions[accountID],
			Balance:     balance,
		})
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Position == rows[j].Position {
			if rows[i].AccountName == rows[j].AccountName {
				return rows[i].AccountID < rows[j].AccountID
			}
			return rows[i].AccountName < rows[j].AccountName
		}
		return rows[i].Position < rows[j].Position
	})

	return rows
}

// TypeTotalsRow represents a row in the type totals report.
type TypeTotalsRow struct {
	Type   TransactionType
	Amount money.Amount
}

// TypeTotalsRows returns formatted rows for type totals report.
func TypeTotalsRows(totals map[TransactionType]money.Amount) []TypeTotalsRow {
	rows := make([]TypeTotalsRow, 0, len(totals))
	for txnType, amount := range totals {
		rows = append(rows, TypeTotalsRow{
			Type:   txnType,
			Amount: amount,
		})
	}

	// Sort by type order: Expense, Income, Transfer, Internal Transfer, Other
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].Type < rows[j].Type
	})

	return rows
}

// positionsByAccountID returns a map of account ID to position.
func positionsByAccountID(accounts []model.Account) map[int]int {
	result := map[int]int{}
	for _, acc := range accounts {
		result[acc.Key] = acc.Position
	}
	return result
}