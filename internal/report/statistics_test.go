package report

import (
	"path/filepath"
	"testing"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestPayeeTotalsGroupTransactionsByPayee(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := PayeeTotals(book.Transactions)
	if err != nil {
		t.Fatalf("PayeeTotals returned error: %v", err)
	}

	if got := totals[1].String(); got != "-42.25" {
		t.Fatalf("payee 1 total = %q, want -42.25", got)
	}
	if _, ok := totals[0]; ok {
		t.Fatal("payee 0 total was present, want empty payee skipped")
	}
}

func TestPayeeTotalsAddsMultipleTransactionsForSamePayee(t *testing.T) {
	first, err := money.Parse("-10.00", 2)
	if err != nil {
		t.Fatalf("Parse first returned error: %v", err)
	}
	second, err := money.Parse("-2.50", 2)
	if err != nil {
		t.Fatalf("Parse second returned error: %v", err)
	}
	transactions := []model.Transaction{
		{PayeeID: 7, ParsedAmount: first},
		{PayeeID: 7, ParsedAmount: second},
	}

	totals, err := PayeeTotals(transactions)
	if err != nil {
		t.Fatalf("PayeeTotals returned error: %v", err)
	}

	if got := totals[7].String(); got != "-12.50" {
		t.Fatalf("payee 7 total = %q, want -12.50", got)
	}
}

func TestPayeeTotalsRejectsScaleMismatch(t *testing.T) {
	first, err := money.Parse("-10.00", 2)
	if err != nil {
		t.Fatalf("Parse first returned error: %v", err)
	}
	second := money.NewMinorUnits(-10, 0)
	transactions := []model.Transaction{
		{PayeeID: 7, ParsedAmount: first},
		{PayeeID: 7, ParsedAmount: second},
	}

	_, err = PayeeTotals(transactions)
	if err == nil {
		t.Fatal("PayeeTotals returned nil error, want scale mismatch")
	}
}

func TestPayeeTotalsInBaseCurrencyConvertsAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].PayeeID = 1

	totals, err := PayeeTotalsInBaseCurrency(book)
	if err != nil {
		t.Fatalf("PayeeTotalsInBaseCurrency returned error: %v", err)
	}

	if got := totals[1].String(); got != "50.34" {
		t.Fatalf("payee 1 base total = %q, want 50.34", got)
	}
}

func TestPayeeTotalsInBaseCurrencyWithFilterConvertsFilteredAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].PayeeID = 1

	totals, err := PayeeTotalsInBaseCurrencyWithFilter(book, TransactionFilter{AccountIDs: []int{1}})
	if err != nil {
		t.Fatalf("PayeeTotalsInBaseCurrencyWithFilter returned error: %v", err)
	}

	if got := totals[1].String(); got != "-42.25" {
		t.Fatalf("filtered payee 1 base total = %q, want -42.25", got)
	}
}

func TestPayeeTotalsInCurrencyConvertsAccountAmountsToSelectedCurrency(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].PayeeID = 1

	totals, err := PayeeTotalsInCurrency(book, 2)
	if err != nil {
		t.Fatalf("PayeeTotalsInCurrency returned error: %v", err)
	}

	if got := totals[1].String(); got != "54.37" {
		t.Fatalf("payee 1 selected-currency total = %q, want 54.37", got)
	}
}

func TestPayeeTotalsInCurrencyWithFilterConvertsFilteredAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].PayeeID = 1

	totals, err := PayeeTotalsInCurrencyWithFilter(book, 2, TransactionFilter{AccountIDs: []int{1}})
	if err != nil {
		t.Fatalf("PayeeTotalsInCurrencyWithFilter returned error: %v", err)
	}

	if got := totals[1].String(); got != "-45.63" {
		t.Fatalf("filtered payee 1 selected-currency total = %q, want -45.63", got)
	}
}

func TestTagTotalsGroupTransactionsByTag(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := TagTotals(book.Transactions)
	if err != nil {
		t.Fatalf("TagTotals returned error: %v", err)
	}

	if got := totals["errands"].String(); got != "-42.25" {
		t.Fatalf("errands total = %q, want -42.25", got)
	}
}

