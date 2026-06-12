package model

import "github.com/robinxaix/gohomebank/internal/money"

type Book struct {
	Version             string
	DataVersion         string
	Title               string
	BaseCurrencyID      int
	VehicleCategoryID   int
	AutoScheduleMode    int
	AutoScheduleWeekday int
	AutoScheduleMonths  int
	AutoScheduleDays    int
	EarnByHour          float64
	Currencies          []Currency
	Groups              []Group
	Accounts            []Account
	Payees              []Payee
	Categories          []Category
	Tags                []Tag
	Assignments         []Assignment
	Favorites           []Favorite
	Transactions        []Transaction
	Filters             []Filter
}

type Currency struct {
	Key            int
	Flags          int
	ISOCode        string
	Name           string
	Symbol         string
	SymbolPrefix   int
	DecimalChar    string
	GroupingChar   string
	FractionDigits int
	Rate           string
	ModifiedDate   int
}

type Group struct {
	Key  int
	Name string
}

type Account struct {
	Key           int
	Flags         int
	Position      int
	Type          int
	CurrencyID    int
	Name          string
	Number        string
	BankName      string
	Initial       string
	InitialAmount money.Amount
	Minimum       string
	MinimumAmount money.Amount
	Maximum       string
	MaximumAmount money.Amount
	ChequeStart   int
	ChequeEnd     int
	Website       string
	Notes         string
	TemplateID    int
	GroupID       int
	CreditDay     int
	RemindDate    int
}

type Payee struct {
	Key        int
	Flags      int
	Name       string
	CategoryID int
	Paymode    int
	Notes      string
	NbUse      int // Number of times this payee is used in transactions
}

type Category struct {
	Key      int
	ParentID int
	Flags    int
	Name     string
	Budgets  map[int]string
	NbUse    int // Number of times this category is used in transactions
}

type Tag struct {
	Key   int
	Name  string
	NbUse int // Number of times this tag is used in transactions
}

type Assignment struct {
	Key          int
	Flags        int
	Position     int
	Field        int
	Search       string
	Notes        string
	PayeeID      int
	CategoryID   int
	Paymode      int
	Amount       string
	ParsedAmount money.Amount
	Tags         string
	TagIDs       []int // Parsed tag keys for programmatic access
}

type Favorite struct {
	Key              int
	Amount           string
	ParsedAmount     money.Amount
	AccountID        int
	XferAmount       string
	ParsedXferAmount money.Amount
	DstAccountID     int
	Paymode          int
	GroupFlags       int
	Status           int
	Flags            int
	PayeeID          int
	CategoryID       int
	Memo             string
	Number           string
	Tags             string
	TagIDs           []int // Parsed tag keys for programmatic access
	RecurrenceFlags  int
	NextDate         int
	Every            int
	Unit             int
	Limit            int
	Weekend          int
	DayGap           int
	Ordinal          int
	Weekday          int
	SplitCategory    string
	SplitAmount      string
	SplitMemo        string
	Splits           []Split
}

type Filter struct {
	Key    int
	Name   string
	Groups map[string]string
}

type Split struct {
	CategoryID   int
	Amount       string
	ParsedAmount money.Amount
	Memo         string
	Position     int // Position in the split list (1-based)
}

type Transaction struct {
	Date             int
	Amount           string
	ParsedAmount     money.Amount
	AccountID        int
	XferAmount       string
	ParsedXferAmount money.Amount
	DstAccountID     int
	Paymode          int
	GroupFlags       int
	Status           int
	Flags            int
	PayeeID          int
	CategoryID       int
	Memo             string
	Number           string
	Tags             string
	TagIDs           []int // Parsed tag keys for programmatic access
	XferID           int
	SplitCategory    string
	SplitAmount      string
	SplitMemo        string
	Splits           []Split
}

// NormalizeIncomeFlag sets or clears OF_INCOME based on the ParsedAmount sign,
// matching C's behavior of updating the income flag whenever the amount changes.
// If ParsedAmount is zero, the flag is left unchanged.
func (t *Transaction) NormalizeIncomeFlag() {
	if t.ParsedAmount.MinorUnits() != 0 {
		t.Flags &^= OF_INCOME
		if t.ParsedAmount.MinorUnits() > 0 {
			t.Flags |= OF_INCOME
		}
	}
}

// SetAmount sets the transaction amount and automatically updates the OF_INCOME flag.
// This ensures the income flag is always in sync with the amount sign.
func (t *Transaction) SetAmount(amount money.Amount, amountText string) {
	t.Amount = amountText
	t.ParsedAmount = amount
	t.NormalizeIncomeFlag()
}

// SetXferAmount sets the transfer destination amount and updates related fields.
func (t *Transaction) SetXferAmount(amount money.Amount, amountText string) {
	t.XferAmount = amountText
	t.ParsedXferAmount = amount
}

// SetAmounts sets both source and destination amounts, updating the OF_INCOME flag.
func (t *Transaction) SetAmounts(sourceAmount money.Amount, sourceText string,
	destAmount money.Amount, destText string) {
	t.SetAmount(sourceAmount, sourceText)
	t.SetXferAmount(destAmount, destText)
}

type BookSummary struct {
	Title        string
	Accounts     int
	Transactions int
	Categories   int
	Payees       int
	Tags         int
	Currencies   int
	BaseCurrency string
}

func (b Book) Summary() BookSummary {
	return BookSummary{
		Title:        b.Title,
		Accounts:     len(b.Accounts),
		Transactions: len(b.Transactions),
		Categories:   len(b.Categories),
		Payees:       len(b.Payees),
		Tags:         len(b.Tags),
		Currencies:   len(b.Currencies),
		BaseCurrency: b.BaseCurrencyISO(),
	}
}

func (b Book) BaseCurrencyISO() string {
	for _, currency := range b.Currencies {
		if currency.Key == b.BaseCurrencyID {
			return currency.ISOCode
		}
	}
	return ""
}
