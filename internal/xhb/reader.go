package xhb

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
	"github.com/robinxaix/gohomebank/internal/upgrade"
)

func LoadFile(path string) (*model.Book, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return Read(file)
}

// LoadFileUpgraded loads an .xhb file and applies version upgrade logic.
// Returns the book and a report of what upgrades were applied.
// Returns an error if the file version is newer than supported.
func LoadFileUpgraded(path string) (*model.Book, *upgrade.Result, error) {
	book, err := LoadFile(path)
	if err != nil {
		return nil, nil, err
	}
	result, err := upgrade.Apply(book)
	if err != nil {
		return nil, nil, err
	}
	return book, result, nil
}

func LoadString(content string) (*model.Book, *upgrade.Result, error) {
	book, err := Read(strings.NewReader(content))
	if err != nil {
		return nil, nil, err
	}
	result, err := upgrade.Apply(book)
	if err != nil {
		return nil, nil, err
	}
	return book, result, nil
}

func Read(r io.Reader) (*model.Book, error) {
	decoder := xml.NewDecoder(r)
	book := &model.Book{}
	ctx := newReadContext(decoder)

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			postProcessTags(book)
			return book, nil
		}
		if err != nil {
			return nil, err
		}

		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}

		attrs := attrMap(start.Attr)
		switch start.Name.Local {
		case "homebank":
			book.Version = attrs["v"]
			book.DataVersion = attrs["d"]
		case "properties":
			book.Title = attrs["title"]
			book.BaseCurrencyID = intAttr(attrs, "curr")
			book.VehicleCategoryID = intAttr(attrs, "car_category")
			book.AutoScheduleMode = intAttr(attrs, "auto_smode")
			book.AutoScheduleWeekday = intAttr(attrs, "auto_weekday")
			book.AutoScheduleMonths = intAttr(attrs, "auto_nbmonths")
			book.AutoScheduleDays = intAttr(attrs, "auto_nbdays")
			book.EarnByHour = floatAttr(attrs, "earnbyh")
		case "cur":
			currency := parseCurrency(attrs)
			book.Currencies = append(book.Currencies, currency)
			ctx.currencyScales[currency.Key] = currency.FractionDigits
		case "grp":
			book.Groups = append(book.Groups, parseGroup(attrs))
		case "account":
			account := parseAccount(attrs, ctx.currencyScale(intAttr(attrs, "curr")))
			book.Accounts = append(book.Accounts, account)
			ctx.accountCurrencyIDs[account.Key] = account.CurrencyID
		case "pay":
			book.Payees = append(book.Payees, parsePayee(attrs))
		case "cat":
			book.Categories = append(book.Categories, parseCategory(attrs))
		case "tag":
			book.Tags = append(book.Tags, parseTag(attrs))
		case "asg":
			book.Assignments = append(book.Assignments, parseAssignment(attrs))
		case "fav":
			accountID := intAttr(attrs, "account")
			sourceScale := ctx.transactionScale(accountID)
			destinationScale := ctx.destinationTransactionScale(intAttr(attrs, "dst_account"), sourceScale)
			book.Favorites = append(book.Favorites, parseFavorite(attrs, sourceScale, destinationScale))
		case "ope":
			accountID := intAttr(attrs, "account")
			sourceScale := ctx.transactionScale(accountID)
			destinationScale := ctx.destinationTransactionScale(intAttr(attrs, "dst_account"), sourceScale)
			book.Transactions = append(book.Transactions, parseTransaction(attrs, sourceScale, destinationScale))
		case "flt":
			book.Filters = append(book.Filters, parseFilter(attrs))
		}
	}
}

type readContext struct {
	currencyScales     map[int]int
	accountCurrencyIDs map[int]int
}

func newReadContext(decoder *xml.Decoder) *readContext {
	return &readContext{
		currencyScales:     map[int]int{},
		accountCurrencyIDs: map[int]int{},
	}
}

func (ctx *readContext) currencyScale(currencyID int) int {
	scale, ok := ctx.currencyScales[currencyID]
	if !ok {
		return 2
	}
	return scale
}

func (ctx *readContext) transactionScale(accountID int) int {
	return ctx.currencyScale(ctx.accountCurrencyIDs[accountID])
}

func (ctx *readContext) destinationTransactionScale(accountID int, fallbackScale int) int {
	if accountID == 0 {
		return fallbackScale
	}
	currencyID, ok := ctx.accountCurrencyIDs[accountID]
	if !ok {
		return fallbackScale
	}
	return ctx.currencyScale(currencyID)
}

