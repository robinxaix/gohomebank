package report

import (
	"regexp"
	"sort"
	"strconv"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

type VehicleCostRow struct {
	Date         int
	CategoryID   int
	CategoryName string
	Amount       money.Amount
	Memo         string
	Meter        int
	Fuel         float64
	Partial      bool
	Distance     int
}

type VehicleCostSummaryRow struct {
	RefuelRows         int
	TotalDistance      int
	TotalFuel          float64
	FuelPer100Distance float64
	CostPer100Distance float64
	FuelCost           money.Amount
	MiscCost           money.Amount
	TotalCost          money.Amount
}

func VehicleCostRows(book *model.Book) []VehicleCostRow {
	return VehicleCostRowsWithFilter(book, TransactionFilter{})
}

func VehicleCostRowsWithFilter(book *model.Book, filter TransactionFilter) []VehicleCostRow {
	rows, _ := vehicleCostRowsWithFilter(book, filter, 0, false)
	return rows
}

func VehicleCostRowsInBaseCurrency(book *model.Book, filter TransactionFilter) ([]VehicleCostRow, error) {
	if book == nil {
		return vehicleCostRowsWithFilter(book, filter, 0, false)
	}
	return vehicleCostRowsWithFilter(book, filter, book.BaseCurrencyID, true)
}

func VehicleCostRowsInCurrency(book *model.Book, targetCurrencyID int, filter TransactionFilter) ([]VehicleCostRow, error) {
	return vehicleCostRowsWithFilter(book, filter, targetCurrencyID, true)
}

func vehicleCostRowsWithFilter(book *model.Book, filter TransactionFilter, targetCurrencyID int, convertToCurrency bool) ([]VehicleCostRow, error) {
	if book == nil || book.VehicleCategoryID == 0 {
		return nil, nil
	}

	categoryNames := namesByCategoryID(book.Categories)
	parentIDs := parentIDsByCategoryID(book.Categories)
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)
	rows := []VehicleCostRow{}

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		if len(transaction.Splits) > 0 {
			for _, split := range transaction.Splits {
				if !matchesVehicleCategory(split.CategoryID, book.VehicleCategoryID, parentIDs) {
					continue
				}
				amount := split.ParsedAmount
				if convertToCurrency {
					converted, err := AmountToCurrency(book, amount, accountCurrencyIDs[transaction.AccountID], targetCurrencyID)
					if err != nil {
						return nil, err
					}
					amount = converted
				}
				rows = append(rows, vehicleCostRow(
					transaction.Date,
					split.CategoryID,
					lookupReportName(categoryNames, split.CategoryID),
					amount,
					split.Memo,
				))
			}
			continue
		}

		if !matchesVehicleCategory(transaction.CategoryID, book.VehicleCategoryID, parentIDs) {
			continue
		}
		amount := transaction.ParsedAmount
		if convertToCurrency {
			converted, err := AmountToCurrency(book, amount, accountCurrencyIDs[transaction.AccountID], targetCurrencyID)
			if err != nil {
				return nil, err
			}
			amount = converted
		}
		rows = append(rows, vehicleCostRow(
			transaction.Date,
			transaction.CategoryID,
			lookupReportName(categoryNames, transaction.CategoryID),
			amount,
			transaction.Memo,
		))
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Meter == rows[j].Meter {
			return rows[i].Date < rows[j].Date
		}
		return rows[i].Meter < rows[j].Meter
	})

	lastMeter := 0
	for i := range rows {
		if lastMeter != 0 && rows[i].Meter > lastMeter {
			rows[i].Distance = rows[i].Meter - lastMeter
		}
		if rows[i].Meter != 0 {
			lastMeter = rows[i].Meter
		}
	}

	return rows, nil
}

