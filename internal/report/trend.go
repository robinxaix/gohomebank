package report

import (
	"fmt"
	"sort"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

// IncomeExpenseCell holds separate income and expense values for a single cell.
type IncomeExpenseCell struct {
	Income  money.Amount
	Expense money.Amount
}

// Net returns the net value (income + expense).
func (c IncomeExpenseCell) Net() money.Amount {
	net, _ := c.Income.Add(c.Expense)
	return net
}

// TrendTable represents a 2D data table for trend reports.
// Rows represent categories and columns represent time periods (months/years).
type TrendTable struct {
	RowLabels         []string
	ColumnLabels      []string
	Data              [][]money.Amount // Net data (if not showing income/expense splits)
	IncomeData        [][]money.Amount // Income split data
	ExpenseData       [][]money.Amount // Expense split data
	HasSplitData      bool             // Whether income and expense are split
	TotalRow          []money.Amount
	IncomeTotalRow    []money.Amount
	ExpenseTotalRow   []money.Amount
	TotalColumn       []money.Amount
	IncomeTotalCol    []money.Amount
	ExpenseTotalCol   []money.Amount
	GrandTotal        money.Amount
	IncomeGrandTotal  money.Amount
	ExpenseGrandTotal money.Amount
}

// TrendReportOptions controls how the trend report is generated.
type TrendReportOptions struct {
	IncludeIncome      bool
	IncludeExpense     bool
	ShowCumulative     bool
	ShowBalance        bool
	CategoryRollups    bool
	SplitIncomeExpense bool // Show separate income and expense columns for each period
}

// CategoryTrendByMonth generates a trend report showing category totals by month.
func CategoryTrendByMonth(book *model.Book, months []int, options TrendReportOptions) (*TrendTable, error) {
	if book == nil {
		return nil, fmt.Errorf("book is nil")
	}

	categories := book.Categories
	if options.CategoryRollups {
		categories = categoriesWithRollups(book.Categories)
	}

	table := &TrendTable{
		RowLabels:    make([]string, 0, len(categories)),
		ColumnLabels: make([]string, 0, len(months)),
		HasSplitData: options.SplitIncomeExpense,
	}

	for _, month := range months {
		year, m := julianMonth(month)
		if options.SplitIncomeExpense {
			table.ColumnLabels = append(table.ColumnLabels, fmt.Sprintf("%d-%02d Inc", year, m))
			table.ColumnLabels = append(table.ColumnLabels, fmt.Sprintf("%d-%02d Exp", year, m))
		} else {
			table.ColumnLabels = append(table.ColumnLabels, fmt.Sprintf("%d-%02d", year, m))
		}
	}

	for _, cat := range categories {
		var row []money.Amount
		var incomeRow []money.Amount
		var expenseRow []money.Amount

		if options.SplitIncomeExpense {
			row = make([]money.Amount, 0, len(months)*2)
			incomeRow = make([]money.Amount, 0, len(months))
			expenseRow = make([]money.Amount, 0, len(months))
		} else {
			row = make([]money.Amount, len(months))
		}

		for i, month := range months {
			totals, err := categoryTotalsForMonth(book, cat.Key, month)
			if err != nil {
				return nil, err
			}

			if options.SplitIncomeExpense {
				incomeRow = append(incomeRow, totals.Income)
				expenseRow = append(expenseRow, totals.Expense)
				row = append(row, totals.Income)
				row = append(row, totals.Expense)
			} else {
				var total money.Amount
				if options.IncludeIncome && totals.Income.MinorUnits() > 0 {
					total = totals.Income
				}
				if options.IncludeExpense && totals.Expense.MinorUnits() < 0 {
					total, _ = total.Add(totals.Expense)
				}
				row[i] = total
			}
		}

		if options.SplitIncomeExpense {
			table.IncomeData = append(table.IncomeData, incomeRow)
			table.ExpenseData = append(table.ExpenseData, expenseRow)
		}
		table.Data = append(table.Data, row)
		table.RowLabels = append(table.RowLabels, cat.Name)
	}

	table.calculateTotals()

	if options.ShowCumulative {
		table.makeCumulative()
	}

	return table, nil
}

// categoryTotalsForMonth returns income and expense totals for a category in a specific month.
func categoryTotalsForMonth(book *model.Book, categoryID int, monthStart int) (struct {
	Income  money.Amount
	Expense money.Amount
}, error) {
	result := struct {
		Income  money.Amount
		Expense money.Amount
	}{}

	monthEnd := monthStart + 31

	filter := TransactionFilter{
		CategoryIDs: []int{categoryID},
		MinDate:     monthStart,
		MaxDate:     monthEnd,
	}

	transactions := FilterTransactions(book.Transactions, filter)

	for _, txn := range transactions {
		amount := txn.ParsedAmount
		if amount.MinorUnits() > 0 {
			var err error
			result.Income, err = result.Income.Add(amount)
			if err != nil {
				return result, err
			}
		} else {
			var err error
			result.Expense, err = result.Expense.Add(amount)
			if err != nil {
				return result, err
			}
		}
	}

	return result, nil
}

// categoriesWithRollups returns categories with parent rollups included.
func categoriesWithRollups(categories []model.Category) []model.Category {
	parentMap := make(map[int]*model.Category)
	for i := range categories {
		if categories[i].ParentID == 0 {
			parentMap[categories[i].Key] = &categories[i]
		}
	}

	result := make([]model.Category, len(categories))
	copy(result, categories)

	for _, cat := range categories {
		if cat.ParentID != 0 {
			parent, ok := parentMap[cat.ParentID]
			if ok {
				parentCopy := *parent
				parentCopy.Key = -parent.Key
				parentCopy.Name = parent.Name + " (Total)"
				result = append(result, parentCopy)
			}
		}
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Key < 0 && result[j].Key > 0 {
			return true
		}
		if result[i].Key > 0 && result[j].Key < 0 {
			return false
		}
		return result[i].Name < result[j].Name
	})

	return result
}

