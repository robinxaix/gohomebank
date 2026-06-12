package xhb

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

func TestLoadFileSummarizesMinimalXHB(t *testing.T) {
	book, err := LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	summary := book.Summary()
	if summary.Title != "Minimal Test Book" {
		t.Fatalf("Title = %q, want Minimal Test Book", summary.Title)
	}
	if summary.Accounts != 3 {
		t.Fatalf("Accounts = %d, want 3", summary.Accounts)
	}
	if summary.Transactions != 4 {
		t.Fatalf("Transactions = %d, want 4", summary.Transactions)
	}
	if summary.Categories != 2 {
		t.Fatalf("Categories = %d, want 2", summary.Categories)
	}
	if summary.Payees != 1 {
		t.Fatalf("Payees = %d, want 1", summary.Payees)
	}
	if summary.Tags != 1 {
		t.Fatalf("Tags = %d, want 1", summary.Tags)
	}
	if summary.Currencies != 3 {
		t.Fatalf("Currencies = %d, want 3", summary.Currencies)
	}
	if summary.BaseCurrency != "EUR" {
		t.Fatalf("BaseCurrency = %q, want EUR", summary.BaseCurrency)
	}

	if got := book.Accounts[0].Name; got != "Checking" {
		t.Fatalf("first account name = %q, want Checking", got)
	}
	if got := book.Transactions[0].Memo; got != "Groceries" {
		t.Fatalf("first transaction memo = %q, want Groceries", got)
	}
	if got := book.Accounts[0].InitialAmount.MinorUnits(); got != 10050 {
		t.Fatalf("first account initial minor units = %d, want 10050", got)
	}
	if got := book.Transactions[0].ParsedAmount.MinorUnits(); got != -4225 {
		t.Fatalf("first transaction amount minor units = %d, want -4225", got)
	}
	if len(book.Transactions[0].Splits) != 2 {
		t.Fatalf("first transaction splits length = %d, want 2", len(book.Transactions[0].Splits))
	}
	if got := book.Transactions[0].Splits[0].CategoryID; got != 1 {
		t.Fatalf("first transaction split category = %d, want 1", got)
	}
	if got := book.Transactions[0].Splits[0].ParsedAmount.MinorUnits(); got != -2000 {
		t.Fatalf("first transaction split amount minor units = %d, want -2000", got)
	}
	if got := book.Transactions[0].Splits[1].Memo; got != "Pantry" {
		t.Fatalf("second transaction split memo = %q, want Pantry", got)
	}
	if got := book.Accounts[2].InitialAmount.Scale(); got != 0 {
		t.Fatalf("JPY account initial scale = %d, want 0", got)
	}
	if got := book.Accounts[2].InitialAmount.MinorUnits(); got != 500 {
		t.Fatalf("JPY account initial minor units = %d, want 500", got)
	}
	if got := book.Transactions[2].ParsedAmount.Scale(); got != 0 {
		t.Fatalf("JPY transaction amount scale = %d, want 0", got)
	}
	if got := book.Transactions[2].ParsedAmount.MinorUnits(); got != 1250 {
		t.Fatalf("JPY transaction amount minor units = %d, want 1250", got)
	}
	if got := book.Transactions[3].ParsedAmount.Scale(); got != 2 {
		t.Fatalf("transfer source amount scale = %d, want 2", got)
	}
	if got := book.Transactions[3].ParsedAmount.MinorUnits(); got != -1050 {
		t.Fatalf("transfer source amount minor units = %d, want -1050", got)
	}
	if got := book.Transactions[3].ParsedXferAmount.Scale(); got != 0 {
		t.Fatalf("transfer destination amount scale = %d, want 0", got)
	}
	if got := book.Transactions[3].ParsedXferAmount.MinorUnits(); got != 1500 {
		t.Fatalf("transfer destination amount minor units = %d, want 1500", got)
	}
	if len(book.Groups) != 1 {
		t.Fatalf("Groups length = %d, want 1", len(book.Groups))
	}
	if got := book.Groups[0].Name; got != "Everyday" {
		t.Fatalf("first group name = %q, want Everyday", got)
	}
	if len(book.Favorites) != 1 {
		t.Fatalf("Favorites length = %d, want 1", len(book.Favorites))
	}
	if got := book.Favorites[0].Memo; got != "Groceries template" {
		t.Fatalf("first favorite memo = %q, want Groceries template", got)
	}
	if got := book.Favorites[0].ParsedAmount.MinorUnits(); got != -4225 {
		t.Fatalf("first favorite amount minor units = %d, want -4225", got)
	}
	if len(book.Favorites[0].Splits) != 2 {
		t.Fatalf("first favorite splits length = %d, want 2", len(book.Favorites[0].Splits))
	}
	if got := book.Favorites[0].Splits[1].ParsedAmount.MinorUnits(); got != -2225 {
		t.Fatalf("second favorite split amount minor units = %d, want -2225", got)
	}
	if len(book.Assignments) != 1 {
		t.Fatalf("Assignments length = %d, want 1", len(book.Assignments))
	}
	if got := book.Assignments[0].Search; got != "grocery" {
		t.Fatalf("first assignment search = %q, want grocery", got)
	}
	if got := book.Assignments[0].ParsedAmount.MinorUnits(); got != -4225 {
		t.Fatalf("first assignment amount minor units = %d, want -4225", got)
	}
	if len(book.Filters) != 1 {
		t.Fatalf("Filters length = %d, want 1", len(book.Filters))
	}
	if got := book.Filters[0].Name; got != "Groceries filter" {
		t.Fatalf("first filter name = %q, want Groceries filter", got)
	}
	if got := book.Filters[0].Groups["cat"]; got != "1|2" {
		t.Fatalf("first filter cat group = %q, want 1|2", got)
	}
}

