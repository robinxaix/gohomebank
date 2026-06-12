package report

import (
	"fmt"
	"sort"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

func CategoryTotals(transactions []model.Transaction) (map[int]money.Amount, error) {
	totals := map[int]money.Amount{}

	for _, transaction := range transactions {
		if len(transaction.Splits) > 0 {
			for _, split := range transaction.Splits {
				if split.CategoryID == 0 {
					continue
				}
				next, err := addCategoryTotal(totals, split.CategoryID, split.ParsedAmount)
				if err != nil {
					return nil, fmt.Errorf("split category %d: %w", split.CategoryID, err)
				}
				totals[split.CategoryID] = next
			}
			continue
		}

		if transaction.CategoryID == 0 {
			continue
		}
		next, err := addCategoryTotal(totals, transaction.CategoryID, transaction.ParsedAmount)
		if err != nil {
			return nil, fmt.Errorf("transaction category %d: %w", transaction.CategoryID, err)
		}
		totals[transaction.CategoryID] = next
	}

	return totals, nil
}

func CategoryTotalsInBaseCurrency(book *model.Book) (map[int]money.Amount, error) {
	return CategoryTotalsInBaseCurrencyWithFilter(book, TransactionFilter{})
}

func CategoryTotalsInBaseCurrencyWithFilter(book *model.Book, filter TransactionFilter) (map[int]money.Amount, error) {
	return CategoryTotalsInCurrencyWithFilter(book, book.BaseCurrencyID, filter)
}

func CategoryTotalsInCurrency(book *model.Book, targetCurrencyID int) (map[int]money.Amount, error) {
	return CategoryTotalsInCurrencyWithFilter(book, targetCurrencyID, TransactionFilter{})
}

func CategoryTotalsInCurrencyWithFilter(book *model.Book, targetCurrencyID int, filter TransactionFilter) (map[int]money.Amount, error) {
	totals := map[int]money.Amount{}
	if book == nil {
		return totals, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		if len(transaction.Splits) > 0 {
			for _, split := range transaction.Splits {
				if split.CategoryID == 0 {
					continue
				}
				amount, err := AmountToCurrency(book, split.ParsedAmount, accountCurrencyIDs[transaction.AccountID], targetCurrencyID)
				if err != nil {
					return nil, fmt.Errorf("split category %d: %w", split.CategoryID, err)
				}
				next, err := addCategoryTotal(totals, split.CategoryID, amount)
				if err != nil {
					return nil, fmt.Errorf("split category %d: %w", split.CategoryID, err)
				}
				totals[split.CategoryID] = next
			}
			continue
		}

		if transaction.CategoryID == 0 {
			continue
		}
		amount, err := AmountToCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID], targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("transaction category %d: %w", transaction.CategoryID, err)
		}
		next, err := addCategoryTotal(totals, transaction.CategoryID, amount)
		if err != nil {
			return nil, fmt.Errorf("transaction category %d: %w", transaction.CategoryID, err)
		}
		totals[transaction.CategoryID] = next
	}

	return totals, nil
}

type CategoryTotalRow struct {
	CategoryID   int
	CategoryName string
	Amount       money.Amount
}

func CategoryTotalRows(book *model.Book) ([]CategoryTotalRow, error) {
	totals, err := CategoryTotals(book.Transactions)
	if err != nil {
		return nil, err
	}
	return CategoryTotalRowsFromTotals(book.Categories, totals), nil
}

func CategoryTotalRowsFromTotals(categories []model.Category, totals map[int]money.Amount) []CategoryTotalRow {
	names := map[int]string{}
	for _, category := range categories {
		names[category.Key] = category.Name
	}

	rows := make([]CategoryTotalRow, 0, len(totals))
	for categoryID, amount := range totals {
		name := names[categoryID]
		if name == "" {
			name = fmt.Sprintf("%d", categoryID)
		}
		rows = append(rows, CategoryTotalRow{
			CategoryID:   categoryID,
			CategoryName: name,
			Amount:       amount,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		left := absInt64(rows[i].Amount.MinorUnits())
		right := absInt64(rows[j].Amount.MinorUnits())
		if left == right {
			return rows[i].CategoryName < rows[j].CategoryName
		}
		return left > right
	})

	return rows
}

func CategoryTotalsWithRollups(categories []model.Category, totals map[int]money.Amount) (map[int]money.Amount, error) {
	parentIDs := map[int]int{}
	for _, category := range categories {
		parentIDs[category.Key] = category.ParentID
	}

	rolled := map[int]money.Amount{}
	for categoryID, amount := range totals {
		rolled[categoryID] = amount
	}

	for categoryID, amount := range totals {
		for parentID := parentIDs[categoryID]; parentID != 0; parentID = parentIDs[parentID] {
			next, err := addCategoryTotal(rolled, parentID, amount)
			if err != nil {
				return nil, fmt.Errorf("category %d rollup: %w", parentID, err)
			}
			rolled[parentID] = next
		}
	}

	return rolled, nil
}

func CategoryTotalRowsWithRollups(categories []model.Category, totals map[int]money.Amount) ([]CategoryTotalRow, error) {
	rolled, err := CategoryTotalsWithRollups(categories, totals)
	if err != nil {
		return nil, err
	}
	return CategoryTotalRowsFromTotals(categories, rolled), nil
}

func addCategoryTotal(totals map[int]money.Amount, categoryID int, amount money.Amount) (money.Amount, error) {
	current, ok := totals[categoryID]
	if !ok {
		return amount, nil
	}
	return current.Add(amount)
}