func TestTagTotalsCountsTransactionsInEachTag(t *testing.T) {
	amount, err := money.Parse("-10.00", 2)
	if err != nil {
		t.Fatalf("Parse amount returned error: %v", err)
	}
	transactions := []model.Transaction{
		{Tags: "food errands", ParsedAmount: amount},
	}

	totals, err := TagTotals(transactions)
	if err != nil {
		t.Fatalf("TagTotals returned error: %v", err)
	}

	if got := totals["food"].String(); got != "-10.00" {
		t.Fatalf("food total = %q, want -10.00", got)
	}
	if got := totals["errands"].String(); got != "-10.00" {
		t.Fatalf("errands total = %q, want -10.00", got)
	}
}

func TestTagTotalsRejectsScaleMismatch(t *testing.T) {
	first, err := money.Parse("-10.00", 2)
	if err != nil {
		t.Fatalf("Parse first returned error: %v", err)
	}
	second := money.NewMinorUnits(-10, 0)
	transactions := []model.Transaction{
		{Tags: "errands", ParsedAmount: first},
		{Tags: "errands", ParsedAmount: second},
	}

	_, err = TagTotals(transactions)
	if err == nil {
		t.Fatal("TagTotals returned nil error, want scale mismatch")
	}
}

func TestTagTotalsInBaseCurrencyConvertsAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].Tags = "errands"

	totals, err := TagTotalsInBaseCurrency(book)
	if err != nil {
		t.Fatalf("TagTotalsInBaseCurrency returned error: %v", err)
	}

	if got := totals["errands"].String(); got != "50.34" {
		t.Fatalf("errands base total = %q, want 50.34", got)
	}
}

func TestTagTotalsInBaseCurrencyWithFilterConvertsFilteredAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].Tags = "errands"

	totals, err := TagTotalsInBaseCurrencyWithFilter(book, TransactionFilter{AccountIDs: []int{1}})
	if err != nil {
		t.Fatalf("TagTotalsInBaseCurrencyWithFilter returned error: %v", err)
	}

	if got := totals["errands"].String(); got != "-42.25" {
		t.Fatalf("filtered errands base total = %q, want -42.25", got)
	}
}

func TestTagTotalsInCurrencyConvertsAccountAmountsToSelectedCurrency(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].Tags = "errands"

	totals, err := TagTotalsInCurrency(book, 2)
	if err != nil {
		t.Fatalf("TagTotalsInCurrency returned error: %v", err)
	}

	if got := totals["errands"].String(); got != "54.37" {
		t.Fatalf("errands selected-currency total = %q, want 54.37", got)
	}
}

func TestTagTotalsInCurrencyWithFilterConvertsFilteredAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].Tags = "errands"

	totals, err := TagTotalsInCurrencyWithFilter(book, 2, TransactionFilter{AccountIDs: []int{1}})
	if err != nil {
		t.Fatalf("TagTotalsInCurrencyWithFilter returned error: %v", err)
	}

	if got := totals["errands"].String(); got != "-45.63" {
		t.Fatalf("filtered errands selected-currency total = %q, want -45.63", got)
	}
}

func TestIncomeExpenseTotalsSplitsPositiveAndNegativeAmounts(t *testing.T) {
	income, err := money.Parse("100.00", 2)
	if err != nil {
		t.Fatalf("Parse income returned error: %v", err)
	}
	expense, err := money.Parse("-42.25", 2)
	if err != nil {
		t.Fatalf("Parse expense returned error: %v", err)
	}
	zero, err := money.Parse("0.00", 2)
	if err != nil {
		t.Fatalf("Parse zero returned error: %v", err)
	}
	transactions := []model.Transaction{
		{ParsedAmount: income},
		{ParsedAmount: expense},
		{ParsedAmount: zero},
	}

	totals, err := IncomeExpenseTotals(transactions)
	if err != nil {
		t.Fatalf("IncomeExpenseTotals returned error: %v", err)
	}

	if got := totals.Income.String(); got != "100.00" {
		t.Fatalf("Income = %q, want 100.00", got)
	}
	if got := totals.Expense.String(); got != "-42.25" {
		t.Fatalf("Expense = %q, want -42.25", got)
	}
	if got := totals.Net.String(); got != "57.75" {
		t.Fatalf("Net = %q, want 57.75", got)
	}
}

