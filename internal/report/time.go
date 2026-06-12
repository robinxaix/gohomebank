package report

import (
	"fmt"
	"sort"
	"time"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

type MonthKey struct {
	Year  int
	Month int
}

func MonthlyTotals(transactions []model.Transaction) (map[MonthKey]money.Amount, error) {
	totals := map[MonthKey]money.Amount{}

	for _, transaction := range transactions {
		key, err := monthKeyFromOrdinal(transaction.Date)
		if err != nil {
			return nil, fmt.Errorf("transaction date %d: %w", transaction.Date, err)
		}
		current, ok := totals[key]
		if !ok {
			totals[key] = transaction.ParsedAmount
			continue
		}
		next, err := current.Add(transaction.ParsedAmount)
		if err != nil {
			return nil, fmt.Errorf("%04d-%02d: %w", key.Year, key.Month, err)
		}
		totals[key] = next
	}

	return totals, nil
}

func MonthlyTotalsInBaseCurrency(book *model.Book) (map[MonthKey]money.Amount, error) {
	return MonthlyTotalsInBaseCurrencyWithFilter(book, TransactionFilter{})
}

func MonthlyTotalsInBaseCurrencyWithFilter(book *model.Book, filter TransactionFilter) (map[MonthKey]money.Amount, error) {
	totals := map[MonthKey]money.Amount{}
	if book == nil {
		return totals, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		key, err := monthKeyFromOrdinal(transaction.Date)
		if err != nil {
			return nil, fmt.Errorf("transaction date %d: %w", transaction.Date, err)
		}
		amount, err := AmountToBaseCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID])
		if err != nil {
			return nil, fmt.Errorf("%04d-%02d account %d: %w", key.Year, key.Month, transaction.AccountID, err)
		}
		current, ok := totals[key]
		if !ok {
			totals[key] = amount
			continue
		}
		next, err := current.Add(amount)
		if err != nil {
			return nil, fmt.Errorf("%04d-%02d: %w", key.Year, key.Month, err)
		}
		totals[key] = next
	}

	return totals, nil
}

func MonthlyTotalsInCurrency(book *model.Book, targetCurrencyID int) (map[MonthKey]money.Amount, error) {
	return MonthlyTotalsInCurrencyWithFilter(book, targetCurrencyID, TransactionFilter{})
}

func MonthlyTotalsInCurrencyWithFilter(book *model.Book, targetCurrencyID int, filter TransactionFilter) (map[MonthKey]money.Amount, error) {
	totals := map[MonthKey]money.Amount{}
	if book == nil {
		return totals, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		key, err := monthKeyFromOrdinal(transaction.Date)
		if err != nil {
			return nil, fmt.Errorf("transaction date %d: %w", transaction.Date, err)
		}
		amount, err := AmountToCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID], targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("%04d-%02d account %d: %w", key.Year, key.Month, transaction.AccountID, err)
		}
		current, ok := totals[key]
		if !ok {
			totals[key] = amount
			continue
		}
		next, err := current.Add(amount)
		if err != nil {
			return nil, fmt.Errorf("%04d-%02d: %w", key.Year, key.Month, err)
		}
		totals[key] = next
	}

	return totals, nil
}

type MonthlyTotalRow struct {
	Year   int
	Month  int
	Amount money.Amount
}

func MonthlyTotalRows(transactions []model.Transaction) ([]MonthlyTotalRow, error) {
	totals, err := MonthlyTotals(transactions)
	if err != nil {
		return nil, err
	}

	return MonthlyTotalRowsFromTotals(totals), nil
}

func MonthlyTotalRowsFromTotals(totals map[MonthKey]money.Amount) []MonthlyTotalRow {
	rows := make([]MonthlyTotalRow, 0, len(totals))
	for key, amount := range totals {
		rows = append(rows, MonthlyTotalRow{
			Year:   key.Year,
			Month:  key.Month,
			Amount: amount,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Year == rows[j].Year {
			return rows[i].Month < rows[j].Month
		}
		return rows[i].Year < rows[j].Year
	})

	return rows
}

func monthKeyFromOrdinal(ordinal int) (MonthKey, error) {
	return MonthKeyFromOrdinal(ordinal)
}

func MonthKeyFromOrdinal(ordinal int) (MonthKey, error) {
	if ordinal <= 0 {
		return MonthKey{}, fmt.Errorf("ordinal must be positive")
	}

	year := ordinal/366 + 1
	for daysBeforeYear(year+1) < ordinal {
		year++
	}
	for daysBeforeYear(year) >= ordinal {
		year--
	}

	dayOfYear := ordinal - daysBeforeYear(year)
	month := 1
	for ; month <= 12; month++ {
		if dayOfYear <= daysBeforeMonth(year, month)+daysInMonth(year, month) {
			return MonthKey{Year: year, Month: month}, nil
		}
	}

	return MonthKey{}, fmt.Errorf("invalid ordinal %d", ordinal)
}

func daysBeforeYear(year int) int {
	previous := year - 1
	return previous*365 + previous/4 - previous/100 + previous/400
}

func daysBeforeMonth(year int, month int) int {
	days := 0
	for current := 1; current < month; current++ {
		days += daysInMonth(year, current)
	}
	return days
}

func daysInMonth(year int, month int) int {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if isLeapYear(year) {
			return 29
		}
		return 28
	default:
		return 0
	}
}

