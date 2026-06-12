package report

import (
	"fmt"
	"sort"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

type CategoryBudget struct {
	CategoryID   int
	CategoryName string
	Months       map[int]money.Amount
}

type BudgetUsageRow struct {
	CategoryID   int
	CategoryName string
	Budget       money.Amount
	Actual       money.Amount
	Remaining    money.Amount
}

func CategoryBudgets(categories []model.Category, scale int) (map[int]CategoryBudget, error) {
	budgets := map[int]CategoryBudget{}

	for _, category := range categories {
		categoryBudget := CategoryBudget{
			CategoryID:   category.Key,
			CategoryName: category.Name,
			Months:       map[int]money.Amount{},
		}
		for month, amount := range category.Budgets {
			parsed, err := money.Parse(amount, scale)
			if err != nil {
				return nil, fmt.Errorf("category %d budget month %d: %w", category.Key, month, err)
			}
			categoryBudget.Months[month] = parsed
		}
		budgets[category.Key] = categoryBudget
	}

	return budgets, nil
}

func BudgetUsage(categories []model.Category, actuals map[int]money.Amount, month int, scale int) (map[int]BudgetUsageRow, error) {
	budgets, err := CategoryBudgets(categories, scale)
	if err != nil {
		return nil, err
	}
	rows := map[int]BudgetUsageRow{}

	for categoryID, categoryBudget := range budgets {
		budget := categoryBudget.Months[month]
		actual := actuals[categoryID]
		if actual.MinorUnits() != 0 {
			if actual.Scale() != budget.Scale() {
				return nil, fmt.Errorf("category %d: budget scale %d does not match actual scale %d", categoryID, budget.Scale(), actual.Scale())
			}
		} else {
			actual = money.NewMinorUnits(0, budget.Scale())
		}

		remaining := money.NewMinorUnits(budget.MinorUnits()-actual.MinorUnits(), budget.Scale())
		rows[categoryID] = BudgetUsageRow{
			CategoryID:   categoryID,
			CategoryName: categoryBudget.CategoryName,
			Budget:       budget,
			Actual:       actual,
			Remaining:    remaining,
		}
	}

	return rows, nil
}

func BudgetUsageRows(categories []model.Category, actuals map[int]money.Amount, month int, scale int) ([]BudgetUsageRow, error) {
	usage, err := BudgetUsage(categories, actuals, month, scale)
	if err != nil {
		return nil, err
	}

	return budgetUsageRowsFromMap(usage), nil
}

func budgetUsageRowsFromMap(usage map[int]BudgetUsageRow) []BudgetUsageRow {
	rows := make([]BudgetUsageRow, 0, len(usage))
	for _, row := range usage {
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].CategoryName == rows[j].CategoryName {
			return rows[i].CategoryID < rows[j].CategoryID
		}
		return rows[i].CategoryName < rows[j].CategoryName
	})

	return rows
}

func BudgetUsageRowsInBaseCurrency(book *model.Book, month int) ([]BudgetUsageRow, error) {
	if book == nil {
		return nil, fmt.Errorf("book is nil")
	}
	baseCurrency, ok := currencyByID(book.Currencies, book.BaseCurrencyID)
	if !ok {
		return nil, fmt.Errorf("base currency %d not found", book.BaseCurrencyID)
	}
	actuals, err := CategoryTotalsInBaseCurrency(book)
	if err != nil {
		return nil, err
	}
	return BudgetUsageRows(book.Categories, actuals, month, baseCurrency.FractionDigits)
}

func BudgetUsageRowsInCurrency(book *model.Book, month int, targetCurrencyID int) ([]BudgetUsageRow, error) {
	if book == nil {
		return nil, fmt.Errorf("book is nil")
	}
	targetCurrency, ok := currencyByID(book.Currencies, targetCurrencyID)
	if !ok {
		return nil, fmt.Errorf("target currency %d not found", targetCurrencyID)
	}
	actuals, err := CategoryTotalsInCurrency(book, targetCurrencyID)
	if err != nil {
		return nil, err
	}
	return BudgetUsageRows(book.Categories, actuals, month, targetCurrency.FractionDigits)
}

func BudgetUsageWithRollups(categories []model.Category, actuals map[int]money.Amount, month int, scale int) (map[int]BudgetUsageRow, error) {
	rows, err := BudgetUsage(categories, actuals, month, scale)
	if err != nil {
		return nil, err
	}

	parentIDs := map[int]int{}
	for _, category := range categories {
		parentIDs[category.Key] = category.ParentID
	}

	rolled := map[int]BudgetUsageRow{}
	for categoryID, row := range rows {
		rolled[categoryID] = row
	}

	for _, row := range rows {
		for parentID := parentIDs[row.CategoryID]; parentID != 0; parentID = parentIDs[parentID] {
			parent, ok := rolled[parentID]
			if !ok {
				continue
			}
			budget, err := parent.Budget.Add(row.Budget)
			if err != nil {
				return nil, fmt.Errorf("category %d rollup budget: %w", parentID, err)
			}
			actual, err := parent.Actual.Add(row.Actual)
			if err != nil {
				return nil, fmt.Errorf("category %d rollup actual: %w", parentID, err)
			}
			parent.Budget = budget
			parent.Actual = actual
			parent.Remaining = money.NewMinorUnits(parent.Budget.MinorUnits()-parent.Actual.MinorUnits(), parent.Budget.Scale())
			rolled[parentID] = parent
		}
	}

	return rolled, nil
}

func BudgetUsageRowsWithRollups(categories []model.Category, actuals map[int]money.Amount, month int, scale int) ([]BudgetUsageRow, error) {
	usage, err := BudgetUsageWithRollups(categories, actuals, month, scale)
	if err != nil {
		return nil, err
	}

	return budgetUsageRowsFromMap(usage), nil
}
