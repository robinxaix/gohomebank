package report

import (
	"fmt"
	"sort"
	"strings"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

func PayeeTotals(transactions []model.Transaction) (map[int]money.Amount, error) {
	totals := map[int]money.Amount{}

	for _, transaction := range transactions {
		if transaction.PayeeID == 0 {
			continue
		}
		current, ok := totals[transaction.PayeeID]
		if !ok {
			totals[transaction.PayeeID] = transaction.ParsedAmount
			continue
		}
		next, err := current.Add(transaction.ParsedAmount)
		if err != nil {
			return nil, fmt.Errorf("payee %d: %w", transaction.PayeeID, err)
		}
		totals[transaction.PayeeID] = next
	}

	return totals, nil
}

func PayeeTotalsInBaseCurrency(book *model.Book) (map[int]money.Amount, error) {
	return PayeeTotalsInBaseCurrencyWithFilter(book, TransactionFilter{})
}

func PayeeTotalsInBaseCurrencyWithFilter(book *model.Book, filter TransactionFilter) (map[int]money.Amount, error) {
	totals := map[int]money.Amount{}
	if book == nil {
		return totals, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		if transaction.PayeeID == 0 {
			continue
		}
		amount, err := AmountToBaseCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID])
		if err != nil {
			return nil, fmt.Errorf("payee %d: %w", transaction.PayeeID, err)
		}
		current, ok := totals[transaction.PayeeID]
		if !ok {
			totals[transaction.PayeeID] = amount
			continue
		}
		next, err := current.Add(amount)
		if err != nil {
			return nil, fmt.Errorf("payee %d: %w", transaction.PayeeID, err)
		}
		totals[transaction.PayeeID] = next
	}

	return totals, nil
}

func PayeeTotalsInCurrency(book *model.Book, targetCurrencyID int) (map[int]money.Amount, error) {
	return PayeeTotalsInCurrencyWithFilter(book, targetCurrencyID, TransactionFilter{})
}

func PayeeTotalsInCurrencyWithFilter(book *model.Book, targetCurrencyID int, filter TransactionFilter) (map[int]money.Amount, error) {
	totals := map[int]money.Amount{}
	if book == nil {
		return totals, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		if transaction.PayeeID == 0 {
			continue
		}
		amount, err := AmountToCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID], targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("payee %d: %w", transaction.PayeeID, err)
		}
		current, ok := totals[transaction.PayeeID]
		if !ok {
			totals[transaction.PayeeID] = amount
			continue
		}
		next, err := current.Add(amount)
		if err != nil {
			return nil, fmt.Errorf("payee %d: %w", transaction.PayeeID, err)
		}
		totals[transaction.PayeeID] = next
	}

	return totals, nil
}

func TagTotals(transactions []model.Transaction) (map[string]money.Amount, error) {
	totals := map[string]money.Amount{}

	for _, transaction := range transactions {
		for _, tag := range strings.Fields(transaction.Tags) {
			current, ok := totals[tag]
			if !ok {
				totals[tag] = transaction.ParsedAmount
				continue
			}
			next, err := current.Add(transaction.ParsedAmount)
			if err != nil {
				return nil, fmt.Errorf("tag %q: %w", tag, err)
			}
			totals[tag] = next
		}
	}

	return totals, nil
}

func TagTotalsInBaseCurrency(book *model.Book) (map[string]money.Amount, error) {
	return TagTotalsInBaseCurrencyWithFilter(book, TransactionFilter{})
}

func TagTotalsInBaseCurrencyWithFilter(book *model.Book, filter TransactionFilter) (map[string]money.Amount, error) {
	totals := map[string]money.Amount{}
	if book == nil {
		return totals, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		tags := strings.Fields(transaction.Tags)
		if len(tags) == 0 {
			continue
		}
		amount, err := AmountToBaseCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID])
		if err != nil {
			return nil, fmt.Errorf("transaction account %d date %d: %w", transaction.AccountID, transaction.Date, err)
		}
		for _, tag := range tags {
			current, ok := totals[tag]
			if !ok {
				totals[tag] = amount
				continue
			}
			next, err := current.Add(amount)
			if err != nil {
				return nil, fmt.Errorf("tag %q: %w", tag, err)
			}
			totals[tag] = next
		}
	}

	return totals, nil
}

func TagTotalsInCurrency(book *model.Book, targetCurrencyID int) (map[string]money.Amount, error) {
	return TagTotalsInCurrencyWithFilter(book, targetCurrencyID, TransactionFilter{})
}

