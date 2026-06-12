package report

import (
	"path/filepath"
	"testing"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestCategoryTotalsUseSplitsWhenPresent(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := CategoryTotals(book.Transactions)
	if err != nil {
		t.Fatalf("CategoryTotals returned error: %v", err)
	}

	if got := totals[1].String(); got != "-20.00" {
		t.Fatalf("category 1 total = %q, want -20.00", got)
	}
	if got := totals[2].String(); got != "-22.25" {
		t.Fatalf("category 2 total = %q, want -22.25", got)
	}
}

func TestCategoryTotalsUsesMainCategoryWithoutSplits(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	book.Transactions[1].CategoryID = 2

	totals, err := CategoryTotals(book.Transactions)
	if err != nil {
		t.Fatalf("CategoryTotals returned error: %v", err)
	}

	if got := totals[2].String(); got != "77.75" {
		t.Fatalf("category 2 total = %q, want 77.75", got)
	}
}

func TestCategoryTotalsInBaseCurrencyConvertsAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].CategoryID = 1

	totals, err := CategoryTotalsInBaseCurrency(book)
	if err != nil {
		t.Fatalf("CategoryTotalsInBaseCurrency returned error: %v", err)
	}

	if got := totals[1].String(); got != "72.59" {
		t.Fatalf("category 1 base total = %q, want 72.59", got)
	}
}

func TestCategoryTotalsInBaseCurrencyWithFilterConvertsFilteredAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].CategoryID = 1

	totals, err := CategoryTotalsInBaseCurrencyWithFilter(book, TransactionFilter{AccountIDs: []int{1}})
	if err != nil {
		t.Fatalf("CategoryTotalsInBaseCurrencyWithFilter returned error: %v", err)
	}

	if got := totals[1].String(); got != "-20.00" {
		t.Fatalf("filtered category 1 base total = %q, want -20.00", got)
	}
	if got := totals[2].String(); got != "-22.25" {
		t.Fatalf("filtered category 2 base total = %q, want -22.25", got)
	}
}

func TestCategoryTotalsInCurrencyConvertsAccountAmountsToSelectedCurrency(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].CategoryID = 1

	totals, err := CategoryTotalsInCurrency(book, 2)
	if err != nil {
		t.Fatalf("CategoryTotalsInCurrency returned error: %v", err)
	}

	if got := totals[1].String(); got != "78.40" {
		t.Fatalf("category 1 selected-currency total = %q, want 78.40", got)
	}
	if got := totals[2].String(); got != "-24.03" {
		t.Fatalf("category 2 selected-currency total = %q, want -24.03", got)
	}
}

func TestCategoryTotalsInCurrencyWithFilterConvertsFilteredAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].CategoryID = 1

	totals, err := CategoryTotalsInCurrencyWithFilter(book, 2, TransactionFilter{AccountIDs: []int{1}})
	if err != nil {
		t.Fatalf("CategoryTotalsInCurrencyWithFilter returned error: %v", err)
	}

	if got := totals[1].String(); got != "-21.60" {
		t.Fatalf("filtered category 1 selected-currency total = %q, want -21.60", got)
	}
	if got := totals[2].String(); got != "-24.03" {
		t.Fatalf("filtered category 2 selected-currency total = %q, want -24.03", got)
	}
}

func TestCategoryTotalsWithRollupsIncludesChildCategoryTotals(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	direct, err := CategoryTotals(book.Transactions)
	if err != nil {
		t.Fatalf("CategoryTotals returned error: %v", err)
	}
	rolled, err := CategoryTotalsWithRollups(book.Categories, direct)
	if err != nil {
		t.Fatalf("CategoryTotalsWithRollups returned error: %v", err)
	}

	if got := rolled[1].String(); got != "-42.25" {
		t.Fatalf("category 1 rollup total = %q, want -42.25", got)
	}
	if got := rolled[2].String(); got != "-22.25" {
		t.Fatalf("category 2 rollup total = %q, want -22.25", got)
	}
}

func TestCategoryTotalRowsResolveNamesAndSortByAbsoluteAmount(t *testing.T) {
	first, err := money.Parse("-10.00", 2)
	if err != nil {
		t.Fatalf("Parse first returned error: %v", err)
	}
	second, err := money.Parse("-25.00", 2)
	if err != nil {
		t.Fatalf("Parse second returned error: %v", err)
	}
	third, err := money.Parse("3.00", 2)
	if err != nil {
		t.Fatalf("Parse third returned error: %v", err)
	}
	book := &model.Book{
		Categories: []model.Category{
			{Key: 1, Name: "Food"},
			{Key: 2, Name: "Groceries"},
		},
		Transactions: []model.Transaction{
			{CategoryID: 1, ParsedAmount: first},
			{CategoryID: 2, ParsedAmount: second},
			{CategoryID: 99, ParsedAmount: third},
		},
	}

	rows, err := CategoryTotalRows(book)
	if err != nil {
		t.Fatalf("CategoryTotalRows returned error: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3", len(rows))
	}
	if rows[0].CategoryID != 2 || rows[0].CategoryName != "Groceries" || rows[0].Amount.String() != "-25.00" {
		t.Fatalf("first row = %+v, want Groceries -25.00", rows[0])
	}
	if rows[1].CategoryID != 1 || rows[1].CategoryName != "Food" || rows[1].Amount.String() != "-10.00" {
		t.Fatalf("second row = %+v, want Food -10.00", rows[1])
	}
	if rows[2].CategoryID != 99 || rows[2].CategoryName != "99" || rows[2].Amount.String() != "3.00" {
		t.Fatalf("third row = %+v, want fallback category 99", rows[2])
	}
}

func TestCategoryTotalRowsWithRollupsResolveNamesAndSortRows(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := CategoryTotals(book.Transactions)
	if err != nil {
		t.Fatalf("CategoryTotals returned error: %v", err)
	}
	rows, err := CategoryTotalRowsWithRollups(book.Categories, totals)
	if err != nil {
		t.Fatalf("CategoryTotalRowsWithRollups returned error: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("row count = %d, want 2", len(rows))
	}
	if rows[0].CategoryID != 1 || rows[0].CategoryName != "Food" || rows[0].Amount.String() != "-42.25" {
		t.Fatalf("first row = %+v, want Food -42.25", rows[0])
	}
	if rows[1].CategoryID != 2 || rows[1].CategoryName != "Groceries" || rows[1].Amount.String() != "-22.25" {
		t.Fatalf("second row = %+v, want Groceries -22.25", rows[1])
	}
}
