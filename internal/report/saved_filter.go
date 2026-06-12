package report

import (
	"strconv"
	"strings"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

// SavedFilterFromTransactionFilter converts a TransactionFilter back to a model.Filter
// for saving to file. This is the inverse operation of TransactionFilterFromSavedWithAmountScale.
func SavedFilterFromTransactionFilter(filter TransactionFilter, book *model.Book) model.Filter {
	saved := model.Filter{
		Groups: make(map[string]string),
	}

	// Account IDs
	if len(filter.AccountIDs) > 0 {
		saved.Groups["acc"] = savedFilterPositiveInts(filter.AccountIDs)
	}

	// Payee IDs
	if len(filter.PayeeIDs) > 0 {
		saved.Groups["pay"] = savedFilterPositiveInts(filter.PayeeIDs)
	}

	// Category IDs
	if len(filter.CategoryIDs) > 0 {
		saved.Groups["cat"] = savedFilterPositiveInts(filter.CategoryIDs)
	}

	// Tag IDs (already IDs, just encode directly)
	if len(filter.TagIDs) > 0 {
		saved.Groups["tag"] = savedFilterPositiveInts(filter.TagIDs)
	}

	// Paymodes
	if len(filter.Paymodes) > 0 {
		saved.Groups["mod"] = savedFilterPositiveInts(filter.Paymodes)
	}

	// Statuses (as flag array)
	if len(filter.Statuses) > 0 {
		saved.Groups["sta"] = savedFilterStatusFlags(filter.Statuses)
	}

	// Date range
	if filter.MinDate != 0 || filter.MaxDate != 0 {
		saved.Groups["dat"] = savedFilterDateRange(filter.MinDate, filter.MaxDate)
	}

	// Amount range
	if amountFilterSet(filter.MinAmount) || amountFilterSet(filter.MaxAmount) {
		scale := 2
		if len(filter.AccountIDs) == 1 {
			if s, ok := accountCurrencyScale(book, filter.AccountIDs[0]); ok {
				scale = s
			}
		}
		saved.Groups["amt"] = savedFilterAmountRange(filter.MinAmount, filter.MaxAmount, scale)
	}

	// Text search
	if filter.Text != "" {
		saved.Groups["txt"] = savedFilterText(filter.Text)
	}

	// Type flags
	if typeFilterSet(filter) {
		saved.Groups["typ"] = savedFilterTypeFlags(filter)
	}

	return saved
}

// savedFilterPositiveInts encodes a list of positive integers as "1|a,b,c".
func savedFilterPositiveInts(values []int) string {
	if len(values) == 0 {
		return ""
	}
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.Itoa(v)
	}
	return "1|" + strings.Join(parts, ",")
}

