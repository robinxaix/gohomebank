package app

import (
	"fmt"

	"github.com/robinxaix/gohomebank/internal/money"
	"github.com/robinxaix/gohomebank/internal/report"
)

func GetBalanceReport() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	rows, err := report.AccountBalanceRows(currentBook)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance report: %w", err)
	}

	result := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		result = append(result, map[string]interface{}{
			"accountID":    row.AccountID,
			"accountName":  row.AccountName,
			"position":      row.Position,
			"balance":       row.Balance.String(),
		})
	}
	return result, nil
}

func GetCategoryReport() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	rows, err := report.CategoryTotalRows(currentBook)
	if err != nil {
		return nil, fmt.Errorf("failed to get category report: %w", err)
	}

	result := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		result = append(result, map[string]interface{}{
			"categoryID":   row.CategoryID,
			"categoryName": row.CategoryName,
			"amount":       row.Amount.String(),
		})
	}
	return result, nil
}

func GetMonthlyReport(interval string) ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	totals, err := report.MonthlyTotals(currentBook.Transactions)
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly report: %w", err)
	}

	result := make([]map[string]interface{}, 0, len(totals))
	for key, amount := range totals {
		result = append(result, map[string]interface{}{
			"period":  key,
			"amount": amount.String(),
		})
	}
	return result, nil
}

func GetIncomeExpenseReport() (map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	totals, err := report.IncomeExpenseTotals(currentBook.Transactions)
	if err != nil {
		return nil, fmt.Errorf("failed to get income/expense report: %w", err)
	}

	return map[string]interface{}{
		"income":  totals.Income.String(),
		"expense": totals.Expense.String(),
		"net":     totals.Net.String(),
	}, nil
}

func GetAccountTotals() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	totals, err := report.AccountTotals(currentBook.Transactions)
	if err != nil {
		return nil, fmt.Errorf("failed to get account totals: %w", err)
	}

	rows := report.AccountTotalsRows(currentBook, totals)
	result := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		result = append(result, map[string]interface{}{
			"accountID":   row.AccountID,
			"accountName": row.AccountName,
			"position":    row.Position,
			"balance":     row.Balance.String(),
		})
	}
	return result, nil
}

func GetTypeTotals() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	totals, err := report.TypeTotals(currentBook.Transactions)
	if err != nil {
		return nil, fmt.Errorf("failed to get type totals: %w", err)
	}

	rows := report.TypeTotalsRows(totals)
	result := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		result = append(result, map[string]interface{}{
			"type":   row.Type.String(),
			"amount": row.Amount.String(),
		})
	}
	return result, nil
}

func GetCategoryTrendReport(months []int) ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	options := report.TrendReportOptions{
		IncludeIncome:      true,
		IncludeExpense:     true,
		ShowCumulative:     false,
		ShowBalance:        false,
		CategoryRollups:    false,
		SplitIncomeExpense: true,
	}

	table, err := report.CategoryTrendByMonth(currentBook, months, options)
	if err != nil {
		return nil, fmt.Errorf("failed to get category trend report: %w", err)
	}
	result := make([]map[string]interface{}, 0, len(table.RowLabels))
	for i, rowLabel := range table.RowLabels {
		rowData := map[string]interface{}{
			"categoryName": rowLabel,
			"data":         make([]map[string]interface{}, 0, len(table.ColumnLabels)/2),
		}

		if table.HasSplitData {
			for j := 0; j < len(table.IncomeData[i]); j++ {
				rowData["data"] = append(rowData["data"].([]map[string]interface{}), map[string]interface{}{
					"period":  table.ColumnLabels[j*2],
					"income":  table.IncomeData[i][j].String(),
					"expense": table.ExpenseData[i][j].String(),
				})
			}
			result = append(result, rowData)
		}
		}
		return result, nil
	}

func GetMonthlyIncomeExpenseReport() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	incomeTotals := map[report.MonthKey]money.Amount{}
	expenseTotals := map[report.MonthKey]money.Amount{}

	for _, txn := range currentBook.Transactions {
		key, err := report.MonthKeyFromOrdinal(txn.Date)
		if err != nil {
			return nil, fmt.Errorf("transaction date %d: %w", txn.Date, err)
		}

	if txn.ParsedAmount.MinorUnits() > 0 {
		if _, ok := incomeTotals[key]; !ok {
			incomeTotals[key] = money.NewMinorUnits(0, txn.ParsedAmount.Scale())
		}
		incomeTotals[key], _ = incomeTotals[key].Add(txn.ParsedAmount)
	} else {
		if _, ok := expenseTotals[key]; !ok {
			expenseTotals[key] = money.NewMinorUnits(0, txn.ParsedAmount.Scale())
		}
		expenseTotals[key], _ = expenseTotals[key].Add(txn.ParsedAmount)
	}
	}
	allKeys := make(map[report.MonthKey]bool)
	for k := range incomeTotals {
		allKeys[k] = true
	}
	for k := range expenseTotals {
		allKeys[k] = true
	}

	result := make([]map[string]interface{}, 0, len(allKeys))
	for k := range allKeys {
		income := incomeTotals[k]
		expense := expenseTotals[k]
		net, _ := income.Add(expense)
		result = append(result, map[string]interface{}{
			"month":   fmt.Sprintf("%d-%02d", k.Year, k.Month),
			"income":  income.String(),
			"expense": expense.String(),
			"net":     net.String(),
		})
	}
	return result, nil
}

func GetBudgetReport() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	result := make([]map[string]interface{}, 0)

	for _, cat := range currentBook.Categories {
		if len(cat.Budgets) > 0 {
			for month, budget := range cat.Budgets {
				result = append(result, map[string]interface{}{
					"categoryID":   cat.Key,
					"categoryName": cat.Name,
					"month":        month,
					"budget":       budget,
				})
			}
		}
	}

	return result, nil
}

func GetCategoryIncomeExpenseReport() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	totals, err := report.CategoryTotals(currentBook.Transactions)
	if err != nil {
		return nil, fmt.Errorf("failed to get category totals: %w", err)
	}

	catNames := map[int]string{}
	for _, cat := range currentBook.Categories {
		catNames[cat.Key] = cat.Name
	}

	result := make([]map[string]interface{}, 0, len(totals))
	for catID, amount := range totals {
		isIncome := amount.MinorUnits() > 0
		result = append(result, map[string]interface{}{
			"categoryID":   catID,
			"categoryName": catNames[catID],
			"amount":       amount.String(),
			"isIncome":     isIncome,
		})
	}
	return result, nil
}

func GetStatisticsReport() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	totals, err := report.PayeeTotals(currentBook.Transactions)
	if err != nil {
		return nil, fmt.Errorf("failed to get statistics: %w", err)
	}
	result := make([]map[string]interface{}, 0, len(totals))
	for payeeID, amount := range totals {
		result = append(result, map[string]interface{}{
			"payeeID":   payeeID,
			"amount":    amount.String(),
			"type":      "Payee",
		})
	}
	return result, nil
}

func GetTrendReport() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	totals, err := report.MonthlyTotals(currentBook.Transactions)
	if err != nil {
		return nil, fmt.Errorf("failed to get trend report: %w", err)
	}
	result := make([]map[string]interface{}, 0, len(totals))
	for key, amount := range totals {
		result = append(result, map[string]interface{}{
			"period":  key,
			"amount": amount.String(),
		})
	}
	return result, nil
}

func GetVehicleReport() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	return []map[string]interface{}{}, nil
}
