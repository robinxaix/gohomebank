package report

import (
	"strings"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

type TransactionFilter struct {
	AccountIDs             []int
	PayeeIDs               []int
	CategoryIDs            []int
	TagIDs                 []int // Tag IDs for efficient matching
	MinAmount              money.Amount
	MaxAmount              money.Amount
	Text                   string
	Paymodes               []int
	MinDate                int
	MaxDate                int
	Statuses               []int
	IncludeNormalExpense   bool
	IncludeNormalIncome    bool
	IncludeTransferExpense bool
	IncludeTransferIncome  bool

	// ExcludeNonBalanceable excludes transactions that should not count toward
	// balances: void, reminded (unless IncludeRemind is true), imported,
	// and past-due scheduled transactions. This mirrors the C function
	// transaction_is_balanceable() in hb-transaction.c.
	ExcludeNonBalanceable bool

	// IncludeRemind controls whether reminded transactions (OF_REMIND) are
	// included when ExcludeNonBalanceable is true. Mirrors PREFS->includeremind.
	IncludeRemind bool
}

func FilterTransactions(transactions []model.Transaction, filter TransactionFilter) []model.Transaction {
	accountSet := intSet(filter.AccountIDs)
	payeeSet := intSet(filter.PayeeIDs)
	categorySet := intSet(filter.CategoryIDs)
	tagSet := intSet(filter.TagIDs)
	paymodeSet := intSet(filter.Paymodes)
	statusSet := intSet(filter.Statuses)

	filtered := make([]model.Transaction, 0, len(transactions))
	for _, transaction := range transactions {
		if filter.ExcludeNonBalanceable && !transaction.IsBalanceable(filter.IncludeRemind) {
			continue
		}
		if len(accountSet) > 0 && !matchesAccount(transaction, accountSet) {
			continue
		}
		if len(payeeSet) > 0 && !payeeSet[transaction.PayeeID] {
			continue
		}
		if len(categorySet) > 0 && !matchesCategory(transaction, categorySet) {
			continue
		}
		if len(tagSet) > 0 && !matchesTagIDs(transaction.TagIDs, tagSet) {
			continue
		}
		if !matchesAmountRange(transaction.ParsedAmount, filter.MinAmount, filter.MaxAmount) {
			continue
		}
		if filter.Text != "" && !matchesText(transaction, filter.Text) {
			continue
		}
		if len(paymodeSet) > 0 && !paymodeSet[transaction.Paymode] {
			continue
		}
		if typeFilterSet(filter) && !matchesType(transaction, filter) {
			continue
		}
		if filter.MinDate != 0 && transaction.Date < filter.MinDate {
			continue
		}
		if filter.MaxDate != 0 && transaction.Date > filter.MaxDate {
			continue
		}
		if len(statusSet) > 0 && !statusSet[transaction.Status] {
			continue
		}

		filtered = append(filtered, transaction)
	}

	return filtered
}

func matchesAccount(transaction model.Transaction, accountSet map[int]bool) bool {
	return accountSet[transaction.AccountID] || accountSet[transaction.DstAccountID]
}

func matchesCategory(transaction model.Transaction, categorySet map[int]bool) bool {
	if categorySet[transaction.CategoryID] {
		return true
	}
	for _, split := range transaction.Splits {
		if categorySet[split.CategoryID] {
			return true
		}
	}
	return false
}

// matchesTags checks if any tag in the space-separated string matches the tag set.
// DEPRECATED: Use matchesTagIDs for efficient ID-based matching.
func matchesTags(tags string, tagSet map[string]bool) bool {
	for _, tag := range strings.Fields(tags) {
		if tagSet[tag] {
			return true
		}
	}
	return false
}

// matchesTagIDs checks if any tag ID in the transaction's TagIDs matches the tag ID set.
func matchesTagIDs(tagIDs []int, tagSet map[int]bool) bool {
	for _, tagID := range tagIDs {
		if tagSet[tagID] {
			return true
		}
	}
	return false
}

func matchesText(transaction model.Transaction, needle string) bool {
	lowerNeedle := strings.ToLower(needle)
	return strings.Contains(strings.ToLower(transaction.Memo), lowerNeedle) ||
		strings.Contains(strings.ToLower(transaction.Number), lowerNeedle) ||
		strings.Contains(strings.ToLower(transaction.Tags), lowerNeedle)
}

func amountFilterSet(amount money.Amount) bool {
	return amount.MinorUnits() != 0
}

func typeFilterSet(filter TransactionFilter) bool {
	return filter.IncludeNormalExpense ||
		filter.IncludeNormalIncome ||
		filter.IncludeTransferExpense ||
		filter.IncludeTransferIncome
}

func matchesType(transaction model.Transaction, filter TransactionFilter) bool {
	isTransfer := transaction.DstAccountID != 0 || transaction.XferAmount != ""
	isIncome := transaction.ParsedAmount.MinorUnits() > 0
	if isTransfer && isIncome {
		return filter.IncludeTransferIncome
	}
	if isTransfer {
		return filter.IncludeTransferExpense
	}
	if isIncome {
		return filter.IncludeNormalIncome
	}
	return filter.IncludeNormalExpense
}

func matchesAmountRange(amount money.Amount, minAmount money.Amount, maxAmount money.Amount) bool {
	hasMin := amountFilterSet(minAmount)
	hasMax := amountFilterSet(maxAmount)
	if !hasMin && !hasMax {
		return true
	}
	if hasMin && amount.Scale() != minAmount.Scale() {
		return false
	}
	if hasMax && amount.Scale() != maxAmount.Scale() {
		return false
	}
	if hasMin && compareAmount(amount, minAmount) < 0 {
		return false
	}
	if hasMax && compareAmount(amount, maxAmount) > 0 {
		return false
	}
	return true
}

func compareAmount(left money.Amount, right money.Amount) int {
	if left.MinorUnits() < right.MinorUnits() {
		return -1
	}
	if left.MinorUnits() > right.MinorUnits() {
		return 1
	}
	return 0
}

func intSet(values []int) map[int]bool {
	set := make(map[int]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}

func stringSet(values []string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		if value != "" {
			set[value] = true
		}
	}
	return set
}