// julianMonth extracts year and month from a Julian date (approximation).
func julianMonth(jd int) (year, month int) {
	days := jd - 730485
	year = 2000 + days/365
	dayOfYear := days % 365
	month = dayOfYear/30 + 1
	if month > 12 {
		month = 12
	}
	return
}

// calculateTotals computes row and column totals.
func (t *TrendTable) calculateTotals() {
	t.TotalRow = make([]money.Amount, len(t.ColumnLabels))
	t.TotalColumn = make([]money.Amount, len(t.RowLabels))
	t.GrandTotal = money.NewMinorUnits(0, 2)

	if t.HasSplitData {
		t.IncomeTotalRow = make([]money.Amount, len(t.IncomeData[0]))
		t.ExpenseTotalRow = make([]money.Amount, len(t.ExpenseData[0]))
		t.IncomeTotalCol = make([]money.Amount, len(t.RowLabels))
		t.ExpenseTotalCol = make([]money.Amount, len(t.RowLabels))
		t.IncomeGrandTotal = money.NewMinorUnits(0, 2)
		t.ExpenseGrandTotal = money.NewMinorUnits(0, 2)

		// Calculate income data totals
		for i, row := range t.IncomeData {
			rowTotal := money.NewMinorUnits(0, 2)
			for j, cell := range row {
				var err error
				t.IncomeTotalRow[j], err = t.IncomeTotalRow[j].Add(cell)
				if err != nil {
					continue
				}
				rowTotal, err = rowTotal.Add(cell)
				if err != nil {
					continue
				}
			}
			t.IncomeTotalCol[i] = rowTotal
			t.IncomeGrandTotal, _ = t.IncomeGrandTotal.Add(rowTotal)
		}

		// Calculate expense data totals
		for i, row := range t.ExpenseData {
			rowTotal := money.NewMinorUnits(0, 2)
			for j, cell := range row {
				var err error
				t.ExpenseTotalRow[j], err = t.ExpenseTotalRow[j].Add(cell)
				if err != nil {
					continue
				}
				rowTotal, err = rowTotal.Add(cell)
				if err != nil {
					continue
				}
			}
			t.ExpenseTotalCol[i] = rowTotal
			t.ExpenseGrandTotal, _ = t.ExpenseGrandTotal.Add(rowTotal)
		}

		// Merge into main data (data has both income and expense)
		for i, row := range t.Data {
			rowTotal := money.NewMinorUnits(0, 2)
			for j, cell := range row {
				var err error
				t.TotalRow[j], err = t.TotalRow[j].Add(cell)
				if err != nil {
					continue
				}
				rowTotal, err = rowTotal.Add(cell)
				if err != nil {
					continue
				}
			}
			t.TotalColumn[i] = rowTotal
			t.GrandTotal, _ = t.GrandTotal.Add(rowTotal)
		}
	} else {
		for i, row := range t.Data {
			rowTotal := money.NewMinorUnits(0, 2)
			for j, cell := range row {
				var err error
				t.TotalRow[j], err = t.TotalRow[j].Add(cell)
				if err != nil {
					continue
				}
				rowTotal, err = rowTotal.Add(cell)
				if err != nil {
					continue
				}
			}
			t.TotalColumn[i] = rowTotal
			t.GrandTotal, _ = t.GrandTotal.Add(rowTotal)
		}
	}
}