func TestLoadFileParsesVehicleCategoryProperty(t *testing.T) {
	book, err := LoadFile(filepath.Join("..", "..", "testdata", "vehicle.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	if book.VehicleCategoryID != 3 {
		t.Fatalf("VehicleCategoryID = %d, want 3", book.VehicleCategoryID)
	}
}

func TestLoadFileSummarizesBundledHomeBankExample(t *testing.T) {
	book, err := LoadFile(filepath.Join("..", "..", "..", "data", "datas", "example.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	summary := book.Summary()
	if summary.Accounts != 8 {
		t.Fatalf("Accounts = %d, want 8", summary.Accounts)
	}
	if summary.Currencies != 4 {
		t.Fatalf("Currencies = %d, want 4", summary.Currencies)
	}
	if summary.BaseCurrency != "EUR" {
		t.Fatalf("BaseCurrency = %q, want EUR", summary.BaseCurrency)
	}
	if summary.Transactions == 0 {
		t.Fatal("Transactions = 0, want non-zero")
	}
	if summary.Categories == 0 {
		t.Fatal("Categories = 0, want non-zero")
	}
	if summary.Payees == 0 {
		t.Fatal("Payees = 0, want non-zero")
	}
	if got := book.Accounts[2].Name; got != "Japan account" {
		t.Fatalf("third account name = %q, want Japan account", got)
	}
	if got := book.Accounts[2].InitialAmount.Scale(); got != 0 {
		t.Fatalf("Japan account initial scale = %d, want 0", got)
	}
	if got := book.Accounts[2].InitialAmount.MinorUnits(); got != 500 {
		t.Fatalf("Japan account initial minor units = %d, want 500", got)
	}
	if len(book.Groups) != 3 {
		t.Fatalf("Groups length = %d, want 3", len(book.Groups))
	}
	if len(book.Favorites) != 18 {
		t.Fatalf("Favorites length = %d, want 18", len(book.Favorites))
	}
	if len(book.Assignments) != 2 {
		t.Fatalf("Assignments length = %d, want 2", len(book.Assignments))
	}
	splitTxn := firstSplitTransaction(book.Transactions)
	if splitTxn == nil {
		t.Fatal("no split transaction found in bundled example")
	}
	if len(splitTxn.Splits) != 2 {
		t.Fatalf("first bundled split transaction splits length = %d, want 2", len(splitTxn.Splits))
	}
	if got := splitTxn.Splits[0].ParsedAmount.MinorUnits(); got != -7000 {
		t.Fatalf("first bundled transaction split amount minor units = %d, want -7000", got)
	}
}

func firstSplitTransaction(transactions []model.Transaction) *model.Transaction {
	for i := range transactions {
		if len(transactions[i].Splits) > 0 {
			return &transactions[i]
		}
	}
	return nil
}

func TestWriteRoundTripsMinimalSummaryAndCoreFields(t *testing.T) {
	original, err := LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var buf bytes.Buffer
	if err := Write(&buf, original); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}

	roundTripped, err := Read(&buf)
	if err != nil {
		t.Fatalf("Read after Write returned error: %v", err)
	}

	if original.Summary() != roundTripped.Summary() {
		t.Fatalf("round-trip summary = %#v, want %#v", roundTripped.Summary(), original.Summary())
	}
	if got := roundTripped.Accounts[0].Initial; got != "100.50" {
		t.Fatalf("first account initial = %q, want 100.50", got)
	}
	if got := roundTripped.Categories[0].Name; got != "Food" {
		t.Fatalf("first category name = %q, want Food", got)
	}
	if got := roundTripped.Transactions[0].Amount; got != "-42.25" {
		t.Fatalf("first transaction amount = %q, want -42.25", got)
	}
	if got := roundTripped.Transactions[0].Tags; got != "errands" {
		t.Fatalf("first transaction tags = %q, want errands", got)
	}
	if got := roundTripped.Groups[0].Name; got != "Everyday" {
		t.Fatalf("round-tripped group name = %q, want Everyday", got)
	}
	if got := roundTripped.Favorites[0].Memo; got != "Groceries template" {
		t.Fatalf("round-tripped favorite memo = %q, want Groceries template", got)
	}
	if got := roundTripped.Assignments[0].Search; got != "grocery" {
		t.Fatalf("round-tripped assignment search = %q, want grocery", got)
	}
	if got := roundTripped.Filters[0].Groups["tag"]; got != "1|1" {
		t.Fatalf("round-tripped filter tag group = %q, want 1|1", got)
	}
	if len(roundTripped.Transactions[0].Splits) != 2 {
		t.Fatalf("round-tripped transaction splits length = %d, want 2", len(roundTripped.Transactions[0].Splits))
	}
	if got := roundTripped.Transactions[0].Splits[1].Memo; got != "Pantry" {
		t.Fatalf("round-tripped transaction split memo = %q, want Pantry", got)
	}
}

func TestWriteRegeneratesSplitFieldsFromStructuredRows(t *testing.T) {
	book, err := LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	book.Transactions[0].SplitCategory = "99"
	book.Transactions[0].SplitAmount = "99.99"
	book.Transactions[0].SplitMemo = "stale transaction split"
	book.Transactions[0].Splits[0].CategoryID = 2
	book.Transactions[0].Splits[0].Amount = "-99.00"
	book.Transactions[0].Splits[0].ParsedAmount = money.NewMinorUnits(-2000, 2)
	book.Transactions[0].Splits[0].Memo = "Fresh produce"

	book.Favorites[0].SplitCategory = "88"
	book.Favorites[0].SplitAmount = "88.88"
	book.Favorites[0].SplitMemo = "stale favorite split"
	book.Favorites[0].Splits[1].CategoryID = 1
	book.Favorites[0].Splits[1].Amount = "-88.25"
	book.Favorites[0].Splits[1].ParsedAmount = money.NewMinorUnits(-2225, 2)
	book.Favorites[0].Splits[1].Memo = "Fresh pantry"

	var buf bytes.Buffer
	if err := Write(&buf, book); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}
	output := buf.String()

	for _, stale := range []string{"99.99", "-99.00", "stale transaction split", "88.88", "-88.25", "stale favorite split"} {
		if strings.Contains(output, stale) {
			t.Fatalf("written XML retained stale split value %q:\n%s", stale, output)
		}
	}
	for _, want := range []string{
		`scat="2||2" samt="-20.00||-22.25" smem="Fresh produce||Pantry"`,
		`scat="1||1" samt="-20.00||-22.25" smem="Produce||Fresh pantry"`,
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("written XML missing regenerated split fields %q:\n%s", want, output)
		}
	}

	roundTripped, err := Read(strings.NewReader(output))
	if err != nil {
		t.Fatalf("Read after Write returned error: %v", err)
	}
	if got := roundTripped.Transactions[0].Splits[0].Memo; got != "Fresh produce" {
		t.Fatalf("round-tripped transaction split memo = %q, want Fresh produce", got)
	}
	if got := roundTripped.Favorites[0].Splits[1].Memo; got != "Fresh pantry" {
		t.Fatalf("round-tripped favorite split memo = %q, want Fresh pantry", got)
	}
}