func TestIncomeExpenseTotalsRejectsScaleMismatch(t *testing.T) {
	income, err := money.Parse("100.00", 2)
	if err != nil {
		t.Fatalf("Parse income returned error: %v", err)
	}
	jpy := money.NewMinorUnits(-100, 0)
	transactions := []model.Transaction{
		{ParsedAmount: income},
		{ParsedAmount: jpy},
	}

	_, err = IncomeExpenseTotals(transactions)
	if err == nil {
		t.Fatal("IncomeExpenseTotals returned nil error, want scale mismatch")
	}
}

func TestIncomeExpenseTotalsInBaseCurrencyConvertsAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := IncomeExpenseTotalsInBaseCurrency(book)
	if err != nil {
		t.Fatalf("IncomeExpenseTotalsInBaseCurrency returned error: %v", err)
	}

	if got := totals.Income.String(); got != "100.49" {
		t.Fatalf("base Income = %q, want 100.49", got)
	}
	if got := totals.Expense.String(); got != "-52.75" {
		t.Fatalf("base Expense = %q, want -52.75", got)
	}
	if got := totals.Net.String(); got != "47.74" {
		t.Fatalf("base Net = %q, want 47.74", got)
	}
}

func TestIncomeExpenseTotalsInBaseCurrencyWithFilterConvertsFilteredAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := IncomeExpenseTotalsInBaseCurrencyWithFilter(book, TransactionFilter{AccountIDs: []int{1}})
	if err != nil {
		t.Fatalf("IncomeExpenseTotalsInBaseCurrencyWithFilter returned error: %v", err)
	}

	if got := totals.Income.String(); got != "0.00" {
		t.Fatalf("filtered base Income = %q, want 0.00", got)
	}
	if got := totals.Expense.String(); got != "-52.75" {
		t.Fatalf("filtered base Expense = %q, want -52.75", got)
	}
	if got := totals.Net.String(); got != "-52.75" {
		t.Fatalf("filtered base Net = %q, want -52.75", got)
	}
}

func TestIncomeExpenseTotalsInCurrencyConvertsAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := IncomeExpenseTotalsInCurrency(book, 2)
	if err != nil {
		t.Fatalf("IncomeExpenseTotalsInCurrency returned error: %v", err)
	}

	if got := totals.Income.String(); got != "108.53" {
		t.Fatalf("selected-currency Income = %q, want 108.53", got)
	}
	if got := totals.Expense.String(); got != "-56.97" {
		t.Fatalf("selected-currency Expense = %q, want -56.97", got)
	}
	if got := totals.Net.String(); got != "51.56" {
		t.Fatalf("selected-currency Net = %q, want 51.56", got)
	}
}

func TestIncomeExpenseTotalsInCurrencyWithFilterConvertsFilteredAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := IncomeExpenseTotalsInCurrencyWithFilter(book, 2, TransactionFilter{AccountIDs: []int{1}})
	if err != nil {
		t.Fatalf("IncomeExpenseTotalsInCurrencyWithFilter returned error: %v", err)
	}

	if got := totals.Income.String(); got != "0.00" {
		t.Fatalf("filtered selected-currency Income = %q, want 0.00", got)
	}
	if got := totals.Expense.String(); got != "-56.97" {
		t.Fatalf("filtered selected-currency Expense = %q, want -56.97", got)
	}
	if got := totals.Net.String(); got != "-56.97" {
		t.Fatalf("filtered selected-currency Net = %q, want -56.97", got)
	}
}

