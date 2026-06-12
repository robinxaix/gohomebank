package report

import (
	"path/filepath"
	"testing"

	"github.com/robinxaix/gohomebank/internal/money"
	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestCategoryBudgetsParseMonthlyAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	budgets, err := CategoryBudgets(book.Categories, 2)
	if err != nil {
		t.Fatalf("CategoryBudgets returned error: %v", err)
	}

	if got := budgets[1].Months[0].String(); got != "-250.00" {
		t.Fatalf("category 1 month 0 budget = %q, want -250.00", got)
	}
	if got := budgets[2].Months[0].String(); got != "-120.00" {
		t.Fatalf("category 2 month 0 budget = %q, want -120.00", got)
	}
	if got := budgets[2].Months[1].String(); got != "-100.00" {
		t.Fatalf("category 2 month 1 budget = %q, want -100.00", got)
	}
}

func TestBudgetUsageComparesActualsWithBudgets(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	actuals, err := CategoryTotals(book.Transactions)
	if err != nil {
		t.Fatalf("CategoryTotals returned error: %v", err)
	}

	rows, err := BudgetUsage(book.Categories, actuals, 0, 2)
	if err != nil {
		t.Fatalf("BudgetUsage returned error: %v", err)
	}

	groceries := rows[2]
	if got := groceries.CategoryName; got != "Groceries" {
		t.Fatalf("category 2 name = %q, want Groceries", got)
	}
	if got := groceries.Budget.String(); got != "-120.00" {
		t.Fatalf("category 2 budget = %q, want -120.00", got)
	}
	if got := groceries.Actual.String(); got != "-22.25" {
		t.Fatalf("category 2 actual = %q, want -22.25", got)
	}
	if got := groceries.Remaining.String(); got != "-97.75" {
		t.Fatalf("category 2 remaining = %q, want -97.75", got)
	}
}

func TestBudgetUsageRowsInBaseCurrencyUsesConvertedActuals(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].CategoryID = 2

	rows, err := BudgetUsageRowsInBaseCurrency(book, 0)
	if err != nil {
		t.Fatalf("BudgetUsageRowsInBaseCurrency returned error: %v", err)
	}

	var groceries BudgetUsageRow
	for _, row := range rows {
		if row.CategoryID == 2 {
			groceries = row
			break
		}
	}
	if got := groceries.Actual.String(); got != "70.34" {
		t.Fatalf("groceries base actual = %q, want 70.34", got)
	}
	if got := groceries.Remaining.String(); got != "-190.34" {
		t.Fatalf("groceries base remaining = %q, want -190.34", got)
	}
}

func TestBudgetUsageRowsInCurrencyUsesConvertedActuals(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].CategoryID = 2

	rows, err := BudgetUsageRowsInCurrency(book, 0, 2)
	if err != nil {
		t.Fatalf("BudgetUsageRowsInCurrency returned error: %v", err)
	}

	var groceries BudgetUsageRow
	for _, row := range rows {
		if row.CategoryID == 2 {
			groceries = row
			break
		}
	}
	if got := groceries.Actual.String(); got != "75.97" {
		t.Fatalf("groceries USD actual = %q, want 75.97", got)
	}
	if got := groceries.Remaining.String(); got != "-195.97" {
		t.Fatalf("groceries USD remaining = %q, want -195.97", got)
	}
}

func TestBudgetUsageWithRollupsIncludesChildCategories(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	actuals, err := CategoryTotals(book.Transactions)
	if err != nil {
		t.Fatalf("CategoryTotals returned error: %v", err)
	}

	rows, err := BudgetUsageWithRollups(book.Categories, actuals, 0, 2)
	if err != nil {
		t.Fatalf("BudgetUsageWithRollups returned error: %v", err)
	}

	food := rows[1]
	if got := food.Budget.String(); got != "-370.00" {
		t.Fatalf("food rollup budget = %q, want -370.00", got)
	}
	if got := food.Actual.String(); got != "-42.25" {
		t.Fatalf("food rollup actual = %q, want -42.25", got)
	}
	if got := food.Remaining.String(); got != "-327.75" {
		t.Fatalf("food rollup remaining = %q, want -327.75", got)
	}
}

func TestBudgetUsageRowsWithRollupsSortsRolledRows(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	actuals, err := CategoryTotals(book.Transactions)
	if err != nil {
		t.Fatalf("CategoryTotals returned error: %v", err)
	}

	rows, err := BudgetUsageRowsWithRollups(book.Categories, actuals, 0, 2)
	if err != nil {
		t.Fatalf("BudgetUsageRowsWithRollups returned error: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("row count = %d, want 2", len(rows))
	}
	if rows[0].CategoryName != "Food" || rows[0].Budget.String() != "-370.00" || rows[0].Actual.String() != "-42.25" {
		t.Fatalf("first row = %+v, want Food rollup row", rows[0])
	}
	if rows[1].CategoryName != "Groceries" || rows[1].Budget.String() != "-120.00" || rows[1].Actual.String() != "-22.25" {
		t.Fatalf("second row = %+v, want Groceries direct row", rows[1])
	}
}

func TestBudgetUsageRejectsScaleMismatch(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	actuals := map[int]money.Amount{
		2: money.NewMinorUnits(-22, 0),
	}

	_, err = BudgetUsage(book.Categories, actuals, 0, 2)
	if err == nil {
		t.Fatal("BudgetUsage returned nil error, want scale mismatch")
	}
}

func TestBudgetUsageRowsSortByCategoryName(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	actuals, err := CategoryTotals(book.Transactions)
	if err != nil {
		t.Fatalf("CategoryTotals returned error: %v", err)
	}

	rows, err := BudgetUsageRows(book.Categories, actuals, 0, 2)
	if err != nil {
		t.Fatalf("BudgetUsageRows returned error: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("row count = %d, want 2", len(rows))
	}
	if rows[0].CategoryName != "Food" || rows[0].Budget.String() != "-250.00" || rows[0].Actual.String() != "-20.00" {
		t.Fatalf("first row = %+v, want Food direct budget row", rows[0])
	}
	if rows[1].CategoryName != "Groceries" || rows[1].Budget.String() != "-120.00" || rows[1].Actual.String() != "-22.25" {
		t.Fatalf("second row = %+v, want Groceries budget row", rows[1])
	}
}