func TestWriteRejectsSplitTotalsThatDoNotMatchParentAmount(t *testing.T) {
	book, err := LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Transactions[0].Splits[0].ParsedAmount = money.NewMinorUnits(-2100, 2)

	var buf bytes.Buffer
	err = Write(&buf, book)
	if err == nil {
		t.Fatal("Write returned nil error, want transaction split total mismatch error")
	}
	if !strings.Contains(err.Error(), "transaction") || !strings.Contains(err.Error(), "split total") {
		t.Fatalf("Write error = %q, want transaction split total mismatch", err.Error())
	}

	book, err = LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	book.Favorites[0].Splits[1].ParsedAmount = money.NewMinorUnits(-2125, 2)

	buf.Reset()
	err = Write(&buf, book)
	if err == nil {
		t.Fatal("Write returned nil error, want favorite split total mismatch error")
	}
	if !strings.Contains(err.Error(), "favorite") || !strings.Contains(err.Error(), "split total") {
		t.Fatalf("Write error = %q, want favorite split total mismatch", err.Error())
	}
}

func TestWriteDerivesMoneyFieldsFromParsedAmounts(t *testing.T) {
	book, err := LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	book.Accounts[0].Initial = "stale-initial"
	book.Accounts[0].InitialAmount = money.NewMinorUnits(12345, 2)
	book.Accounts[0].Minimum = "stale-minimum"
	book.Accounts[0].MinimumAmount = money.NewMinorUnits(1000, 2)
	book.Accounts[0].Maximum = "stale-maximum"
	book.Accounts[0].MaximumAmount = money.NewMinorUnits(99999, 2)

	book.Assignments[0].Amount = "stale-assignment"
	book.Assignments[0].ParsedAmount = money.NewMinorUnits(-1234, 2)

	book.Transactions[1].Amount = "stale-transaction"
	book.Transactions[1].ParsedAmount = money.NewMinorUnits(7654, 2)

	book.Transactions[3].XferAmount = "stale-destination"
	book.Transactions[3].ParsedXferAmount = money.NewMinorUnits(4321, 0)
	book.Transactions[3].Flags |= 0x10

	var buf bytes.Buffer
	if err := Write(&buf, book); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}
	output := buf.String()

	for _, stale := range []string{"stale-initial", "stale-minimum", "stale-maximum", "stale-assignment", "stale-transaction", "stale-destination"} {
		if strings.Contains(output, stale) {
			t.Fatalf("written XML retained stale amount value %q:\n%s", stale, output)
		}
	}
	for _, want := range []string{
		`initial="123.45"`,
		`minimum="10.00"`,
		`maximum="999.99"`,
		`amount="-12.34"`,
		`amount="76.54"`,
		`damt="4321"`,
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("written XML missing parsed amount field %q:\n%s", want, output)
		}
	}
}