func TestPayeeStatisticsRowsResolveNamesAndSortByAbsoluteAmount(t *testing.T) {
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
		Payees: []model.Payee{
			{Key: 1, Name: "Local Store"},
			{Key: 2, Name: "Employer"},
		},
		Transactions: []model.Transaction{
			{PayeeID: 1, ParsedAmount: first},
			{PayeeID: 2, ParsedAmount: second},
			{PayeeID: 99, ParsedAmount: third},
		},
	}

	rows, err := PayeeStatisticsRows(book)
	if err != nil {
		t.Fatalf("PayeeStatisticsRows returned error: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3", len(rows))
	}
	if rows[0].PayeeID != 2 || rows[0].PayeeName != "Employer" || rows[0].Amount.String() != "-25.00" {
		t.Fatalf("first row = %+v, want Employer -25.00", rows[0])
	}
	if rows[1].PayeeID != 1 || rows[1].PayeeName != "Local Store" || rows[1].Amount.String() != "-10.00" {
		t.Fatalf("second row = %+v, want Local Store -10.00", rows[1])
	}
	if rows[2].PayeeID != 99 || rows[2].PayeeName != "99" || rows[2].Amount.String() != "3.00" {
		t.Fatalf("third row = %+v, want fallback payee 99", rows[2])
	}
}

func TestPayeeIncomeExpenseRowsSplitIncomeExpenseAndSortByNet(t *testing.T) {
	income, err := money.Parse("100.00", 2)
	if err != nil {
		t.Fatalf("Parse income returned error: %v", err)
	}
	expense, err := money.Parse("-42.25", 2)
	if err != nil {
		t.Fatalf("Parse expense returned error: %v", err)
	}
	other, err := money.Parse("-200.00", 2)
	if err != nil {
		t.Fatalf("Parse other returned error: %v", err)
	}
	book := &model.Book{
		Payees: []model.Payee{
			{Key: 1, Name: "Local Store"},
			{Key: 2, Name: "Other Payee"},
		},
		Transactions: []model.Transaction{
			{PayeeID: 1, ParsedAmount: income},
			{PayeeID: 1, ParsedAmount: expense},
			{PayeeID: 2, ParsedAmount: other},
		},
	}

	rows, err := PayeeIncomeExpenseRows(book)
	if err != nil {
		t.Fatalf("PayeeIncomeExpenseRows returned error: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("row count = %d, want 2", len(rows))
	}
	if rows[0].PayeeName != "Other Payee" || rows[0].Income.String() != "0.00" || rows[0].Expense.String() != "-200.00" || rows[0].Net.String() != "-200.00" {
		t.Fatalf("first row = %+v, want Other Payee 0.00 -200.00 -200.00", rows[0])
	}
	if rows[1].PayeeName != "Local Store" || rows[1].Income.String() != "100.00" || rows[1].Expense.String() != "-42.25" || rows[1].Net.String() != "57.75" {
		t.Fatalf("second row = %+v, want Local Store 100.00 -42.25 57.75", rows[1])
	}
}

func TestPayeeIncomeExpenseRowsInBaseCurrencyConvertsAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].PayeeID = 1

	rows, err := PayeeIncomeExpenseRowsInBaseCurrency(book, TransactionFilter{})
	if err != nil {
		t.Fatalf("PayeeIncomeExpenseRowsInBaseCurrency returned error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	if rows[0].PayeeName != "Local Store" || rows[0].Income.String() != "92.59" || rows[0].Expense.String() != "-42.25" || rows[0].Net.String() != "50.34" {
		t.Fatalf("row = %+v, want Local Store 92.59 -42.25 50.34", rows[0])
	}
}

func TestPayeeIncomeExpenseRowsInCurrencyConvertsAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].PayeeID = 1

	rows, err := PayeeIncomeExpenseRowsInCurrency(book, 2, TransactionFilter{})
	if err != nil {
		t.Fatalf("PayeeIncomeExpenseRowsInCurrency returned error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	if rows[0].PayeeName != "Local Store" || rows[0].Income.String() != "100.00" || rows[0].Expense.String() != "-45.63" || rows[0].Net.String() != "54.37" {
		t.Fatalf("row = %+v, want Local Store 99.99 -45.63 54.37", rows[0])
	}
}