func attrMap(attrs []xml.Attr) map[string]string {
	out := make(map[string]string, len(attrs))
	for _, attr := range attrs {
		out[attr.Name.Local] = nullToEmpty(attr.Value)
	}
	return out
}

func nullToEmpty(value string) string {
	if value == "(null)" {
		return ""
	}
	return value
}

func intAttr(attrs map[string]string, name string) int {
	value := strings.TrimSpace(attrs[name])
	if value == "" {
		return 0
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func floatAttr(attrs map[string]string, name string) float64 {
	value := strings.TrimSpace(attrs[name])
	if value == "" {
		return 0
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return parsed
}

func parseCurrency(attrs map[string]string) model.Currency {
	return model.Currency{
		Key:            intAttr(attrs, "key"),
		Flags:          intAttr(attrs, "flags"),
		ISOCode:        attrs["iso"],
		Name:           attrs["name"],
		Symbol:         attrs["symb"],
		SymbolPrefix:   intAttr(attrs, "syprf"),
		DecimalChar:    attrs["dchar"],
		GroupingChar:   attrs["gchar"],
		FractionDigits: intAttr(attrs, "frac"),
		Rate:           attrs["rate"],
		ModifiedDate:   intAttr(attrs, "mdate"),
	}
}

func parseGroup(attrs map[string]string) model.Group {
	return model.Group{
		Key:  intAttr(attrs, "key"),
		Name: attrs["name"],
	}
}

func parseAccount(attrs map[string]string, scale int) model.Account {
	return model.Account{
		Key:           intAttr(attrs, "key"),
		Flags:         intAttr(attrs, "flags"),
		Position:      intAttr(attrs, "pos"),
		Type:          intAttr(attrs, "type"),
		CurrencyID:    intAttr(attrs, "curr"),
		Name:          attrs["name"],
		Number:        attrs["number"],
		BankName:      attrs["bankname"],
		Initial:       attrs["initial"],
		InitialAmount: parseMoney(attrs["initial"], scale),
		Minimum:       attrs["minimum"],
		MinimumAmount: parseMoney(attrs["minimum"], scale),
		Maximum:       attrs["maximum"],
		MaximumAmount: parseMoney(attrs["maximum"], scale),
		ChequeStart:   intAttr(attrs, "cheque1"),
		ChequeEnd:     intAttr(attrs, "cheque2"),
		Website:       attrs["website"],
		Notes:         attrs["notes"],
		TemplateID:    intAttr(attrs, "tpl"),
		GroupID:       intAttr(attrs, "grp"),
		CreditDay:     intAttr(attrs, "ccday"),
		RemindDate:    intAttr(attrs, "rdate"),
	}
}

func parsePayee(attrs map[string]string) model.Payee {
	return model.Payee{
		Key:        intAttr(attrs, "key"),
		Flags:      intAttr(attrs, "flags"),
		Name:       attrs["name"],
		CategoryID: intAttr(attrs, "category"),
		Paymode:    intAttr(attrs, "paymode"),
		Notes:      attrs["notes"],
	}
}

func parseCategory(attrs map[string]string) model.Category {
	category := model.Category{
		Key:      intAttr(attrs, "key"),
		ParentID: intAttr(attrs, "parent"),
		Flags:    intAttr(attrs, "flags"),
		Name:     attrs["name"],
		Budgets:  map[int]string{},
	}

	for i := 0; i <= 12; i++ {
		key := fmt.Sprintf("b%d", i)
		if attrs[key] != "" {
			category.Budgets[i] = attrs[key]
		}
	}

	return category
}

func parseTag(attrs map[string]string) model.Tag {
	return model.Tag{
		Key:  intAttr(attrs, "key"),
		Name: attrs["name"],
	}
}

func parseAssignment(attrs map[string]string) model.Assignment {
	return model.Assignment{
		Key:          intAttr(attrs, "key"),
		Flags:        intAttr(attrs, "flags"),
		Position:     intAttr(attrs, "pos"),
		Field:        intAttr(attrs, "field"),
		Search:       attrs["name"],
		Notes:        attrs["notes"],
		PayeeID:      intAttr(attrs, "payee"),
		CategoryID:   intAttr(attrs, "category"),
		Paymode:      intAttr(attrs, "paymode"),
		Amount:       attrs["amount"],
		ParsedAmount: parseMoney(attrs["amount"], 2),
		Tags:         attrs["tags"],
	}
}

func parseFavorite(attrs map[string]string, sourceScale int, destinationScale int) model.Favorite {
	return model.Favorite{
		Key:              intAttr(attrs, "key"),
		Amount:           attrs["amount"],
		ParsedAmount:     parseMoney(attrs["amount"], sourceScale),
		AccountID:        intAttr(attrs, "account"),
		XferAmount:       attrs["damt"],
		ParsedXferAmount: parseMoney(attrs["damt"], destinationScale),
		DstAccountID:     intAttr(attrs, "dst_account"),
		Paymode:          intAttr(attrs, "paymode"),
		GroupFlags:       intAttr(attrs, "grpflg"),
		Status:           intAttr(attrs, "st"),
		Flags:            intAttr(attrs, "flags"),
		PayeeID:          intAttr(attrs, "payee"),
		CategoryID:       intAttr(attrs, "category"),
		Memo:             attrs["wording"],
		Number:           attrs["info"],
		Tags:             attrs["tags"],
		RecurrenceFlags:  intAttr(attrs, "recflg"),
		NextDate:         intAttr(attrs, "nextdate"),
		Every:            intAttr(attrs, "every"),
		Unit:             intAttr(attrs, "unit"),
		Limit:            intAttr(attrs, "limit"),
		Weekend:          intAttr(attrs, "weekend"),
		DayGap:           intAttr(attrs, "gap"),
		Ordinal:          intAttr(attrs, "ordn"),
		Weekday:          intAttr(attrs, "wkdy"),
		SplitCategory:    attrs["scat"],
		SplitAmount:      attrs["samt"],
		SplitMemo:        attrs["smem"],
		Splits:           parseSplits(attrs["scat"], attrs["samt"], attrs["smem"], sourceScale),
	}
}

func parseTransaction(attrs map[string]string, sourceScale int, destinationScale int) model.Transaction {
	return model.Transaction{
		Date:             intAttr(attrs, "date"),
		Amount:           attrs["amount"],
		ParsedAmount:     parseMoney(attrs["amount"], sourceScale),
		AccountID:        intAttr(attrs, "account"),
		XferAmount:       attrs["damt"],
		ParsedXferAmount: parseMoney(attrs["damt"], destinationScale),
		DstAccountID:     intAttr(attrs, "dst_account"),
		Paymode:          intAttr(attrs, "paymode"),
		GroupFlags:       intAttr(attrs, "grpflg"),
		Status:           intAttr(attrs, "st"),
		Flags:            intAttr(attrs, "flags"),
		PayeeID:          intAttr(attrs, "payee"),
		CategoryID:       intAttr(attrs, "category"),
		Memo:             attrs["wording"],
		Number:           attrs["info"],
		Tags:             attrs["tags"],
		XferID:           intAttr(attrs, "kxfer"),
		SplitCategory:    attrs["scat"],
		SplitAmount:      attrs["samt"],
		SplitMemo:        attrs["smem"],
		Splits:           parseSplits(attrs["scat"], attrs["samt"], attrs["smem"], sourceScale),
	}
}

func parseFilter(attrs map[string]string) model.Filter {
	filter := model.Filter{
		Key:    intAttr(attrs, "key"),
		Name:   attrs["name"],
		Groups: map[string]string{},
	}

	for _, key := range []string{"dat", "acc", "pay", "cat", "tag", "txt", "amt", "mod", "sta", "typ"} {
		if attrs[key] != "" {
			filter.Groups[key] = attrs[key]
		}
	}

	return filter
}

func parseSplits(categories string, amounts string, memos string, scale int) []model.Split {
	if categories == "" && amounts == "" && memos == "" {
		return nil
	}

	categoryParts := strings.Split(categories, "||")
	amountParts := strings.Split(amounts, "||")
	memoParts := strings.Split(memos, "||")
	if len(categoryParts) != len(amountParts) || len(amountParts) != len(memoParts) {
		return nil
	}

	splits := make([]model.Split, 0, len(amountParts))
	for i := range amountParts {
		splits = append(splits, model.Split{
			CategoryID:   parseInt(categoryParts[i]),
			Amount:       amountParts[i],
			ParsedAmount: parseMoney(amountParts[i], scale),
			Memo:         memoParts[i],
			Position:     i + 1, // 1-based position
		})
	}
	return splits
}

func parseMoney(value string, scale int) money.Amount {
	if strings.TrimSpace(value) == "" {
		return money.NewMinorUnits(0, scale)
	}
	amount, err := money.Parse(value, scale)
	if err != nil {
		return money.NewMinorUnits(0, scale)
	}
	return amount
}

func parseInt(value string) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0
	}
	return parsed
}

// postProcessTags converts Tags string fields to TagIDs for all entities in the book.
// This is called after parsing to ensure tag IDs are available for programmatic access.
func postProcessTags(book *model.Book) {
	// Delegate to the model's public method
	book.ParseAllTagStrings()
	// Calculate usage counts after tags are parsed
	book.CountUsage()
}