func TestWriteOmitsAbsentZeroMoneyFieldsButWritesExplicitZero(t *testing.T) {
	book, err := LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var buf bytes.Buffer
	if err := Write(&buf, book); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}
	output := buf.String()
	// C only emits damt for advanced transfers (OF_ADVXFER 0x10), not for
	// simple internal transfers (OF_INTXFER 0x08). The transfer transaction in
	// minimal.xhb has flags=8 (OF_INTXFER only), so damt should not appear.
	// However, the C reader still reads damt from the file if present.
	// A non-advanced-transfer transaction should not have damt emitted.
	if strings.Contains(output, `damt="0`) {
		t.Fatalf("written XML added absent zero destination amount field:\n%s", output)
	}

	// When we explicitly set the advanced transfer flag, damt should be emitted.
	book.Transactions[3].XferAmount = "stale-destination"
	book.Transactions[3].ParsedXferAmount = money.NewMinorUnits(0, 0)
	book.Transactions[3].Flags |= 0x10 // OF_ADVXFER

	buf.Reset()
	if err := Write(&buf, book); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}
	output = buf.String()
	if strings.Contains(output, "stale-destination") {
		t.Fatalf("written XML retained stale explicit zero amount field:\n%s", output)
	}
	for _, want := range []string{`damt="0"`} {
		if !strings.Contains(output, want) {
			t.Fatalf("written XML missing explicit zero amount field %q:\n%s", want, output)
		}
	}
}