func TestTagStatisticsRowsSortByAbsoluteAmountThenName(t *testing.T) {
	large, err := money.Parse("-25.00", 2)
	if err != nil {
		t.Fatalf("Parse large returned error: %v", err)
	}
	smallA, err := money.Parse("-3.00", 2)
	if err != nil {
		t.Fatalf("Parse smallA returned error: %v", err)
	}
	smallB, err := money.Parse("3.00", 2)
	if err != nil {
		t.Fatalf("Parse smallB returned error: %v", err)
	}
	transactions := []model.Transaction{
		{Tags: "zeta", ParsedAmount: smallA},
		{Tags: "food errands", ParsedAmount: large},
		{Tags: "alpha", ParsedAmount: smallB},
	}

	rows, err := TagStatisticsRows(transactions)
	if err != nil {
		t.Fatalf("TagStatisticsRows returned error: %v", err)
	}

	if len(rows) != 4 {
		t.Fatalf("row count = %d, want 4", len(rows))
	}
	if rows[0].Tag != "errands" || rows[0].Amount.String() != "-25.00" {
		t.Fatalf("first row = %+v, want errands -25.00", rows[0])
	}
	if rows[1].Tag != "food" || rows[1].Amount.String() != "-25.00" {
		t.Fatalf("second row = %+v, want food -25.00", rows[1])
	}
	if rows[2].Tag != "alpha" || rows[2].Amount.String() != "3.00" {
		t.Fatalf("third row = %+v, want alpha 3.00", rows[2])
	}
	if rows[3].Tag != "zeta" || rows[3].Amount.String() != "-3.00" {
		t.Fatalf("fourth row = %+v, want zeta -3.00", rows[3])
	}
}

func TestTagIncomeExpenseRowsSplitIncomeExpenseAndCountEachTag(t *testing.T) {
	income, err := money.Parse("100.00", 2)
	if err != nil {
		t.Fatalf("Parse income returned error: %v", err)
	}
	expense, err := money.Parse("-42.25", 2)
	if err != nil {
		t.Fatalf("Parse expense returned error: %v", err)
	}
	other, err := money.Parse("-200.00", 2)
	if err != nil {
		t.Fatalf("Parse other returned error: %v", err)
	}
	transactions := []model.Transaction{
		{Tags: "errands food", ParsedAmount: income},
		{Tags: "errands", ParsedAmount: expense},
		{Tags: "travel", ParsedAmount: other},
	}

	rows, err := TagIncomeExpenseRows(transactions)
	if err != nil {
		t.Fatalf("TagIncomeExpenseRows returned error: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3", len(rows))
	}
	if rows[0].Tag != "travel" || rows[0].Income.String() != "0.00" || rows[0].Expense.String() != "-200.00" || rows[0].Net.String() != "-200.00" {
		t.Fatalf("first row = %+v, want travel 0.00 -200.00 -200.00", rows[0])
	}
	if rows[1].Tag != "food" || rows[1].Income.String() != "100.00" || rows[1].Expense.String() != "0.00" || rows[1].Net.String() != "100.00" {
		t.Fatalf("second row = %+v, want food 100.00 0.00 100.00", rows[1])
	}
	if rows[2].Tag != "errands" || rows[2].Income.String() != "100.00" || rows[2].Expense.String() != "-42.25" || rows[2].Net.String() != "57.75" {
		t.Fatalf("third row = %+v, want errands 100.00 -42.25 57.75", rows[2])
	}
}

func TestTagIncomeExpenseRowsInBaseCurrencyConvertsAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].Tags = "errands"

	rows, err := TagIncomeExpenseRowsInBaseCurrency(book, TransactionFilter{})
	if err != nil {
		t.Fatalf("TagIncomeExpenseRowsInBaseCurrency returned error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	if rows[0].Tag != "errands" || rows[0].Income.String() != "92.59" || rows[0].Expense.String() != "-42.25" || rows[0].Net.String() != "50.34" {
		t.Fatalf("row = %+v, want errands 92.59 -42.25 50.34", rows[0])
	}
}

func TestTagIncomeExpenseRowsInCurrencyConvertsAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[1].Tags = "errands"

	rows, err := TagIncomeExpenseRowsInCurrency(book, 2, TransactionFilter{})
	if err != nil {
		t.Fatalf("TagIncomeExpenseRowsInCurrency returned error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	if rows[0].Tag != "errands" || rows[0].Income.String() != "100.00" || rows[0].Expense.String() != "-45.63" || rows[0].Net.String() != "54.37" {
		t.Fatalf("row = %+v, want errands 99.99 -45.63 54.37", rows[0])
	}
}
