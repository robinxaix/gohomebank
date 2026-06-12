package report

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestVehicleCostRowsParseRefuelMemoFields(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "vehicle.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	rows := VehicleCostRows(book)

	if len(rows) != 2 {
		t.Fatalf("row count = %d, want 2", len(rows))
	}
	first := rows[0]
	if first.Date != 738534 {
		t.Fatalf("first Date = %d, want 738534", first.Date)
	}
	if first.CategoryName != "Fuel" {
		t.Fatalf("first CategoryName = %q, want Fuel", first.CategoryName)
	}
	if first.Meter != 5000 {
		t.Fatalf("first Meter = %d, want 5000", first.Meter)
	}
	if first.Fuel != 62.41 {
		t.Fatalf("first Fuel = %f, want 62.41", first.Fuel)
	}
	if first.Partial {
		t.Fatal("first Partial = true, want false")
	}
	if first.Distance != 0 {
		t.Fatalf("first Distance = %d, want 0", first.Distance)
	}
	if got := first.Amount.String(); got != "-85.44" {
		t.Fatalf("first Amount = %q, want -85.44", got)
	}

	second := rows[1]
	if second.Meter != 5453 {
		t.Fatalf("second Meter = %d, want 5453", second.Meter)
	}
	if second.Fuel != 30 {
		t.Fatalf("second Fuel = %f, want 30", second.Fuel)
	}
	if !second.Partial {
		t.Fatal("second Partial = false, want true")
	}
	if second.Distance != 453 {
		t.Fatalf("second Distance = %d, want 453", second.Distance)
	}
}

func TestVehicleCostRowsReturnsEmptyWithoutConfiguredCategory(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "vehicle.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.VehicleCategoryID = 0

	rows := VehicleCostRows(book)

	if len(rows) != 0 {
		t.Fatalf("row count = %d, want 0", len(rows))
	}
}

func TestVehicleCostRowsIncludesNonRefuelVehicleCosts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "vehicle.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions = append(book.Transactions, model.Transaction{
		Date:         738536,
		Amount:       "-12.50",
		ParsedAmount: money.NewMinorUnits(-1250, 2),
		AccountID:    1,
		CategoryID:   3,
		Memo:         "Car wash",
	})

	rows := VehicleCostRows(book)

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3", len(rows))
	}
	misc := rows[0]
	if misc.CategoryName != "Vehicle" {
		t.Fatalf("misc CategoryName = %q, want Vehicle", misc.CategoryName)
	}
	if got := misc.Amount.String(); got != "-12.50" {
		t.Fatalf("misc Amount = %q, want -12.50", got)
	}
	if misc.Memo != "Car wash" {
		t.Fatalf("misc Memo = %q, want Car wash", misc.Memo)
	}
	if misc.Meter != 0 {
		t.Fatalf("misc Meter = %d, want 0", misc.Meter)
	}
	if misc.Fuel != 0 {
		t.Fatalf("misc Fuel = %f, want 0", misc.Fuel)
	}
	if misc.Distance != 0 {
		t.Fatalf("misc Distance = %d, want 0", misc.Distance)
	}
}

func TestVehicleCostRowsWithFilterScopesRowsByAccount(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "vehicle.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Accounts = append(book.Accounts, model.Account{
		Key:        2,
		CurrencyID: 1,
		Name:       "Other Car Account",
	})
	book.Transactions = append(book.Transactions, model.Transaction{
		Date:         738536,
		Amount:       "-20.00",
		ParsedAmount: money.NewMinorUnits(-2000, 2),
		AccountID:    2,
		CategoryID:   4,
		Memo:         "Refuel (d=6000 v=10.00)",
	})

	rows := VehicleCostRowsWithFilter(book, TransactionFilter{AccountIDs: []int{2}})

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	if rows[0].Memo != "Refuel (d=6000 v=10.00)" {
		t.Fatalf("row memo = %q, want second account refuel", rows[0].Memo)
	}
}

