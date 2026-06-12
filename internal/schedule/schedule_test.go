package schedule

import (
	"testing"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

func TestIsScheduled(t *testing.T) {
	tests := []struct {
		name     string
		fav      model.Favorite
		expected bool
	}{
		{"recurring", model.Favorite{RecurrenceFlags: model.TF_RECUR}, true},
		{"not recurring", model.Favorite{RecurrenceFlags: 0}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isScheduled(tt.fav)
			if result != tt.expected {
				t.Errorf("isScheduled() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCalculateNextDate(t *testing.T) {
	tests := []struct {
		name        string
		fav         model.Favorite
		currentDate int
		expected    int
	}{
		{"daily", model.Favorite{Every: 1, Unit: 0}, 738522, 738523},
		{"daily_2", model.Favorite{Every: 2, Unit: 0}, 738522, 738524},
		{"weekly", model.Favorite{Every: 1, Unit: 1}, 738522, 738529},
		{"weekly_2", model.Favorite{Every: 2, Unit: 1}, 738522, 738536},
		{"monthly", model.Favorite{Every: 1, Unit: 2}, 738522, 738552},
		{"yearly", model.Favorite{Every: 1, Unit: 3}, 738522, 738887},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calculateNextDate(tt.fav, tt.currentDate)
			if err != nil {
				t.Fatalf("calculateNextDate() returned error: %v", err)
			}
			if result != tt.expected {
				t.Errorf("calculateNextDate() = %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestPostScheduledTransactions(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{
			{Key: 1, Name: "Checking", CurrencyID: 1},
		},
		Currencies: []model.Currency{
			{Key: 1, FractionDigits: 2},
		},
		Favorites: []model.Favorite{
			{
				Key:              1,
				Amount:           "-42.25",
				ParsedAmount:     money.NewMinorUnits(-4225, 2),
				AccountID:        1,
				Paymode:          model.PAYMODE_CCARD,
				Flags:            0,
				PayeeID:          0,
				CategoryID:       0,
				Memo:             "Monthly bill",
				RecurrenceFlags:  model.TF_RECUR,
				NextDate:         738522,
				Every:            1,
				Unit:             2,
			},
		},
		Transactions: []model.Transaction{},
	}

	posted, err := PostScheduledTransactions(book, 738552)
	if err != nil {
		t.Fatalf("PostScheduledTransactions() returned error: %v", err)
	}

	if len(posted) != 2 {
		t.Fatalf("expected 2 posted transactions, got %d", len(posted))
	}

	if len(book.Transactions) != 2 {
		t.Fatalf("expected 2 transactions in book, got %d", len(book.Transactions))
	}
}

func TestGetUpcomingScheduledTransactions(t *testing.T) {
	book := &model.Book{
		Accounts: []model.Account{
			{Key: 1, Name: "Checking"},
		},
		Favorites: []model.Favorite{
			{
				Key:              1,
				NextDate:         738522,
				ParsedAmount:     money.NewMinorUnits(-4225, 2),
				AccountID:        1,
				RecurrenceFlags:  model.TF_RECUR,
			},
		},
	}

	info, err := GetUpcomingScheduledTransactions(book, 738522)
	if err != nil {
		t.Fatalf("GetUpcomingScheduledTransactions() returned error: %v", err)
	}

	if len(info) != 1 {
		t.Fatalf("expected 1 upcoming transaction, got %d", len(info))
	}

	if info[0].AccountName != "Checking" {
		t.Errorf("AccountName = %q, want %q", info[0].AccountName, "Checking")
	}
}

func TestAddMonthsApprox(t *testing.T) {
	tests := []struct {
		name     string
		date     int
		months   int
		expected int
	}{
		{"add_1_month", 738522, 1, 738552},
		{"add_2_months", 738522, 2, 738582},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := addMonthsApprox(tt.date, tt.months)
			if err != nil {
				t.Fatalf("addMonthsApprox() returned error: %v", err)
			}
			if result != tt.expected {
				t.Errorf("addMonthsApprox(%d, %d) = %d, want %d", tt.date, tt.months, result, tt.expected)
			}
		})
	}
}

func TestAddYearsApprox(t *testing.T) {
	tests := []struct {
		name     string
		date     int
		years    int
		expected int
	}{
		{"add_1_year", 738522, 1, 738887},
		{"add_2_years", 738522, 2, 739252},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := addYearsApprox(tt.date, tt.years)
			if err != nil {
				t.Fatalf("addYearsApprox() returned error: %v", err)
			}
			if result != tt.expected {
				t.Errorf("addYearsApprox(%d, %d) = %d, want %d", tt.date, tt.years, result, tt.expected)
			}
		})
	}
}