func TestWriteRoundTripsVehicleCategoryProperty(t *testing.T) {
	original, err := LoadFile(filepath.Join("..", "..", "testdata", "vehicle.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var buf bytes.Buffer
	if err := Write(&buf, original); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}

	roundTripped, err := Read(&buf)
	if err != nil {
		t.Fatalf("Read after Write returned error: %v", err)
	}
	if roundTripped.VehicleCategoryID != 3 {
		t.Fatalf("round-tripped VehicleCategoryID = %d, want 3", roundTripped.VehicleCategoryID)
	}
}

func TestWriteRoundTripsAutoScheduleProperties(t *testing.T) {
	original, err := Read(strings.NewReader(`<homebank v="1.3" d="050100">
<properties title="Auto Schedule Test Book" curr="1" auto_smode="2" auto_weekday="1" auto_nbmonths="3" auto_nbdays="10"/>
</homebank>
`))
	if err != nil {
		t.Fatalf("Read returned error: %v", err)
	}
	if original.AutoScheduleMode != 2 {
		t.Fatalf("AutoScheduleMode = %d, want 2", original.AutoScheduleMode)
	}
	if original.AutoScheduleWeekday != 1 {
		t.Fatalf("AutoScheduleWeekday = %d, want 1", original.AutoScheduleWeekday)
	}
	if original.AutoScheduleMonths != 3 {
		t.Fatalf("AutoScheduleMonths = %d, want 3", original.AutoScheduleMonths)
	}
	if original.AutoScheduleDays != 10 {
		t.Fatalf("AutoScheduleDays = %d, want 10", original.AutoScheduleDays)
	}

	var buf bytes.Buffer
	if err := Write(&buf, original); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}

	roundTripped, err := Read(&buf)
	if err != nil {
		t.Fatalf("Read after Write returned error: %v", err)
	}
	if roundTripped.AutoScheduleMode != 2 {
		t.Fatalf("round-tripped AutoScheduleMode = %d, want 2", roundTripped.AutoScheduleMode)
	}
	if roundTripped.AutoScheduleWeekday != 1 {
		t.Fatalf("round-tripped AutoScheduleWeekday = %d, want 1", roundTripped.AutoScheduleWeekday)
	}
	if roundTripped.AutoScheduleMonths != 3 {
		t.Fatalf("round-tripped AutoScheduleMonths = %d, want 3", roundTripped.AutoScheduleMonths)
	}
	if roundTripped.AutoScheduleDays != 10 {
		t.Fatalf("round-tripped AutoScheduleDays = %d, want 10", roundTripped.AutoScheduleDays)
	}
}

func TestWriteStreamingRoundTripsMinimalSummaryAndCoreFields(t *testing.T) {
	original, err := LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	var buf bytes.Buffer
	if err := WriteStreaming(&buf, original); err != nil {
		t.Fatalf("WriteStreaming returned error: %v", err)
	}

	roundTripped, err := Read(&buf)
	if err != nil {
		t.Fatalf("Read after WriteStreaming returned error: %v", err)
	}

	if original.Summary() != roundTripped.Summary() {
		t.Fatalf("round-trip summary = %#v, want %#v", roundTripped.Summary(), original.Summary())
	}
	if got := roundTripped.Accounts[0].Initial; got != "100.50" {
		t.Fatalf("first account initial = %q, want 100.50", got)
	}
	if got := roundTripped.Transactions[0].Amount; got != "-42.25" {
		t.Fatalf("first transaction amount = %q, want -42.25", got)
	}
	if got := roundTripped.Transactions[0].Tags; got != "errands" {
		t.Fatalf("first transaction tags = %q, want errands", got)
	}
}