func TestVehicleCostRowsInBaseCurrencyConvertsAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.VehicleCategoryID = 1
	book.Transactions = append(book.Transactions, model.Transaction{
		Date:         738526,
		Amount:       "-108.00",
		ParsedAmount: money.NewMinorUnits(-10800, 2),
		AccountID:    2,
		CategoryID:   1,
		Memo:         "USD vehicle wash",
	})

	rows, err := VehicleCostRowsInBaseCurrency(book, TransactionFilter{Text: "vehicle wash"})
	if err != nil {
		t.Fatalf("VehicleCostRowsInBaseCurrency returned error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	if got := rows[0].Amount.String(); got != "-100.00" {
		t.Fatalf("row Amount = %q, want -100.00", got)
	}
}

func TestVehicleCostRowsInCurrencyConvertsAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.VehicleCategoryID = 1
	book.Transactions = append(book.Transactions, model.Transaction{
		Date:         738526,
		Amount:       "-100.00",
		ParsedAmount: money.NewMinorUnits(-10000, 2),
		AccountID:    1,
		CategoryID:   1,
		Memo:         "Base vehicle wash",
	})

	rows, err := VehicleCostRowsInCurrency(book, 2, TransactionFilter{Text: "vehicle wash"})
	if err != nil {
		t.Fatalf("VehicleCostRowsInCurrency returned error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1", len(rows))
	}
	if got := rows[0].Amount.String(); got != "-108.00" {
		t.Fatalf("row Amount = %q, want -108.00", got)
	}
}

func TestVehicleCostRowsInCurrencyRejectsUnknownTargetCurrency(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.VehicleCategoryID = 1
	book.Transactions = append(book.Transactions, model.Transaction{
		Date:         738526,
		Amount:       "-100.00",
		ParsedAmount: money.NewMinorUnits(-10000, 2),
		AccountID:    1,
		CategoryID:   1,
		Memo:         "Base vehicle wash",
	})

	_, err = VehicleCostRowsInCurrency(book, 0, TransactionFilter{Text: "vehicle wash"})
	if err == nil {
		t.Fatal("VehicleCostRowsInCurrency returned nil error, want unknown currency error")
	}
}

func TestVehicleCostSummaryTotalsFuelDistanceAndCosts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "vehicle.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions = append(book.Transactions, model.Transaction{
		Date:         738536,
		Amount:       "-12.50",
		ParsedAmount: money.NewMinorUnits(-1250, 2),
		AccountID:    1,
		CategoryID:   3,
		Memo:         "Car wash",
	})
	rows := VehicleCostRows(book)

	summary, err := VehicleCostSummary(rows)
	if err != nil {
		t.Fatalf("VehicleCostSummary returned error: %v", err)
	}

	if summary.RefuelRows != 2 {
		t.Fatalf("RefuelRows = %d, want 2", summary.RefuelRows)
	}
	if summary.TotalDistance != 453 {
		t.Fatalf("TotalDistance = %d, want 453", summary.TotalDistance)
	}
	if summary.TotalFuel != 30 {
		t.Fatalf("TotalFuel = %f, want 30", summary.TotalFuel)
	}
	if got := summary.FuelCost.String(); got != "-41.07" {
		t.Fatalf("FuelCost = %q, want -41.07", got)
	}
	if got := summary.MiscCost.String(); got != "-12.50" {
		t.Fatalf("MiscCost = %q, want -12.50", got)
	}
	if got := summary.TotalCost.String(); got != "-53.57" {
		t.Fatalf("TotalCost = %q, want -53.57", got)
	}
	if !almostEqual(summary.FuelPer100Distance, 6.6225165563) {
		t.Fatalf("FuelPer100Distance = %f, want 6.6225165563", summary.FuelPer100Distance)
	}
	if !almostEqual(summary.CostPer100Distance, -11.8256070640) {
		t.Fatalf("CostPer100Distance = %f, want -11.8256070640", summary.CostPer100Distance)
	}
}

func almostEqual(got float64, want float64) bool {
	return math.Abs(got-want) < 0.0000001
}