func TagTotalsInCurrencyWithFilter(book *model.Book, targetCurrencyID int, filter TransactionFilter) (map[string]money.Amount, error) {
	totals := map[string]money.Amount{}
	if book == nil {
		return totals, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		tags := strings.Fields(transaction.Tags)
		if len(tags) == 0 {
			continue
		}
		amount, err := AmountToCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID], targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("transaction account %d date %d: %w", transaction.AccountID, transaction.Date, err)
		}
		for _, tag := range tags {
			current, ok := totals[tag]
			if !ok {
				totals[tag] = amount
				continue
			}
			next, err := current.Add(amount)
			if err != nil {
				return nil, fmt.Errorf("tag %q: %w", tag, err)
			}
			totals[tag] = next
		}
	}

	return totals, nil
}

type IncomeExpenseSummary struct {
	Income  money.Amount
	Expense money.Amount
	Net     money.Amount
}

func IncomeExpenseTotals(transactions []model.Transaction) (IncomeExpenseSummary, error) {
	summary := IncomeExpenseSummary{}
	scaleSet := false
	scale := 0

	for _, transaction := range transactions {
		amount := transaction.ParsedAmount
		if !scaleSet {
			scale = amount.Scale()
			summary.Income = money.NewMinorUnits(0, scale)
			summary.Expense = money.NewMinorUnits(0, scale)
			summary.Net = money.NewMinorUnits(0, scale)
			scaleSet = true
		}
		if amount.Scale() != scale {
			return IncomeExpenseSummary{}, fmt.Errorf("cannot summarize amounts with scales %d and %d", scale, amount.Scale())
		}

		net, err := summary.Net.Add(amount)
		if err != nil {
			return IncomeExpenseSummary{}, err
		}
		summary.Net = net

		if amount.MinorUnits() > 0 {
			income, err := summary.Income.Add(amount)
			if err != nil {
				return IncomeExpenseSummary{}, err
			}
			summary.Income = income
		} else if amount.MinorUnits() < 0 {
			expense, err := summary.Expense.Add(amount)
			if err != nil {
				return IncomeExpenseSummary{}, err
			}
			summary.Expense = expense
		}
	}

	return summary, nil
}

func IncomeExpenseTotalsInBaseCurrency(book *model.Book) (IncomeExpenseSummary, error) {
	return IncomeExpenseTotalsInBaseCurrencyWithFilter(book, TransactionFilter{})
}

func IncomeExpenseTotalsInBaseCurrencyWithFilter(book *model.Book, filter TransactionFilter) (IncomeExpenseSummary, error) {
	if book == nil {
		return IncomeExpenseSummary{}, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)
	converted := make([]model.Transaction, 0, len(book.Transactions))

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		amount, err := AmountToBaseCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID])
		if err != nil {
			return IncomeExpenseSummary{}, fmt.Errorf("transaction account %d date %d: %w", transaction.AccountID, transaction.Date, err)
		}
		transaction.ParsedAmount = amount
		converted = append(converted, transaction)
	}

	return IncomeExpenseTotals(converted)
}

func IncomeExpenseTotalsInCurrency(book *model.Book, targetCurrencyID int) (IncomeExpenseSummary, error) {
	return IncomeExpenseTotalsInCurrencyWithFilter(book, targetCurrencyID, TransactionFilter{})
}

func IncomeExpenseTotalsInCurrencyWithFilter(book *model.Book, targetCurrencyID int, filter TransactionFilter) (IncomeExpenseSummary, error) {
	if book == nil {
		return IncomeExpenseSummary{}, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)
	converted := make([]model.Transaction, 0, len(book.Transactions))

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		amount, err := AmountToCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID], targetCurrencyID)
		if err != nil {
			return IncomeExpenseSummary{}, fmt.Errorf("transaction account %d date %d: %w", transaction.AccountID, transaction.Date, err)
		}
		transaction.ParsedAmount = amount
		converted = append(converted, transaction)
	}

	return IncomeExpenseTotals(converted)
}

type PayeeStatisticsRow struct {
	PayeeID   int
	PayeeName string
	Amount    money.Amount
}

type PayeeIncomeExpenseRow struct {
	PayeeID   int
	PayeeName string
	Income    money.Amount
	Expense   money.Amount
	Net       money.Amount
}

func PayeeStatisticsRows(book *model.Book) ([]PayeeStatisticsRow, error) {
	totals, err := PayeeTotals(book.Transactions)
	if err != nil {
		return nil, err
	}
	return PayeeStatisticsRowsFromTotals(book.Payees, totals), nil
}

