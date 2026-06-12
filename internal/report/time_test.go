package report

import (
	"path/filepath"
	"testing"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestMonthlyTotalsGroupTransactionsByYearMonth(t *testing.T) {
	expense, err := money.Parse("-42.25", 2)
	if err != nil {
		t.Fatalf("Parse expense returned error: %v", err)
	}
	income, err := money.Parse("100.00", 2)
	if err != nil {
		t.Fatalf("Parse income returned error: %v", err)
	}
	transactions := []model.Transaction{
		{Date: 738522, ParsedAmount: expense},
		{Date: 738523, ParsedAmount: income},
	}

	totals, err := MonthlyTotals(transactions)
	if err != nil {
		t.Fatalf("MonthlyTotals returned error: %v", err)
	}

	january := MonthKey{Year: 2023, Month: 1}
	if got := totals[january].String(); got != "57.75" {
		t.Fatalf("January total = %q, want 57.75", got)
	}
}

func TestMonthlyTotalsSplitDifferentMonths(t *testing.T) {
	janAmount, err := money.Parse("10.00", 2)
	if err != nil {
		t.Fatalf("Parse jan amount returned error: %v", err)
	}
	febAmount, err := money.Parse("-3.50", 2)
	if err != nil {
		t.Fatalf("Parse feb amount returned error: %v", err)
	}
	transactions := []model.Transaction{
		{Date: 738522, ParsedAmount: janAmount},
		{Date: 738554, ParsedAmount: febAmount},
	}

	totals, err := MonthlyTotals(transactions)
	if err != nil {
		t.Fatalf("MonthlyTotals returned error: %v", err)
	}

	if got := totals[MonthKey{Year: 2023, Month: 1}].String(); got != "10.00" {
		t.Fatalf("January total = %q, want 10.00", got)
	}
	if got := totals[MonthKey{Year: 2023, Month: 2}].String(); got != "-3.50" {
		t.Fatalf("February total = %q, want -3.50", got)
	}
}

func TestMonthlyTotalsRejectsScaleMismatchWithinMonth(t *testing.T) {
	eur, err := money.Parse("10.00", 2)
	if err != nil {
		t.Fatalf("Parse eur returned error: %v", err)
	}
	jpy := money.NewMinorUnits(100, 0)
	transactions := []model.Transaction{
		{Date: 738522, ParsedAmount: eur},
		{Date: 738523, ParsedAmount: jpy},
	}

	_, err = MonthlyTotals(transactions)
	if err == nil {
		t.Fatal("MonthlyTotals returned nil error, want scale mismatch")
	}
}

func TestMonthlyTotalsInBaseCurrencyConvertsAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := MonthlyTotalsInBaseCurrency(book)
	if err != nil {
		t.Fatalf("MonthlyTotalsInBaseCurrency returned error: %v", err)
	}

	january := MonthKey{Year: 2023, Month: 1}
	if got := totals[january].String(); got != "47.74" {
		t.Fatalf("January base total = %q, want 47.74", got)
	}
}

func TestMonthlyTotalsInBaseCurrencyWithFilterConvertsFilteredAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := MonthlyTotalsInBaseCurrencyWithFilter(book, TransactionFilter{AccountIDs: []int{1}})
	if err != nil {
		t.Fatalf("MonthlyTotalsInBaseCurrencyWithFilter returned error: %v", err)
	}

	january := MonthKey{Year: 2023, Month: 1}
	if got := totals[january].String(); got != "-52.75" {
		t.Fatalf("January filtered base total = %q, want -52.75", got)
	}
}

func TestMonthlyTotalsInCurrencyConvertsAccountAmountsToSelectedCurrency(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := MonthlyTotalsInCurrency(book, 2)
	if err != nil {
		t.Fatalf("MonthlyTotalsInCurrency returned error: %v", err)
	}

	january := MonthKey{Year: 2023, Month: 1}
	if got := totals[january].String(); got != "51.56" {
		t.Fatalf("January selected-currency total = %q, want 51.56", got)
	}
}

func TestMonthlyTotalsInCurrencyWithFilterConvertsFilteredAccountAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := MonthlyTotalsInCurrencyWithFilter(book, 2, TransactionFilter{AccountIDs: []int{1}})
	if err != nil {
		t.Fatalf("MonthlyTotalsInCurrencyWithFilter returned error: %v", err)
	}

	january := MonthKey{Year: 2023, Month: 1}
	if got := totals[january].String(); got != "-56.97" {
		t.Fatalf("January filtered selected-currency total = %q, want -56.97", got)
	}
}