func VehicleCostSummary(rows []VehicleCostRow) (VehicleCostSummaryRow, error) {
	summary := VehicleCostSummaryRow{}
	var fuelCostSet bool
	var miscCostSet bool
	var amountScale int
	if len(rows) > 0 {
		amountScale = rows[0].Amount.Scale()
		summary.FuelCost = money.NewMinorUnits(0, amountScale)
		summary.MiscCost = money.NewMinorUnits(0, amountScale)
		summary.TotalCost = money.NewMinorUnits(0, amountScale)
	}

	for _, row := range rows {
		if row.Meter == 0 {
			if miscCostSet {
				total, err := summary.MiscCost.Add(row.Amount)
				if err != nil {
					return VehicleCostSummaryRow{}, err
				}
				summary.MiscCost = total
			} else {
				summary.MiscCost = row.Amount
				miscCostSet = true
			}
			continue
		}

		summary.RefuelRows++
		if row.Distance == 0 {
			continue
		}
		summary.TotalDistance += row.Distance
		summary.TotalFuel += row.Fuel
		if fuelCostSet {
			total, err := summary.FuelCost.Add(row.Amount)
			if err != nil {
				return VehicleCostSummaryRow{}, err
			}
			summary.FuelCost = total
		} else {
			summary.FuelCost = row.Amount
			fuelCostSet = true
		}
	}

	if fuelCostSet && miscCostSet {
		total, err := summary.FuelCost.Add(summary.MiscCost)
		if err != nil {
			return VehicleCostSummaryRow{}, err
		}
		summary.TotalCost = total
	} else if fuelCostSet {
		summary.TotalCost = summary.FuelCost
	} else if miscCostSet {
		summary.TotalCost = summary.MiscCost
	}

	if summary.TotalDistance != 0 {
		summary.FuelPer100Distance = summary.TotalFuel * 100 / float64(summary.TotalDistance)
		summary.CostPer100Distance = amountAsFloat(summary.TotalCost) * 100 / float64(summary.TotalDistance)
	}

	return summary, nil
}

func amountAsFloat(amount money.Amount) float64 {
	divisor := float64(1)
	for i := 0; i < amount.Scale(); i++ {
		divisor *= 10
	}
	return float64(amount.MinorUnits()) / divisor
}

func vehicleCostRow(date int, categoryID int, categoryName string, amount money.Amount, memo string) VehicleCostRow {
	row := VehicleCostRow{
		Date:         date,
		CategoryID:   categoryID,
		CategoryName: categoryName,
		Amount:       amount,
		Memo:         memo,
	}
	if parsed, ok := parseVehicleMemo(memo); ok {
		row.Meter = parsed.meter
		row.Fuel = parsed.fuel
		row.Partial = parsed.partial
	}
	return row
}

type vehicleMemo struct {
	meter   int
	fuel    float64
	partial bool
}

func parseVehicleMemo(memo string) (vehicleMemo, bool) {
	meterMatch := regexp.MustCompile(`d=(\d+)`).FindStringSubmatch(memo)
	if len(meterMatch) != 2 {
		return vehicleMemo{}, false
	}
	fuelMatch := regexp.MustCompile(`v([=~])([0-9]+(?:[.,][0-9]+)?)`).FindStringSubmatch(memo)
	if len(fuelMatch) != 3 {
		return vehicleMemo{}, false
	}

	meter, err := strconv.Atoi(meterMatch[1])
	if err != nil {
		return vehicleMemo{}, false
	}
	fuelText := regexp.MustCompile(`,`).ReplaceAllString(fuelMatch[2], ".")
	fuel, err := strconv.ParseFloat(fuelText, 64)
	if err != nil {
		return vehicleMemo{}, false
	}

	return vehicleMemo{
		meter:   meter,
		fuel:    fuel,
		partial: fuelMatch[1] == "~",
	}, true
}

func parentIDsByCategoryID(categories []model.Category) map[int]int {
	parents := map[int]int{}
	for _, category := range categories {
		parents[category.Key] = category.ParentID
	}
	return parents
}

func currencyIDsByAccountID(accounts []model.Account) map[int]int {
	currencyIDs := map[int]int{}
	for _, account := range accounts {
		currencyIDs[account.Key] = account.CurrencyID
	}
	return currencyIDs
}

func matchesVehicleCategory(categoryID int, vehicleCategoryID int, parentIDs map[int]int) bool {
	if categoryID == 0 {
		return false
	}
	return categoryID == vehicleCategoryID || parentIDs[categoryID] == vehicleCategoryID
}