func PayeeStatisticsRowsFromTotals(payees []model.Payee, totals map[int]money.Amount) []PayeeStatisticsRow {
	names := map[int]string{}
	for _, payee := range payees {
		names[payee.Key] = payee.Name
	}

	rows := make([]PayeeStatisticsRow, 0, len(totals))
	for payeeID, amount := range totals {
		name := names[payeeID]
		if name == "" {
			name = fmt.Sprintf("%d", payeeID)
		}
		rows = append(rows, PayeeStatisticsRow{
			PayeeID:   payeeID,
			PayeeName: name,
			Amount:    amount,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		left := absInt64(rows[i].Amount.MinorUnits())
		right := absInt64(rows[j].Amount.MinorUnits())
		if left == right {
			return rows[i].PayeeName < rows[j].PayeeName
		}
		return left > right
	})

	return rows
}

func PayeeIncomeExpenseRows(book *model.Book) ([]PayeeIncomeExpenseRow, error) {
	if book == nil {
		return nil, nil
	}
	return PayeeIncomeExpenseRowsFromTransactions(book.Payees, book.Transactions)
}

func PayeeIncomeExpenseRowsInBaseCurrency(book *model.Book, filter TransactionFilter) ([]PayeeIncomeExpenseRow, error) {
	if book == nil {
		return nil, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)
	transactions := []model.Transaction{}
	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		if transaction.PayeeID == 0 {
			continue
		}
		amount, err := AmountToBaseCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID])
		if err != nil {
			return nil, fmt.Errorf("payee %d transaction account %d date %d: %w", transaction.PayeeID, transaction.AccountID, transaction.Date, err)
		}
		transaction.ParsedAmount = amount
		transactions = append(transactions, transaction)
	}
	return PayeeIncomeExpenseRowsFromTransactions(book.Payees, transactions)
}

func PayeeIncomeExpenseRowsInCurrency(book *model.Book, targetCurrencyID int, filter TransactionFilter) ([]PayeeIncomeExpenseRow, error) {
	if book == nil {
		return nil, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)
	transactions := []model.Transaction{}
	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		if transaction.PayeeID == 0 {
			continue
		}
		amount, err := AmountToCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID], targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("payee %d transaction account %d date %d: %w", transaction.PayeeID, transaction.AccountID, transaction.Date, err)
		}
		transaction.ParsedAmount = amount
		transactions = append(transactions, transaction)
	}
	return PayeeIncomeExpenseRowsFromTransactions(book.Payees, transactions)
}

func PayeeIncomeExpenseRowsFromTransactions(payees []model.Payee, transactions []model.Transaction) ([]PayeeIncomeExpenseRow, error) {
	names := map[int]string{}
	for _, payee := range payees {
		names[payee.Key] = payee.Name
	}

	rowsByPayee := map[int]*PayeeIncomeExpenseRow{}
	for _, transaction := range transactions {
		if transaction.PayeeID == 0 {
			continue
		}
		row, ok := rowsByPayee[transaction.PayeeID]
		if !ok {
			row = &PayeeIncomeExpenseRow{
				PayeeID:   transaction.PayeeID,
				PayeeName: names[transaction.PayeeID],
				Income:    money.NewMinorUnits(0, transaction.ParsedAmount.Scale()),
				Expense:   money.NewMinorUnits(0, transaction.ParsedAmount.Scale()),
				Net:       money.NewMinorUnits(0, transaction.ParsedAmount.Scale()),
			}
			if row.PayeeName == "" {
				row.PayeeName = fmt.Sprintf("%d", transaction.PayeeID)
			}
			rowsByPayee[transaction.PayeeID] = row
		}
		if row.Net.Scale() != transaction.ParsedAmount.Scale() {
			return nil, fmt.Errorf("payee %d: cannot summarize amounts with scales %d and %d", transaction.PayeeID, row.Net.Scale(), transaction.ParsedAmount.Scale())
		}
		net, err := row.Net.Add(transaction.ParsedAmount)
		if err != nil {
			return nil, fmt.Errorf("payee %d net: %w", transaction.PayeeID, err)
		}
		row.Net = net
		if transaction.ParsedAmount.MinorUnits() > 0 {
			income, err := row.Income.Add(transaction.ParsedAmount)
			if err != nil {
				return nil, fmt.Errorf("payee %d income: %w", transaction.PayeeID, err)
			}
			row.Income = income
		} else if transaction.ParsedAmount.MinorUnits() < 0 {
			expense, err := row.Expense.Add(transaction.ParsedAmount)
			if err != nil {
				return nil, fmt.Errorf("payee %d expense: %w", transaction.PayeeID, err)
			}
			row.Expense = expense
		}
	}

	rows := make([]PayeeIncomeExpenseRow, 0, len(rowsByPayee))
	for _, row := range rowsByPayee {
		rows = append(rows, *row)
	}
	sort.Slice(rows, func(i, j int) bool {
		left := absInt64(rows[i].Net.MinorUnits())
		right := absInt64(rows[j].Net.MinorUnits())
		if left == right {
			return rows[i].PayeeName < rows[j].PayeeName
		}
		return left > right
	})
	return rows, nil
}