// makeCumulative converts the table to cumulative values.
func (t *TrendTable) makeCumulative() {
	if t.HasSplitData {
		// Handle split data: accumulate income and expense separately
		for i := 1; i < len(t.IncomeData[0]); i++ {
			for j := range t.IncomeData {
				var err error
				t.IncomeData[j][i], err = t.IncomeData[j][i].Add(t.IncomeData[j][i-1])
				if err != nil {
					continue
				}
			}
			for j := range t.ExpenseData {
				var err error
				t.ExpenseData[j][i], err = t.ExpenseData[j][i].Add(t.ExpenseData[j][i-1])
				if err != nil {
					continue
				}
			}
		}

		// Update cumulative totals for income
		for i := 1; i < len(t.IncomeTotalRow); i++ {
			var err error
			t.IncomeTotalRow[i], err = t.IncomeTotalRow[i].Add(t.IncomeTotalRow[i-1])
			if err != nil {
				continue
			}
		}

		// Update cumulative totals for expense
		for i := 1; i < len(t.ExpenseTotalRow); i++ {
			var err error
			t.ExpenseTotalRow[i], err = t.ExpenseTotalRow[i].Add(t.ExpenseTotalRow[i-1])
			if err != nil {
				continue
			}
		}

		// Reconstruct main Data from income and expense
		t.Data = make([][]money.Amount, len(t.IncomeData))
		for j := range t.IncomeData {
			t.Data[j] = make([]money.Amount, 0, len(t.IncomeData[j])*2)
			for i := range t.IncomeData[j] {
				t.Data[j] = append(t.Data[j], t.IncomeData[j][i])
				t.Data[j] = append(t.Data[j], t.ExpenseData[j][i])
			}
		}

		// Reconstruct total row
		t.TotalRow = make([]money.Amount, 0, len(t.IncomeTotalRow)*2)
		for i := range t.IncomeTotalRow {
			t.TotalRow = append(t.TotalRow, t.IncomeTotalRow[i])
			t.TotalRow = append(t.TotalRow, t.ExpenseTotalRow[i])
		}
	} else {
		// Regular cumulative calculation
		for i := 1; i < len(t.ColumnLabels); i++ {
			for j := range t.Data {
				var err error
				t.Data[j][i], err = t.Data[j][i].Add(t.Data[j][i-1])
				if err != nil {
					continue
				}
			}
		}

		for i := 1; i < len(t.ColumnLabels); i++ {
			var err error
			t.TotalRow[i], err = t.TotalRow[i].Add(t.TotalRow[i-1])
			if err != nil {
				continue
			}
		}
	}
}

// AccountTrendByMonth generates a trend report showing account balances by month.
func AccountTrendByMonth(book *model.Book, months []int) (*TrendTable, error) {
	if book == nil {
		return nil, fmt.Errorf("book is nil")
	}

	table := &TrendTable{
		RowLabels:    make([]string, 0, len(book.Accounts)),
		ColumnLabels: make([]string, 0, len(months)),
		Data:         make([][]money.Amount, 0, len(book.Accounts)),
	}

	for _, month := range months {
		year, m := julianMonth(month)
		table.ColumnLabels = append(table.ColumnLabels, fmt.Sprintf("%d-%02d", year, m))
	}

	for _, acc := range book.Accounts {
		row := make([]money.Amount, len(months))
		for i, month := range months {
			balances, err := AccountBalancesWithFilter(book, TransactionFilter{
				AccountIDs: []int{acc.Key},
				MaxDate:    month + 31,
			})
			if err != nil {
				return nil, err
			}
			row[i] = balances[acc.Key]
		}
		table.Data = append(table.Data, row)
		table.RowLabels = append(table.RowLabels, acc.Name)
	}

	table.calculateTotals()

	return table, nil
}

// FormatCSV returns the table as CSV text.
func (t *TrendTable) FormatCSV() string {
	var result string

	result += "," + joinStrings(t.ColumnLabels, ",") + ",Total\n"

	for i, rowLabel := range t.RowLabels {
		result += rowLabel + "," + joinAmounts(t.Data[i], ",") + "," + t.TotalColumn[i].String() + "\n"
	}

	result += "Total," + joinAmounts(t.TotalRow, ",") + "," + t.GrandTotal.String() + "\n"

	return result
}

func joinStrings(strs []string, sep string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}

func joinAmounts(amounts []money.Amount, sep string) string {
	result := ""
	for i, a := range amounts {
		if i > 0 {
			result += sep
		}
		result += a.String()
	}
	return result
}
