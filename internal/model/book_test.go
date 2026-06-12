package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/robinxaix/gohomebank/internal/money"
)

func TestTransaction_NormalizeIncomeFlag(t *testing.T) {
	tests := []struct {
		name          string
		amount        int64
		initialFlags  int
		expectedFlags int
	}{
		{"positive amount sets OF_INCOME", 100, 0, OF_INCOME},
		{"negative amount clears OF_INCOME", -100, OF_INCOME, 0},
		{"zero amount leaves flags unchanged", 0, OF_INCOME, OF_INCOME},
		{"zero amount leaves flags unchanged 2", 0, 0, 0},
		{"large positive amount", 1000000, 0, OF_INCOME},
		{"large negative amount", -1000000, OF_INCOME, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txn := &Transaction{
				Flags:        tt.initialFlags,
				ParsedAmount: money.NewMinorUnits(tt.amount, 2),
			}
			txn.NormalizeIncomeFlag()
			assert.Equal(t, tt.expectedFlags, txn.Flags)
		})
	}
}

func TestTransaction_SetAmount(t *testing.T) {
	txn := &Transaction{}
	amount := money.NewMinorUnits(500, 2)

	txn.SetAmount(amount, "5.00")

	assert.Equal(t, "5.00", txn.Amount)
	assert.Equal(t, amount, txn.ParsedAmount)
	assert.Equal(t, OF_INCOME, txn.Flags)
}

func TestTransaction_SetAmount_Negative(t *testing.T) {
	txn := &Transaction{Flags: OF_INCOME}
	amount := money.NewMinorUnits(-500, 2)

	txn.SetAmount(amount, "-5.00")

	assert.Equal(t, "-5.00", txn.Amount)
	assert.Equal(t, amount, txn.ParsedAmount)
	assert.Equal(t, 0, txn.Flags&OF_INCOME)
}

func TestTransaction_SetXferAmount(t *testing.T) {
	txn := &Transaction{}
	amount := money.NewMinorUnits(1000, 2)

	txn.SetXferAmount(amount, "10.00")

	assert.Equal(t, "10.00", txn.XferAmount)
	assert.Equal(t, amount, txn.ParsedXferAmount)
}

func TestTransaction_SetAmounts(t *testing.T) {
	txn := &Transaction{}
	sourceAmount := money.NewMinorUnits(-200, 2)
	destAmount := money.NewMinorUnits(200, 2)

	txn.SetAmounts(sourceAmount, "-2.00", destAmount, "2.00")

	assert.Equal(t, "-2.00", txn.Amount)
	assert.Equal(t, sourceAmount, txn.ParsedAmount)
	assert.Equal(t, "2.00", txn.XferAmount)
	assert.Equal(t, destAmount, txn.ParsedXferAmount)
	assert.Equal(t, 0, txn.Flags&OF_INCOME)
}

func TestBook_Summary(t *testing.T) {
	book := &Book{
		Title:          "Test Book",
		BaseCurrencyID: 1,
		Currencies:     []Currency{{Key: 1, ISOCode: "USD"}},
		Accounts:       []Account{{Key: 1}, {Key: 2}},
		Transactions:   []Transaction{{}, {}, {}},
		Categories:     []Category{{Key: 1}},
		Payees:         []Payee{{Key: 1}, {Key: 2}, {Key: 3}},
		Tags:           []Tag{},
	}

	summary := book.Summary()

	assert.Equal(t, "Test Book", summary.Title)
	assert.Equal(t, 2, summary.Accounts)
	assert.Equal(t, 3, summary.Transactions)
	assert.Equal(t, 1, summary.Categories)
	assert.Equal(t, 3, summary.Payees)
	assert.Equal(t, 0, summary.Tags)
	assert.Equal(t, 1, summary.Currencies)
	assert.Equal(t, "USD", summary.BaseCurrency)
}

func TestBook_BaseCurrencyISO(t *testing.T) {
	tests := []struct {
		name     string
		book     *Book
		expected string
	}{
		{"base currency exists", &Book{
			BaseCurrencyID: 2,
			Currencies: []Currency{
				{Key: 1, ISOCode: "EUR"},
				{Key: 2, ISOCode: "CNY"},
			},
		}, "CNY"},
		{"base currency not found", &Book{
			BaseCurrencyID: 999,
			Currencies:     []Currency{{Key: 1, ISOCode: "USD"}},
		}, ""},
		{"no currencies", &Book{}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.book.BaseCurrencyISO()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTransaction_SetAmount_PreservesOtherFlags(t *testing.T) {
	txn := &Transaction{Flags: OF_INTXFER}
	amount := money.NewMinorUnits(100, 2)

	txn.SetAmount(amount, "1.00")

	assert.Equal(t, OF_INTXFER|OF_INCOME, txn.Flags)
}

func TestTransaction_SetAmount_ZeroAmount(t *testing.T) {
	txn := &Transaction{Flags: OF_INCOME}
	amount := money.NewMinorUnits(0, 2)

	txn.SetAmount(amount, "0.00")

	assert.Equal(t, OF_INCOME, txn.Flags)
}

func TestFavoriteConsistency_IntXferWithSplits(t *testing.T) {
	book := &Book{}
	fav := &Favorite{
		Flags:        OF_INTXFER,
		Paymode:      OLDPAYMODE_INTXFER,
		DstAccountID: 1,
		Splits:       []Split{{}},
	}
	report := &ConsistencyReport{}

	FavoriteConsistency(fav, book, report)

	assert.Equal(t, 0, fav.Flags&OF_INTXFER)
	assert.Equal(t, PAYMODE_XFER, fav.Paymode)
	assert.Equal(t, 0, fav.DstAccountID)
	assert.Len(t, report.Fixes, 1)
}

func TestFavoriteConsistency_MissingDstAccount(t *testing.T) {
	book := &Book{Accounts: []Account{{Key: 1}}}
	fav := &Favorite{
		Flags:           OF_INTXFER,
		DstAccountID:    999,
		RecurrenceFlags: TF_RECUR,
	}
	report := &ConsistencyReport{}

	FavoriteConsistency(fav, book, report)

	assert.Equal(t, 0, fav.RecurrenceFlags&TF_RECUR)
	assert.Len(t, report.Fixes, 1)
	assert.Contains(t, report.Fixes[0], "disabled automation")
}