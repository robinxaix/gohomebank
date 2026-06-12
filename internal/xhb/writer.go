package xhb

import (
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

func WriteToString(book *model.Book) (string, error) {
	var buf writerBuffer
	err := Write(&buf, book)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

func WriteStreaming(w io.Writer, book *model.Book) error {
	if book == nil {
		return fmt.Errorf("cannot write nil book")
	}

	version := book.Version
	if version == "" {
		version = CurrentFileVersion
	}
	dataVersion := book.DataVersion
	if dataVersion == "" {
		dataVersion = CurrentDataVersion
	}

	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")

	if _, err := w.Write([]byte("<?xml version=\"1.0\"?>\n")); err != nil {
		return err
	}

	start := xml.StartElement{
		Name: xml.Name{Local: "homebank"},
		Attr: []xml.Attr{
			{Name: xml.Name{Local: "v"}, Value: version},
			{Name: xml.Name{Local: "d"}, Value: dataVersion},
		},
	}
	if err := encoder.EncodeToken(start); err != nil {
		return err
	}

	propertiesStart := buildPropertiesElement(book)
	if err := encoder.EncodeToken(propertiesStart); err != nil {
		return err
	}
	propertiesEnd := xml.EndElement{Name: xml.Name{Local: "properties"}}
	if err := encoder.EncodeToken(propertiesEnd); err != nil {
		return err
	}

	for _, currency := range book.Currencies {
		if err := encoder.EncodeElement(currency, buildCurrencyElement(currency)); err != nil {
			return err
		}
	}

	for _, group := range book.Groups {
		if err := encoder.EncodeElement(group, buildGroupElement(group)); err != nil {
			return err
		}
	}

	for _, account := range book.Accounts {
		if err := encoder.EncodeElement(account, buildAccountElement(account)); err != nil {
			return err
		}
	}

	for _, payee := range book.Payees {
		if err := encoder.EncodeElement(payee, buildPayeeElement(payee)); err != nil {
			return err
		}
	}

	for _, category := range book.Categories {
		if err := writeCategoryStreaming(encoder, category); err != nil {
			return err
		}
	}

	for _, tag := range book.Tags {
		if err := encoder.EncodeElement(tag, buildTagElement(tag)); err != nil {
			return err
		}
	}

	for _, assignment := range book.Assignments {
		if err := encoder.EncodeElement(assignment, buildAssignmentElement(assignment)); err != nil {
			return err
		}
	}

	for _, favorite := range book.Favorites {
		if err := encoder.EncodeElement(favorite, buildFavoriteElement(favorite)); err != nil {
			return err
		}
	}

	for _, transaction := range book.Transactions {
		if err := encoder.EncodeElement(transaction, buildTransactionElement(transaction)); err != nil {
			return err
		}
	}

	for _, filter := range book.Filters {
		if err := writeFilterStreaming(encoder, filter); err != nil {
			return err
		}
	}

	end := xml.EndElement{Name: xml.Name{Local: "homebank"}}
	if err := encoder.EncodeToken(end); err != nil {
		return err
	}

	return encoder.Flush()
}

func Write(w io.Writer, book *model.Book) error {
	if book == nil {
		return fmt.Errorf("cannot write nil book")
	}

	version := book.Version
	if version == "" {
		version = CurrentFileVersion
	}
	dataVersion := book.DataVersion
	if dataVersion == "" {
		dataVersion = CurrentDataVersion
	}

	if _, err := io.WriteString(w, "<?xml version=\"1.0\"?>\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "<homebank v=\"%s\" d=\"%s\">\n", escape(version), escape(dataVersion)); err != nil {
		return err
	}
	if err := writeProperties(w, book); err != nil {
		return err
	}
	for _, currency := range book.Currencies {
		if err := writeCurrency(w, currency); err != nil {
			return err
		}
	}
	for _, group := range book.Groups {
		if err := writeGroup(w, group); err != nil {
			return err
		}
	}
	for _, account := range book.Accounts {
		if err := writeAccount(w, account); err != nil {
			return err
		}
	}
	for _, payee := range book.Payees {
		if err := writePayee(w, payee); err != nil {
			return err
		}
	}
	for _, category := range book.Categories {
		if err := writeCategory(w, category); err != nil {
			return err
		}
	}
	for _, tag := range book.Tags {
		if err := writeTag(w, tag); err != nil {
			return err
		}
	}
	for _, assignment := range book.Assignments {
		if err := writeAssignment(w, assignment); err != nil {
			return err
		}
	}
	for _, favorite := range book.Favorites {
		if err := writeFavorite(w, favorite); err != nil {
			return err
		}
	}
	for _, transaction := range book.Transactions {
		if err := writeTransaction(w, transaction); err != nil {
			return err
		}
	}
	for _, filter := range book.Filters {
		if err := writeFilter(w, filter); err != nil {
			return err
		}
	}

	_, err := io.WriteString(w, "</homebank>\n")
	return err
}

func writeProperties(w io.Writer, book *model.Book) error {
	attrs := []xml.Attr{
		attrString("title", book.Title),
		attrInt("curr", book.BaseCurrencyID),
		attrInt("car_category", book.VehicleCategoryID),
		attrIntAlways("auto_smode", book.AutoScheduleMode),
		attrInt("auto_weekday", book.AutoScheduleWeekday),
		attrInt("auto_nbmonths", book.AutoScheduleMonths),
		attrInt("auto_nbdays", book.AutoScheduleDays),
		attrString("earnbyh", formatFloat(book.EarnByHour)),
	}
	return writeEmptyElement(w, "properties", attrs)
}

func writeCurrency(w io.Writer, currency model.Currency) error {
	return writeEmptyElement(w, "cur", []xml.Attr{
		attrInt("key", currency.Key),
		attrInt("flags", currency.Flags),
		attrString("iso", currency.ISOCode),
		attrString("name", currency.Name),
		attrString("symb", currency.Symbol),
		attrInt("syprf", currency.SymbolPrefix),
		attrString("dchar", currency.DecimalChar),
		attrString("gchar", currency.GroupingChar),
		attrInt("frac", currency.FractionDigits),
		attrString("rate", currency.Rate),
		attrIntAlways("mdate", currency.ModifiedDate),
	})
}

func writeGroup(w io.Writer, group model.Group) error {
	return writeEmptyElement(w, "grp", []xml.Attr{
		attrInt("key", group.Key),
		attrString("name", group.Name),
	})
}

func writeAccount(w io.Writer, account model.Account) error {
	return writeEmptyElement(w, "account", []xml.Attr{
		attrInt("key", account.Key),
		attrInt("flags", account.Flags),
		attrInt("pos", account.Position),
		attrInt("type", account.Type),
		attrInt("curr", account.CurrencyID),
		attrString("name", account.Name),
		attrString("number", account.Number),
		attrString("bankname", account.BankName),
		attrString("initial", amountText(account.InitialAmount, account.Initial)),
		attrString("minimum", amountText(account.MinimumAmount, account.Minimum)),
		attrString("maximum", amountText(account.MaximumAmount, account.Maximum)),
		attrInt("cheque1", account.ChequeStart),
		attrInt("cheque2", account.ChequeEnd),
		attrString("website", account.Website),
		attrString("notes", account.Notes),
		attrInt("tpl", account.TemplateID),
		attrInt("grp", account.GroupID),
		attrInt("ccday", account.CreditDay),
		attrInt("rdate", account.RemindDate),
	})
}

func writePayee(w io.Writer, payee model.Payee) error {
	return writeEmptyElement(w, "pay", []xml.Attr{
		attrInt("key", payee.Key),
		attrInt("flags", payee.Flags),
		attrString("name", payee.Name),
		attrInt("category", payee.CategoryID),
		attrInt("paymode", payee.Paymode),
		attrString("notes", payee.Notes),
	})
}

func writeCategory(w io.Writer, category model.Category) error {
	attrs := []xml.Attr{
		attrInt("key", category.Key),
		attrInt("parent", category.ParentID),
		attrInt("flags", category.Flags),
		attrString("name", category.Name),
	}

	keys := make([]int, 0, len(category.Budgets))
	for key := range category.Budgets {
		keys = append(keys, key)
	}
	sort.Ints(keys)
	for _, key := range keys {
		attrs = append(attrs, attrString(fmt.Sprintf("b%d", key), category.Budgets[key]))
	}

	return writeEmptyElement(w, "cat", attrs)
}

func writeTag(w io.Writer, tag model.Tag) error {
	return writeEmptyElement(w, "tag", []xml.Attr{
		attrInt("key", tag.Key),
		attrString("name", tag.Name),
	})
}

func writeAssignment(w io.Writer, assignment model.Assignment) error {
	return writeEmptyElement(w, "asg", []xml.Attr{
		attrInt("key", assignment.Key),
		attrInt("flags", assignment.Flags),
		attrInt("pos", assignment.Position),
		attrInt("field", assignment.Field),
		attrString("name", assignment.Search),
		attrString("notes", assignment.Notes),
		attrInt("payee", assignment.PayeeID),
		attrInt("category", assignment.CategoryID),
		attrInt("paymode", assignment.Paymode),
		attrString("amount", amountText(assignment.ParsedAmount, assignment.Amount)),
		attrString("tags", assignment.Tags),
	})
}

func writeFavorite(w io.Writer, favorite model.Favorite) error {
	if err := validateSplitTotal("favorite", favorite.ParsedAmount, favorite.Splits); err != nil {
		return err
	}
	splitCategory, splitAmount, splitMemo := splitFields(favorite.Splits, favorite.SplitCategory, favorite.SplitAmount, favorite.SplitMemo)
	attrs := []xml.Attr{
		attrInt("key", favorite.Key),
		attrString("amount", amountText(favorite.ParsedAmount, favorite.Amount)),
		attrInt("account", favorite.AccountID),
		attrInt("dst_account", favorite.DstAccountID),
		attrInt("paymode", favorite.Paymode),
		attrInt("grpflg", favorite.GroupFlags),
		attrInt("st", favorite.Status),
		attrInt("flags", favorite.Flags),
		attrInt("payee", favorite.PayeeID),
		attrInt("category", favorite.CategoryID),
		attrString("wording", favorite.Memo),
		attrString("info", favorite.Number),
		attrString("tags", favorite.Tags),
		attrInt("recflg", favorite.RecurrenceFlags),
		attrInt("nextdate", favorite.NextDate),
		attrInt("every", favorite.Every),
		attrInt("unit", favorite.Unit),
		attrInt("weekend", favorite.Weekend),
		attrInt("gap", favorite.DayGap),
		attrString("scat", splitCategory),
		attrString("samt", splitAmount),
		attrString("smem", splitMemo),
	}
	// Emit damt (destination amount) only for advanced transfers (OF_ADVXFER = 0x10).
	// The C application only writes damt when the advanced transfer flag is set.
	if favorite.Flags&0x10 != 0 {
		attrs = append(attrs, attrString("damt", amountText(favorite.ParsedXferAmount, favorite.XferAmount)))
	}
	if favorite.RecurrenceFlags&0x02 != 0 {
		attrs = append(attrs, attrInt("limit", favorite.Limit))
	}
	if favorite.RecurrenceFlags&0x04 != 0 {
		attrs = append(attrs, attrInt("ordn", favorite.Ordinal))
		attrs = append(attrs, attrInt("wkdy", favorite.Weekday))
	}
	return writeEmptyElement(w, "fav", attrs)
}

func writeTransaction(w io.Writer, transaction model.Transaction) error {
	if err := validateSplitTotal("transaction", transaction.ParsedAmount, transaction.Splits); err != nil {
		return err
	}
	splitCategory, splitAmount, splitMemo := splitFields(transaction.Splits, transaction.SplitCategory, transaction.SplitAmount, transaction.SplitMemo)
	attrs := []xml.Attr{
		attrInt("date", transaction.Date),
		attrString("amount", amountText(transaction.ParsedAmount, transaction.Amount)),
		attrInt("account", transaction.AccountID),
		attrInt("dst_account", transaction.DstAccountID),
		attrInt("paymode", transaction.Paymode),
		attrInt("grpflg", transaction.GroupFlags),
		attrInt("st", transaction.Status),
		attrInt("flags", transaction.Flags),
		attrInt("payee", transaction.PayeeID),
		attrInt("category", transaction.CategoryID),
		attrString("wording", transaction.Memo),
		attrString("info", transaction.Number),
		attrString("tags", transaction.Tags),
		attrInt("kxfer", transaction.XferID),
		attrString("scat", splitCategory),
		attrString("samt", splitAmount),
		attrString("smem", splitMemo),
	}
	// Emit damt (destination amount) only for advanced transfers (OF_ADVXFER = 0x10).
	// The C application only writes damt when the advanced transfer flag is set.
	if transaction.Flags&0x10 != 0 {
		attrs = append(attrs, attrString("damt", amountText(transaction.ParsedXferAmount, transaction.XferAmount)))
	}
	return writeEmptyElement(w, "ope", attrs)
}

func splitFields(splits []model.Split, fallbackCategory string, fallbackAmount string, fallbackMemo string) (string, string, string) {
	if len(splits) == 0 {
		return fallbackCategory, fallbackAmount, fallbackMemo
	}

	categories := make([]string, 0, len(splits))
	amounts := make([]string, 0, len(splits))
	memos := make([]string, 0, len(splits))
	for _, split := range splits {
		categories = append(categories, strconv.Itoa(split.CategoryID))
		amounts = append(amounts, splitAmountText(split))
		memos = append(memos, split.Memo)
	}

	return strings.Join(categories, "||"), strings.Join(amounts, "||"), strings.Join(memos, "||")
}

func splitAmountText(split model.Split) string {
	return amountText(split.ParsedAmount, split.Amount)
}

func amountText(amount money.Amount, fallback string) string {
	if fallback != "" || amount.MinorUnits() != 0 {
		return amount.String()
	}
	return "0"
}

func validateSplitTotal(kind string, parent money.Amount, splits []model.Split) error {
	if len(splits) == 0 {
		return nil
	}

	total := money.NewMinorUnits(0, parent.Scale())
	for index, split := range splits {
		amount, err := splitAmountForValidation(split, parent.Scale())
		if err != nil {
			return fmt.Errorf("%s split %d amount: %w", kind, index+1, err)
		}
		total, err = total.Add(amount)
		if err != nil {
			return fmt.Errorf("%s split %d amount: %w", kind, index+1, err)
		}
	}

	if total.Scale() != parent.Scale() || total.MinorUnits() != parent.MinorUnits() {
		return fmt.Errorf("%s split total %s does not match parent amount %s", kind, total.String(), parent.String())
	}
	return nil
}

func splitAmountForValidation(split model.Split, scale int) (money.Amount, error) {
	if split.ParsedAmount.MinorUnits() != 0 {
		return split.ParsedAmount, nil
	}
	return money.Parse(split.Amount, scale)
}

func writeFilter(w io.Writer, filter model.Filter) error {
	attrs := []xml.Attr{
		attrInt("key", filter.Key),
	}
	for _, key := range []string{"dat", "acc", "pay", "cat", "tag", "txt", "amt", "mod", "sta", "typ"} {
		attrs = append(attrs, attrString(key, filter.Groups[key]))
	}
	attrs = append(attrs, attrString("name", filter.Name))
	return writeEmptyElement(w, "flt", attrs)
}

func writeEmptyElement(w io.Writer, name string, attrs []xml.Attr) error {
	if _, err := fmt.Fprintf(w, "<%s", name); err != nil {
		return err
	}
	for _, attr := range attrs {
		if attr.Value == "" {
			continue
		}
		if _, err := fmt.Fprintf(w, " %s=\"%s\"", attr.Name.Local, escape(attr.Value)); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, "/>\n")
	return err
}

func attrString(name string, value string) xml.Attr {
	return xml.Attr{Name: xml.Name{Local: name}, Value: value}
}

func attrInt(name string, value int) xml.Attr {
	if value == 0 {
		return attrString(name, "")
	}
	return attrString(name, fmt.Sprintf("%d", value))
}

func attrIntAlways(name string, value int) xml.Attr {
	return attrString(name, fmt.Sprintf("%d", value))
}

func formatFloat(value float64) string {
	return fmt.Sprintf("%.16g", value)
}

func escape(value string) string {
	var buf writerBuffer
	xml.EscapeText(&buf, []byte(value))
	return buf.String()
}

type writerBuffer struct {
	data []byte
}

func (b *writerBuffer) Write(data []byte) (int, error) {
	b.data = append(b.data, data...)
	return len(data), nil
}

func (b *writerBuffer) String() string {
	return string(b.data)
}

func buildPropertiesElement(book *model.Book) xml.StartElement {
	return xml.StartElement{
		Name: xml.Name{Local: "properties"},
		Attr: []xml.Attr{
			attrString("title", book.Title),
			attrInt("curr", book.BaseCurrencyID),
			attrInt("car_category", book.VehicleCategoryID),
			attrIntAlways("auto_smode", book.AutoScheduleMode),
			attrInt("auto_weekday", book.AutoScheduleWeekday),
			attrInt("auto_nbmonths", book.AutoScheduleMonths),
			attrInt("auto_nbdays", book.AutoScheduleDays),
			attrString("earnbyh", formatFloat(book.EarnByHour)),
		},
	}
}

func buildCurrencyElement(currency model.Currency) xml.StartElement {
	return xml.StartElement{
		Name: xml.Name{Local: "cur"},
		Attr: []xml.Attr{
			attrInt("key", currency.Key),
			attrInt("flags", currency.Flags),
			attrString("iso", currency.ISOCode),
			attrString("name", currency.Name),
			attrString("symb", currency.Symbol),
			attrInt("syprf", currency.SymbolPrefix),
			attrString("dchar", currency.DecimalChar),
			attrString("gchar", currency.GroupingChar),
			attrInt("frac", currency.FractionDigits),
			attrString("rate", currency.Rate),
			attrIntAlways("mdate", currency.ModifiedDate),
		},
	}
}

func buildGroupElement(group model.Group) xml.StartElement {
	return xml.StartElement{
		Name: xml.Name{Local: "grp"},
		Attr: []xml.Attr{
			attrInt("key", group.Key),
			attrString("name", group.Name),
		},
	}
}

func buildAccountElement(account model.Account) xml.StartElement {
	return xml.StartElement{
		Name: xml.Name{Local: "account"},
		Attr: []xml.Attr{
			attrInt("key", account.Key),
			attrInt("flags", account.Flags),
			attrInt("pos", account.Position),
			attrInt("type", account.Type),
			attrInt("curr", account.CurrencyID),
			attrString("name", account.Name),
			attrString("number", account.Number),
			attrString("bankname", account.BankName),
			attrString("initial", amountText(account.InitialAmount, account.Initial)),
			attrString("minimum", amountText(account.MinimumAmount, account.Minimum)),
			attrString("maximum", amountText(account.MaximumAmount, account.Maximum)),
			attrInt("cheque1", account.ChequeStart),
			attrInt("cheque2", account.ChequeEnd),
			attrString("website", account.Website),
			attrString("notes", account.Notes),
			attrInt("tpl", account.TemplateID),
			attrInt("grp", account.GroupID),
			attrInt("ccday", account.CreditDay),
			attrInt("rdate", account.RemindDate),
		},
	}
}

func buildPayeeElement(payee model.Payee) xml.StartElement {
	return xml.StartElement{
		Name: xml.Name{Local: "pay"},
		Attr: []xml.Attr{
			attrInt("key", payee.Key),
			attrInt("flags", payee.Flags),
			attrString("name", payee.Name),
			attrInt("category", payee.CategoryID),
			attrInt("paymode", payee.Paymode),
			attrString("notes", payee.Notes),
		},
	}
}

func buildCategoryElement(category model.Category) xml.StartElement {
	attrs := []xml.Attr{
		attrInt("key", category.Key),
		attrInt("parent", category.ParentID),
		attrInt("flags", category.Flags),
		attrString("name", category.Name),
	}

	keys := make([]int, 0, len(category.Budgets))
	for key := range category.Budgets {
		keys = append(keys, key)
	}
	sort.Ints(keys)
	for _, key := range keys {
		attrs = append(attrs, attrString(fmt.Sprintf("b%d", key), category.Budgets[key]))
	}

	return xml.StartElement{
		Name: xml.Name{Local: "cat"},
		Attr: attrs,
	}
}

func buildTagElement(tag model.Tag) xml.StartElement {
	return xml.StartElement{
		Name: xml.Name{Local: "tag"},
		Attr: []xml.Attr{
			attrInt("key", tag.Key),
			attrString("name", tag.Name),
		},
	}
}

func buildAssignmentElement(assignment model.Assignment) xml.StartElement {
	return xml.StartElement{
		Name: xml.Name{Local: "asg"},
		Attr: []xml.Attr{
			attrInt("key", assignment.Key),
			attrInt("flags", assignment.Flags),
			attrInt("pos", assignment.Position),
			attrInt("field", assignment.Field),
			attrString("name", assignment.Search),
			attrString("notes", assignment.Notes),
			attrInt("payee", assignment.PayeeID),
			attrInt("category", assignment.CategoryID),
			attrInt("paymode", assignment.Paymode),
			attrString("amount", amountText(assignment.ParsedAmount, assignment.Amount)),
			attrString("tags", assignment.Tags),
		},
	}
}

func buildFavoriteElement(favorite model.Favorite) xml.StartElement {
	attrs := []xml.Attr{
		attrInt("key", favorite.Key),
		attrString("amount", amountText(favorite.ParsedAmount, favorite.Amount)),
		attrInt("account", favorite.AccountID),
		attrInt("dst_account", favorite.DstAccountID),
		attrInt("paymode", favorite.Paymode),
		attrInt("grpflg", favorite.GroupFlags),
		attrInt("st", favorite.Status),
		attrInt("flags", favorite.Flags),
		attrInt("payee", favorite.PayeeID),
		attrInt("category", favorite.CategoryID),
		attrString("wording", favorite.Memo),
		attrString("info", favorite.Number),
		attrString("tags", favorite.Tags),
		attrInt("recflg", favorite.RecurrenceFlags),
		attrInt("nextdate", favorite.NextDate),
		attrInt("every", favorite.Every),
		attrInt("unit", favorite.Unit),
		attrInt("weekend", favorite.Weekend),
		attrInt("gap", favorite.DayGap),
	}

	splitCategory, splitAmount, splitMemo := splitFields(favorite.Splits, favorite.SplitCategory, favorite.SplitAmount, favorite.SplitMemo)
	attrs = append(attrs, attrString("scat", splitCategory))
	attrs = append(attrs, attrString("samt", splitAmount))
	attrs = append(attrs, attrString("smem", splitMemo))

	if favorite.Flags&0x10 != 0 {
		attrs = append(attrs, attrString("damt", amountText(favorite.ParsedXferAmount, favorite.XferAmount)))
	}
	if favorite.RecurrenceFlags&0x02 != 0 {
		attrs = append(attrs, attrInt("limit", favorite.Limit))
	}
	if favorite.RecurrenceFlags&0x04 != 0 {
		attrs = append(attrs, attrInt("ordn", favorite.Ordinal))
		attrs = append(attrs, attrInt("wkdy", favorite.Weekday))
	}

	return xml.StartElement{
		Name: xml.Name{Local: "fav"},
		Attr: attrs,
	}
}

func buildTransactionElement(transaction model.Transaction) xml.StartElement {
	attrs := []xml.Attr{
		attrInt("date", transaction.Date),
		attrString("amount", amountText(transaction.ParsedAmount, transaction.Amount)),
		attrInt("account", transaction.AccountID),
		attrInt("dst_account", transaction.DstAccountID),
		attrInt("paymode", transaction.Paymode),
		attrInt("grpflg", transaction.GroupFlags),
		attrInt("st", transaction.Status),
		attrInt("flags", transaction.Flags),
		attrInt("payee", transaction.PayeeID),
		attrInt("category", transaction.CategoryID),
		attrString("wording", transaction.Memo),
		attrString("info", transaction.Number),
		attrString("tags", transaction.Tags),
		attrInt("kxfer", transaction.XferID),
	}

	splitCategory, splitAmount, splitMemo := splitFields(transaction.Splits, transaction.SplitCategory, transaction.SplitAmount, transaction.SplitMemo)
	attrs = append(attrs, attrString("scat", splitCategory))
	attrs = append(attrs, attrString("samt", splitAmount))
	attrs = append(attrs, attrString("smem", splitMemo))

	if transaction.Flags&0x10 != 0 {
		attrs = append(attrs, attrString("damt", amountText(transaction.ParsedXferAmount, transaction.XferAmount)))
	}

	return xml.StartElement{
		Name: xml.Name{Local: "ope"},
		Attr: attrs,
	}
}

func buildFilterElement(filter model.Filter) xml.StartElement {
	attrs := []xml.Attr{
		attrInt("key", filter.Key),
	}
	for _, key := range []string{"dat", "acc", "pay", "cat", "tag", "txt", "amt", "mod", "sta", "typ"} {
		attrs = append(attrs, attrString(key, filter.Groups[key]))
	}
	attrs = append(attrs, attrString("name", filter.Name))
	return xml.StartElement{
		Name: xml.Name{Local: "flt"},
		Attr: attrs,
	}
}

func writeCategoryStreaming(encoder *xml.Encoder, category model.Category) error {
	start := buildCategoryElement(category)
	if err := encoder.EncodeToken(start); err != nil {
		return err
	}
	end := xml.EndElement{Name: xml.Name{Local: "cat"}}
	return encoder.EncodeToken(end)
}

func writeFilterStreaming(encoder *xml.Encoder, filter model.Filter) error {
	start := buildFilterElement(filter)
	if err := encoder.EncodeToken(start); err != nil {
		return err
	}
	end := xml.EndElement{Name: xml.Name{Local: "flt"}}
	return encoder.EncodeToken(end)
}