func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// Interval represents a time period for grouping transactions.
type Interval int

const (
	IntervalDay       Interval = iota // 1
	IntervalWeek                      // 2
	IntervalFortnight                 // 3
	IntervalMonth                     // 4
	IntervalQuarter                   // 5
	IntervalHalfYear                  // 6
	IntervalYear                      // 7
)

func (i Interval) String() string {
	switch i {
	case IntervalDay:
		return "day"
	case IntervalWeek:
		return "week"
	case IntervalFortnight:
		return "fortnight"
	case IntervalMonth:
		return "month"
	case IntervalQuarter:
		return "quarter"
	case IntervalHalfYear:
		return "half-year"
	case IntervalYear:
		return "year"
	default:
		return "unknown"
	}
}

// IntervalKey identifies a specific interval period.
type IntervalKey struct {
	Year  int // The calendar year
	Index int // The period index within the year (1-based)
}

// Label returns a human-readable label for the interval key.
func (k IntervalKey) Label(interval Interval) string {
	switch interval {
	case IntervalDay:
		t := ordinalToTime(ordinalFromYearAndDayOfYear(k.Year, k.Index))
		return t.Format("Jan-02")
	case IntervalWeek:
		return fmt.Sprintf("w%02d", k.Index)
	case IntervalFortnight:
		startDay := fortnightStartDay(k.Index)
		t := ordinalToTime(ordinalFromYearAndDayOfYear(k.Year, startDay))
		return t.Format("Jan-02")
	case IntervalMonth:
		return time.Month(k.Index).String()[:3]
	case IntervalQuarter:
		return fmt.Sprintf("q%d", k.Index)
	case IntervalHalfYear:
		return fmt.Sprintf("h%d", k.Index)
	case IntervalYear:
		return fmt.Sprintf("%d", k.Year)
	default:
		return "unknown"
	}
}

func ordinalFromYearAndDayOfYear(year, dayOfYear int) int {
	return daysBeforeYear(year) + dayOfYear
}

func fortnightStartDay(index int) int {
	start := 14*(index-1) - 6
	if start < 1 {
		start = 1
	}
	return start
}

func ordinalToTime(ordinal int) time.Time {
	t := time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
	return t.AddDate(0, 0, ordinal-1)
}

func intervalKeyFromOrdinal(ordinal int, interval Interval) (IntervalKey, error) {
	if ordinal <= 0 {
		return IntervalKey{}, fmt.Errorf("ordinal must be positive")
	}

	year := ordinal/366 + 1
	for daysBeforeYear(year+1) < ordinal {
		year++
	}
	for daysBeforeYear(year) >= ordinal {
		year--
	}

	dayOfYear := ordinal - daysBeforeYear(year)

	switch interval {
	case IntervalDay:
		return IntervalKey{Year: year, Index: dayOfYear}, nil
	case IntervalWeek:
		t := ordinalToTime(ordinal)
		_, isoWeek := t.ISOWeek()
		return IntervalKey{Year: year, Index: isoWeek}, nil
	case IntervalFortnight:
		index := (dayOfYear+6)/14 + 1
		return IntervalKey{Year: year, Index: index}, nil
	case IntervalMonth:
		month := 1
		for ; month <= 12; month++ {
			if dayOfYear <= daysBeforeMonth(year, month)+daysInMonth(year, month) {
				break
			}
		}
		return IntervalKey{Year: year, Index: month}, nil
	case IntervalQuarter:
		month := 1
		for ; month <= 12; month++ {
			if dayOfYear <= daysBeforeMonth(year, month)+daysInMonth(year, month) {
				break
			}
		}
		return IntervalKey{Year: year, Index: (month-1)/3 + 1}, nil
	case IntervalHalfYear:
		month := 1
		for ; month <= 12; month++ {
			if dayOfYear <= daysBeforeMonth(year, month)+daysInMonth(year, month) {
				break
			}
		}
		return IntervalKey{Year: year, Index: (month-1)/6 + 1}, nil
	case IntervalYear:
		return IntervalKey{Year: year, Index: 1}, nil
	default:
		return IntervalKey{}, fmt.Errorf("unknown interval %d", interval)
	}
}

