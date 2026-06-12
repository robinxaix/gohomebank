package report

import (
	"fmt"
	"sort"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

// BalanceType identifies which balance category to compute.
// Mirrors the four balance fields per account in the C code (hb-account.h).
type BalanceType int

const (
	// BalanceReconciled includes only reconciled (status=2) transactions.
	BalanceReconciled BalanceType = iota
	// BalanceCleared includes cleared (status=1) and reconciled (status=2) transactions.
	BalanceCleared
	// BalanceToday includes all balanceable transactions with date <= today.
	BalanceToday
	// BalanceFuture includes all balanceable transactions regardless of date.
	BalanceFuture
)

// AccountBalancesByType computes balances for all accounts, broken down by
// the four standard categories. Each account's initial amount is included in
// all four balances. The filter is applied before categorization.
// Mirrors account_compute_balances() in hb-account.c:792-846.
func AccountBalancesByType(book *model.Book, today int, filter TransactionFilter) (map[int]AccountBalanceSet, error) {
	if book == nil {
		return nil, fmt.Errorf("book is nil")
	}

	filter.ExcludeNonBalanceable = true

	result := make(map[int]AccountBalanceSet, len(book.Accounts))
	for _, account := range book.Accounts {
		result[account.Key] = AccountBalanceSet{
			Reconciled: account.InitialAmount,
			Cleared:    account.InitialAmount,
			Today:      account.InitialAmount,
			Future:     account.InitialAmount,
		}
	}

	for _, txn := range FilterTransactions(book.Transactions, filter) {
		isInternalTransfer := txn.Flags&model.OF_INTXFER != 0

		// For internal transfers (OF_INTXFER), only update the source/owning account.
		// This mirrors C behavior where internal transfers only affect the source/owning account.
		if isInternalTransfer && txn.AccountID != 0 {
			if err := addToBalanceSet(result, txn.AccountID, txn.ParsedAmount, txn, today); err != nil {
				return nil, err
			}
		} else if txn.AccountID != 0 {
			// For non-transfer transactions or advanced transfers, update the source account
			if err := addToBalanceSet(result, txn.AccountID, txn.ParsedAmount, txn, today); err != nil {
				return nil, err
			}
		}
	}

	return result, nil
}

// AccountBalanceSet holds the four standard balance types for a single account.
type AccountBalanceSet struct {
	Reconciled money.Amount
	Cleared    money.Amount
	Today      money.Amount
	Future     money.Amount
}

func addToBalanceSet(sets map[int]AccountBalanceSet, accountID int, amount money.Amount, txn model.Transaction, today int) error {
	set, ok := sets[accountID]
	if !ok {
		set = AccountBalanceSet{}
	}

	var err error

	// Future: always added (mirrors acc->bal_future)
	set.Future, err = set.Future.Add(amount)
	if err != nil {
		return fmt.Errorf("account %d future: %w", accountID, err)
	}

	// Today: added if date <= today (mirrors acc->bal_today)
	if txn.Date <= today {
		set.Today, err = set.Today.Add(amount)
		if err != nil {
			return fmt.Errorf("account %d today: %w", accountID, err)
		}
	}

	// Cleared: added if cleared (status=1) (mirrors acc->bal_clear)
	if txn.Status == model.TXN_STATUS_CLEARED {
		set.Cleared, err = set.Cleared.Add(amount)
		if err != nil {
			return fmt.Errorf("account %d cleared: %w", accountID, err)
		}
	}

	// Reconciled: added if reconciled (status=2), also adds to cleared
	// (mirrors acc->bal_recon + acc->bal_clear for reconciled)
	if txn.Status == model.TXN_STATUS_RECONCILED {
		set.Reconciled, err = set.Reconciled.Add(amount)
		if err != nil {
			return fmt.Errorf("account %d reconciled: %w", accountID, err)
		}
		set.Cleared, err = set.Cleared.Add(amount)
		if err != nil {
			return fmt.Errorf("account %d cleared (from reconciled): %w", accountID, err)
		}
	}

	sets[accountID] = set
	return nil
}

// AccountBalanceRowSet holds the four standard balance types for a row
// in a balance report.
type AccountBalanceRowSet struct {
	AccountID   int
	AccountName string
	Position    int
	Reconciled  money.Amount
	Cleared     money.Amount
	Today       money.Amount
	Future      money.Amount
}

// AccountBalanceRowsByType computes four balance types per account and returns
// sorted rows. The today parameter is a Julian day number used to separate
// "today" balances from "future" balances.
func AccountBalanceRowsByType(book *model.Book, today int, filter TransactionFilter) ([]AccountBalanceRowSet, error) {
	sets, err := AccountBalancesByType(book, today, filter)
	if err != nil {
		return nil, err
	}

	rows := make([]AccountBalanceRowSet, 0, len(book.Accounts))
	for _, account := range book.Accounts {
		set := sets[account.Key]
		rows = append(rows, AccountBalanceRowSet{
			AccountID:   account.Key,
			AccountName: account.Name,
			Position:    account.Position,
			Reconciled:  set.Reconciled,
			Cleared:     set.Cleared,
			Today:       set.Today,
			Future:      set.Future,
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

	return rows, nil
}

// AccountBalancesByTypeInCurrency converts a balance-by-type map to a target currency.
func AccountBalancesByTypeInCurrency(book *model.Book, sets map[int]AccountBalanceSet, targetCurrencyID int) (map[int]AccountBalanceSet, error) {
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)
	converted := make(map[int]AccountBalanceSet, len(sets))
	for accountID, set := range sets {
		curID := accountCurrencyIDs[accountID]
		recon, err := AmountToCurrency(book, set.Reconciled, curID, targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("account %d reconciled: %w", accountID, err)
		}
		cleared, err := AmountToCurrency(book, set.Cleared, curID, targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("account %d cleared: %w", accountID, err)
		}
		today, err := AmountToCurrency(book, set.Today, curID, targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("account %d today: %w", accountID, err)
		}
		future, err := AmountToCurrency(book, set.Future, curID, targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("account %d future: %w", accountID, err)
		}
		converted[accountID] = AccountBalanceSet{
			Reconciled: recon,
			Cleared:    cleared,
			Today:      today,
			Future:     future,
		}
	}
	return converted, nil
}

// AccountBalanceRowsByTypeInCurrency computes four balance types per account
// converted to the target currency and returns sorted rows.
func AccountBalanceRowsByTypeInCurrency(book *model.Book, today int, targetCurrencyID int, filter TransactionFilter) ([]AccountBalanceRowSet, error) {
	sets, err := AccountBalancesByType(book, today, filter)
	if err != nil {
		return nil, err
	}
	converted, err := AccountBalancesByTypeInCurrency(book, sets, targetCurrencyID)
	if err != nil {
		return nil, err
	}
	return balanceTypeRowsFromSets(book, converted), nil
}

// AccountBalanceRowsByTypeInBaseCurrency computes four balance types per account
// converted to the book's base currency and returns sorted rows.
func AccountBalanceRowsByTypeInBaseCurrency(book *model.Book, today int, filter TransactionFilter) ([]AccountBalanceRowSet, error) {
	if book == nil {
		return nil, fmt.Errorf("book is nil")
	}
	return AccountBalanceRowsByTypeInCurrency(book, today, book.BaseCurrencyID, filter)
}

func balanceTypeRowsFromSets(book *model.Book, sets map[int]AccountBalanceSet) []AccountBalanceRowSet {
	rows := make([]AccountBalanceRowSet, 0, len(book.Accounts))
	for _, account := range book.Accounts {
		set := sets[account.Key]
		rows = append(rows, AccountBalanceRowSet{
			AccountID:   account.Key,
			AccountName: account.Name,
			Position:    account.Position,
			Reconciled:  set.Reconciled,
			Cleared:     set.Cleared,
			Today:       set.Today,
			Future:      set.Future,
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