func TestMonthlyTotalRowsSortByYearMonth(t *testing.T) {
	janAmount, err := money.Parse("10.00", 2)
	if err != nil {
		t.Fatalf("Parse jan amount returned error: %v", err)
	}
	febAmount, err := money.Parse("-3.50", 2)
	if err != nil {
		t.Fatalf("Parse feb amount returned error: %v", err)
	}
	marAmount, err := money.Parse("7.25", 2)
	if err != nil {
		t.Fatalf("Parse mar amount returned error: %v", err)
	}
	transactions := []model.Transaction{
		{Date: 738581, ParsedAmount: marAmount},
		{Date: 738522, ParsedAmount: janAmount},
		{Date: 738554, ParsedAmount: febAmount},
	}

	rows, err := MonthlyTotalRows(transactions)
	if err != nil {
		t.Fatalf("MonthlyTotalRows returned error: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("row count = %d, want 3", len(rows))
	}
	if rows[0].Year != 2023 || rows[0].Month != 1 || rows[0].Amount.String() != "10.00" {
		t.Fatalf("first row = %+v, want 2023-01 10.00", rows[0])
	}
	if rows[1].Year != 2023 || rows[1].Month != 2 || rows[1].Amount.String() != "-3.50" {
		t.Fatalf("second row = %+v, want 2023-02 -3.50", rows[1])
	}
	if rows[2].Year != 2023 || rows[2].Month != 3 || rows[2].Amount.String() != "7.25" {
		t.Fatalf("third row = %+v, want 2023-03 7.25", rows[2])
	}
}

func TestIntervalKeyFromOrdinalReturnsCorrectMonthKey(t *testing.T) {
	// Ordinal 738522 = Jan 2023, 738554 = Feb 2023
	cases := []struct {
		ordinal int
		wantKey IntervalKey
	}{
		{738522, IntervalKey{Year: 2023, Index: 1}},  // Jan
		{738554, IntervalKey{Year: 2023, Index: 2}},  // Feb
		{738581, IntervalKey{Year: 2023, Index: 3}},  // Mar
		{738676, IntervalKey{Year: 2023, Index: 6}},  // Jun
		{738862, IntervalKey{Year: 2023, Index: 12}}, // Dec
	}
	for _, tc := range cases {
		key, err := intervalKeyFromOrdinal(tc.ordinal, IntervalMonth)
		if err != nil {
			t.Fatalf("intervalKeyFromOrdinal(%d, IntervalMonth) error: %v", tc.ordinal, err)
		}
		if key != tc.wantKey {
			t.Errorf("intervalKeyFromOrdinal(%d, IntervalMonth) = %+v, want %+v", tc.ordinal, key, tc.wantKey)
		}
	}
}

func TestIntervalKeyFromOrdinalReturnsCorrectQuarter(t *testing.T) {
	cases := []struct {
		ordinal int
		wantKey IntervalKey
	}{
		{738522, IntervalKey{Year: 2023, Index: 1}}, // Jan 2 -> Q1
		{738554, IntervalKey{Year: 2023, Index: 1}}, // Feb 3 -> Q1
		{738581, IntervalKey{Year: 2023, Index: 1}}, // Mar 2 -> Q1
		{738612, IntervalKey{Year: 2023, Index: 2}}, // Apr 2 -> Q2
		{738703, IntervalKey{Year: 2023, Index: 3}}, // Jul 2 -> Q3
	}
	for _, tc := range cases {
		key, err := intervalKeyFromOrdinal(tc.ordinal, IntervalQuarter)
		if err != nil {
			t.Fatalf("intervalKeyFromOrdinal(%d, IntervalQuarter) error: %v", tc.ordinal, err)
		}
		if key != tc.wantKey {
			t.Errorf("intervalKeyFromOrdinal(%d, IntervalQuarter) = %+v, want %+v", tc.ordinal, key, tc.wantKey)
		}
	}

	// Also verify Q4
	q4Key, err := intervalKeyFromOrdinal(738795, IntervalQuarter) // Oct 2 -> Q4
	if err != nil {
		t.Fatalf("Q4 key error: %v", err)
	}
	if q4Key.Index != 4 {
		t.Errorf("Oct quarter index = %d, want 4", q4Key.Index)
	}
}

func TestIntervalKeyFromOrdinalReturnsCorrectHalfYear(t *testing.T) {
	cases := []struct {
		ordinal int
		wantKey IntervalKey
	}{
		{738522, IntervalKey{Year: 2023, Index: 1}}, // Jan -> H1
		{738554, IntervalKey{Year: 2023, Index: 1}}, // Feb -> H1
		{738703, IntervalKey{Year: 2023, Index: 2}}, // Jul 1 -> H2
		{738862, IntervalKey{Year: 2023, Index: 2}}, // Dec -> H2
	}
	for _, tc := range cases {
		key, err := intervalKeyFromOrdinal(tc.ordinal, IntervalHalfYear)
		if err != nil {
			t.Fatalf("intervalKeyFromOrdinal(%d, IntervalHalfYear) error: %v", tc.ordinal, err)
		}
		if key != tc.wantKey {
			t.Errorf("intervalKeyFromOrdinal(%d, IntervalHalfYear) = %+v, want %+v", tc.ordinal, key, tc.wantKey)
		}
	}
}

func TestIntervalKeyFromOrdinalReturnsCorrectYear(t *testing.T) {
	cases := []struct {
		ordinal int
		wantKey IntervalKey
	}{
		{738522, IntervalKey{Year: 2023, Index: 1}},
		{738554, IntervalKey{Year: 2023, Index: 1}},
		{738887, IntervalKey{Year: 2024, Index: 1}}, // Jan 1, 2024
	}
	for _, tc := range cases {
		key, err := intervalKeyFromOrdinal(tc.ordinal, IntervalYear)
		if err != nil {
			t.Fatalf("intervalKeyFromOrdinal(%d, IntervalYear) error: %v", tc.ordinal, err)
		}
		if key != tc.wantKey {
			t.Errorf("intervalKeyFromOrdinal(%d, IntervalYear) = %+v, want %+v", tc.ordinal, key, tc.wantKey)
		}
	}
}

func TestIntervalKeyFromOrdinalReturnsCorrectWeek(t *testing.T) {
	// Jan 2, 2023 = ordinal 738523 is a Monday, ISO week 1 of 2023
	key, err := intervalKeyFromOrdinal(738523, IntervalWeek)
	if err != nil {
		t.Fatalf("intervalKeyFromOrdinal(738523, IntervalWeek) error: %v", err)
	}
	if key.Year != 2023 {
		t.Errorf("week year = %d, want 2023", key.Year)
	}
	// Verify using Go's time package directly
	t1 := ordinalToTime(738523)
	_, expectedWeek := t1.ISOWeek()
	if key.Index != expectedWeek {
		t.Errorf("week index = %d, want %d", key.Index, expectedWeek)
	}
}

func TestIntervalKeyFromOrdinalReturnsCorrectDay(t *testing.T) {
	// ordinal 738522 = Jan 2, 2023 -> dayOfYear = 2
	key, err := intervalKeyFromOrdinal(738522, IntervalDay)
	if err != nil {
		t.Fatalf("intervalKeyFromOrdinal(738522, IntervalDay) error: %v", err)
	}
	if key.Year != 2023 || key.Index != 2 {
		t.Errorf("day key = %+v, want {Year:2023 Index:2}", key)
	}

	// ordinal 738554 = Feb 3, 2023 -> dayOfYear = 34
	key2, err := intervalKeyFromOrdinal(738554, IntervalDay)
	if err != nil {
		t.Fatalf("intervalKeyFromOrdinal(738554, IntervalDay) error: %v", err)
	}
	if key2.Year != 2023 || key2.Index != 34 {
		t.Errorf("day key = %+v, want {Year:2023 Index:34}", key2)
	}
}

func TestIntervalTotalsGroupsByQuarter(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := IntervalTotalsInBaseCurrency(book, IntervalQuarter)
	if err != nil {
		t.Fatalf("IntervalTotalsInBaseCurrency returned error: %v", err)
	}

	// All transactions in minimal.xhb are in January 2023 (Q1)
	q1 := IntervalKey{Year: 2023, Index: 1}
	if got := totals[q1].String(); got != "47.74" {
		t.Fatalf("Q1 base total = %q, want 47.74", got)
	}

	// Q2-Q4 should not exist
	for _, idx := range []int{2, 3, 4} {
		if _, ok := totals[IntervalKey{Year: 2023, Index: idx}]; ok {
			t.Errorf("Q%d entry exists, should not", idx)
		}
	}
}

func TestIntervalTotalsGroupsByYear(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	totals, err := IntervalTotalsInBaseCurrency(book, IntervalYear)
	if err != nil {
		t.Fatalf("IntervalTotalsInBaseCurrency returned error: %v", err)
	}

	// All transactions are in 2023
	y2023 := IntervalKey{Year: 2023, Index: 1}
	if got := totals[y2023].String(); got != "47.74" {
		t.Fatalf("2023 base total = %q, want 47.74", got)
	}
}

func TestIntervalTotalRowsReturnsSortedRows(t *testing.T) {
	janAmount, _ := money.Parse("10.00", 2)
	febAmount, _ := money.Parse("-3.50", 2)
	marAmount, _ := money.Parse("7.25", 2)
	transactions := []model.Transaction{
		{Date: 738581, ParsedAmount: marAmount}, // Mar 2023 -> Q1
		{Date: 738522, ParsedAmount: janAmount}, // Jan 2023 -> Q1
		{Date: 738554, ParsedAmount: febAmount}, // Feb 2023 -> Q1
	}

	rows, err := IntervalTotalRows(transactions, IntervalQuarter)
	if err != nil {
		t.Fatalf("IntervalTotalRows returned error: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("row count = %d, want 1 (all in Q1)", len(rows))
	}
	if rows[0].Key.Year != 2023 || rows[0].Key.Index != 1 {
		t.Fatalf("first row key = %+v, want {Year:2023 Index:1}", rows[0].Key)
	}
	expectedAmount, _ := money.Parse("13.75", 2)
	if rows[0].Amount.String() != expectedAmount.String() {
		t.Fatalf("Q1 amount = %q, want %q", rows[0].Amount.String(), expectedAmount.String())
	}

	// Test with month interval for multi-row sorting
	rows2, err := IntervalTotalRows(transactions, IntervalMonth)
	if err != nil {
		t.Fatalf("IntervalTotalRows(month) returned error: %v", err)
	}
	if len(rows2) != 3 {
		t.Fatalf("month row count = %d, want 3", len(rows2))
	}
	if rows2[0].Key.Index != 1 || rows2[1].Key.Index != 2 || rows2[2].Key.Index != 3 {
		t.Fatalf("month rows not sorted: indices = %d, %d, %d", rows2[0].Key.Index, rows2[1].Key.Index, rows2[2].Key.Index)
	}
}

func TestIntervalKeyLabelFormatsCorrectly(t *testing.T) {
	cases := []struct {
		key       IntervalKey
		interval  Interval
		wantLabel string
	}{
		{IntervalKey{Year: 2023, Index: 1}, IntervalMonth, "Jan"},
		{IntervalKey{Year: 2023, Index: 6}, IntervalMonth, "Jun"},
		{IntervalKey{Year: 2023, Index: 12}, IntervalMonth, "Dec"},
		{IntervalKey{Year: 2023, Index: 1}, IntervalQuarter, "q1"},
		{IntervalKey{Year: 2023, Index: 4}, IntervalQuarter, "q4"},
		{IntervalKey{Year: 2023, Index: 1}, IntervalHalfYear, "h1"},
		{IntervalKey{Year: 2023, Index: 2}, IntervalHalfYear, "h2"},
		{IntervalKey{Year: 2023, Index: 5}, IntervalWeek, "w05"},
		{IntervalKey{Year: 2023, Index: 52}, IntervalWeek, "w52"},
		{IntervalKey{Year: 2023, Index: 1}, IntervalYear, "2023"},
	}
	for _, tc := range cases {
		got := tc.key.Label(tc.interval)
		if got != tc.wantLabel {
			t.Errorf("IntervalKey{Year:%d, Index:%d}.Label(%v) = %q, want %q",
				tc.key.Year, tc.key.Index, tc.interval, got, tc.wantLabel)
		}
	}

	// Day label: ordinal 738522 = Jan 2, 2023 -> "Jan-02"
	dayKey, _ := intervalKeyFromOrdinal(738522, IntervalDay)
	if got := dayKey.Label(IntervalDay); got != "Jan-02" {
		t.Errorf("day label = %q, want %q", got, "Jan-02")
	}

	// Fortnight label: Index=1 starts at day 1 (Jan 1)
	fnKey := IntervalKey{Year: 2023, Index: 1}
	if got := fnKey.Label(IntervalFortnight); got != "Jan-01" {
		t.Errorf("fortnight label = %q, want %q", got, "Jan-01")
	}
	// Fortnight label: Index=2 starts at day 8 (Jan 8)
	fnKey2 := IntervalKey{Year: 2023, Index: 2}
	if got := fnKey2.Label(IntervalFortnight); got != "Jan-08" {
		t.Errorf("fortnight label = %q, want %q", got, "Jan-08")
	}
}