// IntervalTotals groups transactions by the specified interval.
func IntervalTotals(transactions []model.Transaction, interval Interval) (map[IntervalKey]money.Amount, error) {
	totals := map[IntervalKey]money.Amount{}

	for _, transaction := range transactions {
		key, err := intervalKeyFromOrdinal(transaction.Date, interval)
		if err != nil {
			return nil, fmt.Errorf("transaction date %d: %w", transaction.Date, err)
		}
		current, ok := totals[key]
		if !ok {
			totals[key] = transaction.ParsedAmount
			continue
		}
		next, err := current.Add(transaction.ParsedAmount)
		if err != nil {
			return nil, fmt.Errorf("%04d-%02d: %w", key.Year, key.Index, err)
		}
		totals[key] = next
	}

	return totals, nil
}

// IntervalTotalsInBaseCurrency groups transactions by interval with currency conversion to base currency.
func IntervalTotalsInBaseCurrency(book *model.Book, interval Interval) (map[IntervalKey]money.Amount, error) {
	return IntervalTotalsInBaseCurrencyWithFilter(book, interval, TransactionFilter{})
}

// IntervalTotalsInBaseCurrencyWithFilter groups transactions by interval with filter and base currency conversion.
func IntervalTotalsInBaseCurrencyWithFilter(book *model.Book, interval Interval, filter TransactionFilter) (map[IntervalKey]money.Amount, error) {
	totals := map[IntervalKey]money.Amount{}
	if book == nil {
		return totals, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		key, err := intervalKeyFromOrdinal(transaction.Date, interval)
		if err != nil {
			return nil, fmt.Errorf("transaction date %d: %w", transaction.Date, err)
		}
		amount, err := AmountToBaseCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID])
		if err != nil {
			return nil, fmt.Errorf("%04d-%02d account %d: %w", key.Year, key.Index, transaction.AccountID, err)
		}
		current, ok := totals[key]
		if !ok {
			totals[key] = amount
			continue
		}
		next, err := current.Add(amount)
		if err != nil {
			return nil, fmt.Errorf("%04d-%02d: %w", key.Year, key.Index, err)
		}
		totals[key] = next
	}

	return totals, nil
}

// IntervalTotalsInCurrency groups transactions by interval with currency conversion to target currency.
func IntervalTotalsInCurrency(book *model.Book, interval Interval, targetCurrencyID int) (map[IntervalKey]money.Amount, error) {
	return IntervalTotalsInCurrencyWithFilter(book, interval, targetCurrencyID, TransactionFilter{})
}

// IntervalTotalsInCurrencyWithFilter groups transactions by interval with filter and target currency conversion.
func IntervalTotalsInCurrencyWithFilter(book *model.Book, interval Interval, targetCurrencyID int, filter TransactionFilter) (map[IntervalKey]money.Amount, error) {
	totals := map[IntervalKey]money.Amount{}
	if book == nil {
		return totals, nil
	}
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)

	for _, transaction := range FilterTransactions(book.Transactions, filter) {
		key, err := intervalKeyFromOrdinal(transaction.Date, interval)
		if err != nil {
			return nil, fmt.Errorf("transaction date %d: %w", transaction.Date, err)
		}
		amount, err := AmountToCurrency(book, transaction.ParsedAmount, accountCurrencyIDs[transaction.AccountID], targetCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("%04d-%02d account %d: %w", key.Year, key.Index, transaction.AccountID, err)
		}
		current, ok := totals[key]
		if !ok {
			totals[key] = amount
			continue
		}
		next, err := current.Add(amount)
		if err != nil {
			return nil, fmt.Errorf("%04d-%02d: %w", key.Year, key.Index, err)
		}
		totals[key] = next
	}

	return totals, nil
}

// IntervalTotalRow is a single row in an interval totals report.
type IntervalTotalRow struct {
	Key    IntervalKey
	Label  string
	Amount money.Amount
}

// IntervalTotalRows groups transactions by interval and returns sorted rows.
func IntervalTotalRows(transactions []model.Transaction, interval Interval) ([]IntervalTotalRow, error) {
	totals, err := IntervalTotals(transactions, interval)
	if err != nil {
		return nil, err
	}

	return IntervalTotalRowsFromTotals(totals, interval), nil
}

// IntervalTotalRowsFromTotals converts a totals map to sorted rows.
func IntervalTotalRowsFromTotals(totals map[IntervalKey]money.Amount, interval Interval) []IntervalTotalRow {
	rows := make([]IntervalTotalRow, 0, len(totals))
	for key, amount := range totals {
		rows = append(rows, IntervalTotalRow{
			Key:    key,
			Label:  key.Label(interval),
			Amount: amount,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Key.Year == rows[j].Key.Year {
			return rows[i].Key.Index < rows[j].Key.Index
		}
		return rows[i].Key.Year < rows[j].Key.Year
	})

	return rows
}