type TagStatisticsRow struct {
	Tag    string
	Amount money.Amount
}

type TagIncomeExpenseRow struct {
	Tag     string
	Income  money.Amount
	Expense money.Amount
	Net     money.Amount
}

func TagStatisticsRows(transactions []model.Transaction) ([]TagStatisticsRow, error) {
	totals, err := TagTotals(transactions)
	if err != nil {
		return nil, err
	}

	return TagStatisticsRowsFromTotals(totals), nil
}

func TagStatisticsRowsFromTotals(totals map[string]money.Amount) []TagStatisticsRow {
	rows := make([]TagStatisticsRow, 0, len(totals))
	for tag, amount := range totals {
		rows = append(rows, TagStatisticsRow{Tag: tag, Amount: amount})
	}
	sort.Slice(rows, func(i, j int) bool {
		left := absInt64(rows[i].Amount.MinorUnits())
		right := absInt64(rows[j].Amount.MinorUnits())
		if left == right {
			return rows[i].Tag < rows[j].Tag
		}
		return left > right
	})

	return rows
}

func TagIncomeExpenseRows(transactions []model.Transaction) ([]TagIncomeExpenseRow, error) {
	rowsByTag := map[string]*TagIncomeExpenseRow{}
	for _, transaction := range transactions {
		tags := strings.Fields(transaction.Tags)
		if len(tags) == 0 {
			continue
		}
		for _, tag := range tags {
			row, ok := rowsByTag[tag]
			if !ok {
				row = &TagIncomeExpenseRow{
					Tag:     tag,
					Income:  money.NewMinorUnits(0, transaction.ParsedAmount.Scale()),
					Expense: money.NewMinorUnits(0, transaction.ParsedAmount.Scale()),
					Net:     money.NewMinorUnits(0, transaction.ParsedAmount.Scale()),
				}
				rowsByTag[tag] = row
			}
			if row.Net.Scale() != transaction.ParsedAmount.Scale() {
				return nil, fmt.Errorf("tag %q: cannot summarize amounts with scales %d and %d", tag, row.Net.Scale(), transaction.ParsedAmount.Scale())
			}
			net, err := row.Net.Add(transaction.ParsedAmount)
			if err != nil {
				return nil, fmt.Errorf("tag %q net: %w", tag, err)
			}
			row.Net = net
			if transaction.ParsedAmount.MinorUnits() > 0 {
				income, err := row.Income.Add(transaction.ParsedAmount)
				if err != nil {
					return nil, fmt.Errorf("tag %q income: %w", tag, err)
				}
				row.Income = income
			} else if transaction.ParsedAmount.MinorUnits() < 0 {
				expense, err := row.Expense.Add(transaction.ParsedAmount)
				if err != nil {
					return nil, fmt.Errorf("tag %q expense: %w", tag, err)
				}
				row.Expense = expense
			}
		}
	}

	rows := make([]TagIncomeExpenseRow, 0, len(rowsByTag))
	for _, row := range rowsByTag {
		rows = append(rows, *row)
	}
	sort.Slice(rows, func(i, j int) bool {
		left := absInt64(rows[i].Net.MinorUnits())
		right := absInt64(rows[j].Net.MinorUnits())
		if left == right {
			return rows[i].Tag < rows[j].Tag
		}
		return left > right
	})
	return rows, nil
}

func TagIncomeExpenseRowsInBaseCurrency(book *model.Book, filter TransactionFilter) ([]TagIncomeExpenseRow, error) {
	if book == nil {
		return nil, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)
	transactions := []model.Transaction{}
	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		if strings.TrimSpace(transaction.Tags) == "" {
			continue
		}
		amount, err := AmountToBaseCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID])
		if err != nil {
			return nil, fmt.Errorf("transaction account %d date %d: %w", transaction.AccountID, transaction.Date, err)
		}
		transaction.ParsedAmount = amount
		transactions = append(transactions, transaction)
	}
	return TagIncomeExpenseRows(transactions)
}

func TagIncomeExpenseRowsInCurrency(book *model.Book, targetCurrencyID int, filter TransactionFilter) ([]TagIncomeExpenseRow, error) {
	if book == nil {
		return nil, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)
	transactions := []model.Transaction{}
	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		if strings.TrimSpace(transaction.Tags) == "" {
			continue
		}
		amount, err := AmountToCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID], targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("transaction account %d date %d: %w", transaction.AccountID, transaction.Date, err)
		}
		transaction.ParsedAmount = amount
		transactions = append(transactions, transaction)
	}
	return TagIncomeExpenseRows(transactions)
}

func absInt64(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}