// savedFilterTagKeys converts tag names to keys and encodes them.
func savedFilterTagKeys(names []string, book *model.Book) string {
	if book == nil {
		return ""
	}
	nameToKey := map[string]int{}
	for _, tag := range book.Tags {
		nameToKey[tag.Name] = tag.Key
	}
	keys := make([]int, 0, len(names))
	for _, name := range names {
		if key, ok := nameToKey[name]; ok {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return ""
	}
	return savedFilterPositiveInts(keys)
}

// savedFilterStatusFlags encodes statuses as "1|0,1,0" where each position is a status.
func savedFilterStatusFlags(statuses []int) string {
	if len(statuses) == 0 {
		return ""
	}
	// Find max status to determine array size
	maxStatus := 0
	for _, s := range statuses {
		if s > maxStatus {
			maxStatus = s
		}
	}
	if maxStatus == 0 {
		return ""
	}
	flags := make([]string, maxStatus+1)
	for i := range flags {
		flags[i] = "0"
	}
	for _, s := range statuses {
		flags[s] = "1"
	}
	return "1|" + strings.Join(flags, ",")
}

// savedFilterDateRange encodes a date range as "1|min,max".
// This matches the format expected by customDateRange after activePayload strips the prefix.
func savedFilterDateRange(minDate, maxDate int) string {
	if minDate == 0 && maxDate == 0 {
		return ""
	}
	minStr := "0"
	maxStr := "0"
	if minDate != 0 {
		minStr = strconv.Itoa(minDate)
	}
	if maxDate != 0 {
		maxStr = strconv.Itoa(maxDate)
	}
	return "1|" + minStr + "," + maxStr
}

// savedFilterAmountRange encodes an amount range as "1|min,max".
// This matches the format expected by amountRange after activePayload strips the prefix.
func savedFilterAmountRange(minAmount, maxAmount money.Amount, scale int) string {
	minStr := ""
	maxStr := ""
	if amountFilterSet(minAmount) {
		minStr = minAmount.String()
	}
	if amountFilterSet(maxAmount) {
		maxStr = maxAmount.String()
	}
	if minStr == "" && maxStr == "" {
		return ""
	}
	return "1|" + minStr + "," + maxStr
}

// savedFilterText encodes text search as "1|needle¤¤fallback".
func savedFilterText(text string) string {
	if text == "" {
		return ""
	}
	// Use empty string for fields 0 and 1, text for field 2
	return "1|¤¤" + text
}

// savedFilterTypeFlags encodes type flags as "1|normal_exp,normal_inc,transfer_exp,transfer_inc".
func savedFilterTypeFlags(filter TransactionFilter) string {
	flags := []string{"0", "0", "0", "0"}
	if filter.IncludeNormalExpense {
		flags[0] = "1"
	}
	if filter.IncludeNormalIncome {
		flags[1] = "1"
	}
	if filter.IncludeTransferExpense {
		flags[2] = "1"
	}
	if filter.IncludeTransferIncome {
		flags[3] = "1"
	}
	return "1|" + strings.Join(flags, ",")
}

// UpdateSavedFilterWithTransactionFilter updates an existing model.Filter with values
// from a TransactionFilter, preserving other groups that may contain UI-specific data.
func UpdateSavedFilterWithTransactionFilter(saved *model.Filter, filter TransactionFilter, book *model.Book) {
	if saved == nil {
		return
	}
	if saved.Groups == nil {
		saved.Groups = make(map[string]string)
	}

	// Account IDs
	if len(filter.AccountIDs) > 0 {
		saved.Groups["acc"] = savedFilterPositiveInts(filter.AccountIDs)
	} else {
		delete(saved.Groups, "acc")
	}

	// Payee IDs
	if len(filter.PayeeIDs) > 0 {
		saved.Groups["pay"] = savedFilterPositiveInts(filter.PayeeIDs)
	} else {
		delete(saved.Groups, "pay")
	}

	// Category IDs
	if len(filter.CategoryIDs) > 0 {
		saved.Groups["cat"] = savedFilterPositiveInts(filter.CategoryIDs)
	} else {
		delete(saved.Groups, "cat")
	}

	// Tag IDs
	if len(filter.TagIDs) > 0 {
		saved.Groups["tag"] = savedFilterPositiveInts(filter.TagIDs)
	} else {
		delete(saved.Groups, "tag")
	}

	// Paymodes
	if len(filter.Paymodes) > 0 {
		saved.Groups["mod"] = savedFilterPositiveInts(filter.Paymodes)
	} else {
		delete(saved.Groups, "mod")
	}

	// Statuses
	if len(filter.Statuses) > 0 {
		saved.Groups["sta"] = savedFilterStatusFlags(filter.Statuses)
	} else {
		delete(saved.Groups, "sta")
	}

	// Date range
	if filter.MinDate != 0 || filter.MaxDate != 0 {
		saved.Groups["dat"] = savedFilterDateRange(filter.MinDate, filter.MaxDate)
	} else {
		delete(saved.Groups, "dat")
	}

	// Amount range
	if amountFilterSet(filter.MinAmount) || amountFilterSet(filter.MaxAmount) {
		scale := 2
		if len(filter.AccountIDs) == 1 {
			if s, ok := accountCurrencyScale(book, filter.AccountIDs[0]); ok {
				scale = s
			}
		}
		saved.Groups["amt"] = savedFilterAmountRange(filter.MinAmount, filter.MaxAmount, scale)
	} else {
		delete(saved.Groups, "amt")
	}

	// Text search
	if filter.Text != "" {
		saved.Groups["txt"] = savedFilterText(filter.Text)
	} else {
		delete(saved.Groups, "txt")
	}

	// Type flags
	if typeFilterSet(filter) {
		saved.Groups["typ"] = savedFilterTypeFlags(filter)
	} else {
		delete(saved.Groups, "typ")
	}
}

// TransactionFilterFromSaved converts a saved filter to a TransactionFilter.
func TransactionFilterFromSaved(saved model.Filter, book *model.Book) (TransactionFilter, error) {
	return TransactionFilterFromSavedWithAmountScale(saved, book, 2)
}

// TransactionFilterFromSavedWithBookContext converts a saved filter using the account's currency scale.
func TransactionFilterFromSavedWithBookContext(saved model.Filter, book *model.Book) (TransactionFilter, error) {
	return TransactionFilterFromSavedWithAmountScale(saved, book, savedFilterAmountScale(saved, book))
}

// TransactionFilterFromSavedWithAmountScale converts a saved filter with explicit amount scale.
func TransactionFilterFromSavedWithAmountScale(saved model.Filter, book *model.Book, amountScale int) (TransactionFilter, error) {
	var filter TransactionFilter

	if payload := activePayload(saved.Groups["acc"]); payload != "" {
		filter.AccountIDs = parseSavedFilterPositiveInts(payload)
	}
	if payload := activePayload(saved.Groups["pay"]); payload != "" {
		filter.PayeeIDs = parseSavedFilterPositiveInts(payload)
	}
	if payload := activePayload(saved.Groups["cat"]); payload != "" {
		filter.CategoryIDs = parseSavedFilterPositiveInts(payload)
	}
	if payload := activePayload(saved.Groups["tag"]); payload != "" {
		filter.TagIDs = parseSavedFilterPositiveInts(payload)
	}
	if payload := activePayload(saved.Groups["mod"]); payload != "" {
		filter.Paymodes = parseSavedFilterPositiveInts(payload)
	}
	if payload := activePayload(saved.Groups["sta"]); payload != "" {
		filter.Statuses = statusValues(payload)
	}
	if payload := activePayload(saved.Groups["dat"]); payload != "" {
		minDate, maxDate, ok := customDateRange(payload)
		if ok {
			filter.MinDate = minDate
			filter.MaxDate = maxDate
		}
	}
	if payload := activePayload(saved.Groups["amt"]); payload != "" {
		minAmount, maxAmount, ok := amountRange(payload, amountScale)
		if ok {
			filter.MinAmount = minAmount
			filter.MaxAmount = maxAmount
		}
	}
	if payload := activePayload(saved.Groups["txt"]); payload != "" {
		filter.Text = textNeedle(payload)
	}
	if payload := activePayload(saved.Groups["typ"]); payload != "" {
		applyTypeFlags(&filter, payload)
	}

	return filter, nil
}

func activePayload(raw string) string {
	parts := strings.SplitN(raw, "|", 2)
	if len(parts) != 2 {
		return ""
	}
	option, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || option <= 0 {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

func parseSavedFilterPositiveInts(raw string) []int {
	values := parseSavedFilterInts(raw)
	positiveValues := make([]int, 0, len(values))
	for _, value := range values {
		if value != 0 {
			positiveValues = append(positiveValues, value)
		}
	}
	return positiveValues
}

func tagNames(keys []int, book *model.Book) []string {
	if book == nil {
		return nil
	}

	byKey := map[int]string{}
	for _, tag := range book.Tags {
		byKey[tag.Key] = tag.Name
	}

	names := make([]string, 0, len(keys))
	for _, key := range keys {
		if name := byKey[key]; name != "" {
			names = append(names, name)
		}
	}
	return names
}

func statusValues(raw string) []int {
	flags := parseSavedFilterInts(raw)
	statuses := []int{}
	for idx, enabled := range flags {
		if enabled != 0 {
			statuses = append(statuses, idx)
		}
	}
	return statuses
}

func parseCSVIntsAllowZero(raw string) []int {
	parts := strings.Split(raw, ",")
	values := make([]int, 0, len(parts))
	for _, part := range parts {
		value, err := strconv.Atoi(strings.TrimSpace(part))
		if err == nil {
			values = append(values, value)
		}
	}
	return values
}

func customDateRange(raw string) (int, int, bool) {
	parts := parseSavedFilterInts(raw)
	if len(parts) != 3 {
		return 0, 0, false
	}
	const customRange = 1
	if parts[0] != customRange {
		return 0, 0, false
	}
	if parts[1] == 0 || parts[2] == 0 {
		return 0, 0, false
	}
	return parts[1], parts[2], true
}

func parseSavedFilterInts(raw string) []int {
	parts := splitSavedFilterPayload(raw)
	values := make([]int, 0, len(parts))
	for _, part := range parts {
		value, err := strconv.Atoi(strings.TrimSpace(part))
		if err == nil {
			values = append(values, value)
		}
	}
	return values
}

func splitSavedFilterPayload(raw string) []string {
	separator := ","
	if strings.Contains(raw, "|") {
		separator = "|"
	}
	return strings.Split(raw, separator)
}

func amountRange(raw string, amountScale int) (money.Amount, money.Amount, bool) {
	parts := splitSavedFilterPayload(raw)
	if len(parts) != 2 {
		return money.Amount{}, money.Amount{}, false
	}

	minAmount, err := money.Parse(strings.TrimSpace(parts[0]), amountScale)
	if err != nil {
		return money.Amount{}, money.Amount{}, false
	}
	maxAmount, err := money.Parse(strings.TrimSpace(parts[1]), amountScale)
	if err != nil {
		return money.Amount{}, money.Amount{}, false
	}
	return minAmount, maxAmount, true
}

func savedFilterAmountScale(saved model.Filter, book *model.Book) int {
	if book == nil {
		return 2
	}
	if payload := activePayload(saved.Groups["acc"]); payload != "" {
		accountIDs := parseSavedFilterPositiveInts(payload)
		if len(accountIDs) == 1 {
			if scale, ok := accountCurrencyScale(book, accountIDs[0]); ok {
				return scale
			}
		}
	}
	if scale, ok := currencyScale(book, book.BaseCurrencyID); ok {
		return scale
	}
	return 2
}

func accountCurrencyScale(book *model.Book, accountID int) (int, bool) {
	for _, account := range book.Accounts {
		if account.Key == accountID {
			return currencyScale(book, account.CurrencyID)
		}
	}
	return 0, false
}

func currencyScale(book *model.Book, currencyID int) (int, bool) {
	for _, currency := range book.Currencies {
		if currency.Key == currencyID {
			return currency.FractionDigits, true
		}
	}
	return 0, false
}

func textNeedle(raw string) string {
	parts := strings.Split(raw, "¤")
	if len(parts) != 3 {
		return ""
	}
	if strings.TrimSpace(parts[1]) != "" {
		return strings.TrimSpace(parts[1])
	}
	return strings.TrimSpace(parts[2])
}

func applyTypeFlags(filter *TransactionFilter, raw string) {
	flags := parseSavedFilterInts(raw)
	if len(flags) != 4 {
		return
	}
	filter.IncludeNormalExpense = flags[0] != 0
	filter.IncludeNormalIncome = flags[1] != 0
	filter.IncludeTransferExpense = flags[2] != 0
	filter.IncludeTransferIncome = flags[3] != 0
}
