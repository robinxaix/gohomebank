package report

import (
	"fmt"
	"sort"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

func AccountBalances(book *model.Book) (map[int]money.Amount, error) {
	return AccountBalancesWithFilter(book, TransactionFilter{})
}

func AccountBalancesWithFilter(book *model.Book, filter TransactionFilter) (map[int]money.Amount, error) {
	if book == nil {
		return nil, fmt.Errorf("book is nil")
	}

	// Balance calculations always exclude non-balanceable transactions
	// (void, reminded unless included, imported, past-due).
	// This mirrors the C transaction_is_balanceable() guard.
	filter.ExcludeNonBalanceable = true

	balances := make(map[int]money.Amount, len(book.Accounts))
	for _, account := range book.Accounts {
		balances[account.Key] = account.InitialAmount
	}

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		isInternalTransfer := transaction.Flags&model.OF_INTXFER != 0

		// For internal transfers (OF_INTXFER), only update the source/owning account.
		// This mirrors C behavior where internal transfers only affect the source/owning account.
		if isInternalTransfer && transaction.AccountID != 0 {
			next, err := addToBalance(balances, transaction.AccountID, transaction.ParsedAmount)
			if err != nil {
				return nil, fmt.Errorf("transaction account %d: %w", transaction.AccountID, err)
			}
			balances[transaction.AccountID] = next
		} else if transaction.AccountID != 0 {
			// For non-transfer transactions or advanced transfers, update the source account
			next, err := addToBalance(balances, transaction.AccountID, transaction.ParsedAmount)
			if err != nil {
				return nil, fmt.Errorf("transaction account %d: %w", transaction.AccountID, err)
			}
			balances[transaction.AccountID] = next
		}
	}

	return balances, nil
}

func AccountBalancesInBaseCurrency(book *model.Book) (map[int]money.Amount, error) {
	return AccountBalancesInBaseCurrencyWithFilter(book, TransactionFilter{})
}

func AccountBalancesInBaseCurrencyWithFilter(book *model.Book, filter TransactionFilter) (map[int]money.Amount, error) {
	balances, err := AccountBalancesWithFilter(book, filter)
	if err != nil {
		return nil, err
	}

	return accountBalancesInCurrency(book, balances, book.BaseCurrencyID)
}

func AccountBalancesInCurrency(book *model.Book, targetCurrencyID int) (map[int]money.Amount, error) {
	return AccountBalancesInCurrencyWithFilter(book, targetCurrencyID, TransactionFilter{})
}

func AccountBalancesInCurrencyWithFilter(book *model.Book, targetCurrencyID int, filter TransactionFilter) (map[int]money.Amount, error) {
	balances, err := AccountBalancesWithFilter(book, filter)
	if err != nil {
		return nil, err
	}

	return accountBalancesInCurrency(book, balances, targetCurrencyID)
}

func accountBalancesInCurrency(book *model.Book, balances map[int]money.Amount, targetCurrencyID int) (map[int]money.Amount, error) {
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)
	convertedBalances := make(map[int]money.Amount, len(balances))
	for accountID, balance := range balances {
		amount, err := AmountToCurrency(book, balance, accountCurrencyIDs[accountID], targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("account %d: %w", accountID, err)
		}
		convertedBalances[accountID] = amount
	}

	return convertedBalances, nil
}

type AccountBalanceRow struct {
	AccountID   int
	AccountName string
	Position    int
	Balance     money.Amount
}

func AccountBalanceRows(book *model.Book) ([]AccountBalanceRow, error) {
	return AccountBalanceRowsWithFilter(book, TransactionFilter{})
}

func AccountBalanceRowsWithFilter(book *model.Book, filter TransactionFilter) ([]AccountBalanceRow, error) {
	balances, err := AccountBalancesWithFilter(book, filter)
	if err != nil {
		return nil, err
	}
	return accountBalanceRowsFromBalances(book.Accounts, balances), nil
}

func AccountBalanceRowsInBaseCurrency(book *model.Book) ([]AccountBalanceRow, error) {
	return AccountBalanceRowsInBaseCurrencyWithFilter(book, TransactionFilter{})
}

func AccountBalanceRowsInBaseCurrencyWithFilter(book *model.Book, filter TransactionFilter) ([]AccountBalanceRow, error) {
	balances, err := AccountBalancesInBaseCurrencyWithFilter(book, filter)
	if err != nil {
		return nil, err
	}
	return accountBalanceRowsFromBalances(book.Accounts, balances), nil
}

func AccountBalanceRowsInCurrency(book *model.Book, targetCurrencyID int) ([]AccountBalanceRow, error) {
	return AccountBalanceRowsInCurrencyWithFilter(book, targetCurrencyID, TransactionFilter{})
}

func AccountBalanceRowsInCurrencyWithFilter(book *model.Book, targetCurrencyID int, filter TransactionFilter) ([]AccountBalanceRow, error) {
	balances, err := AccountBalancesInCurrencyWithFilter(book, targetCurrencyID, filter)
	if err != nil {
		return nil, err
	}
	return accountBalanceRowsFromBalances(book.Accounts, balances), nil
}

func accountBalanceRowsFromBalances(accounts []model.Account, balances map[int]money.Amount) []AccountBalanceRow {
	rows := make([]AccountBalanceRow, 0, len(accounts))
	for _, account := range accounts {
		rows = append(rows, AccountBalanceRow{
			AccountID:   account.Key,
			AccountName: account.Name,
			Position:    account.Position,
			Balance:     balances[account.Key],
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

func addToBalance(balances map[int]money.Amount, accountID int, amount money.Amount) (money.Amount, error) {
	current, ok := balances[accountID]
	if !ok {
		return amount, nil
	}
	return current.Add(amount)
}
