package app

import (
	"fmt"
	"time"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/report"
)

func GetAccounts() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	today := int(time.Now().Unix() / 86400)
	balances, err := report.AccountBalancesByType(currentBook, today, report.TransactionFilter{})
	if err != nil {
		return nil, fmt.Errorf("failed to get balances: %w", err)
	}

	result := make([]map[string]interface{}, 0, len(currentBook.Accounts))
	for _, acc := range currentBook.Accounts {
		bal := balances[acc.Key]
		result = append(result, map[string]interface{}{
			"id":            acc.Key,
			"name":          acc.Name,
			"number":        acc.Number,
			"bankName":      acc.BankName,
			"type":          acc.Type,
			"currencyID":    acc.CurrencyID,
			"initialAmount": acc.InitialAmount.String(),
			"minimum":       acc.Minimum,
			"maximum":       acc.Maximum,
			"position":      acc.Position,
			"groupID":       acc.GroupID,
			"website":       acc.Website,
			"notes":         acc.Notes,
			"creditDay":     acc.CreditDay,
			"remindDate":    acc.RemindDate,
			"reconciled":    bal.Reconciled.String(),
			"cleared":       bal.Cleared.String(),
			"today":         bal.Today.String(),
			"future":        bal.Future.String(),
		})
	}
	return result, nil
}

func GetAccountBalances() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	balances, err := report.AccountBalances(currentBook)
	if err != nil {
		return nil, fmt.Errorf("failed to get balances: %w", err)
	}

	result := make([]map[string]interface{}, 0, len(currentBook.Accounts))
	for _, acc := range currentBook.Accounts {
		result = append(result, map[string]interface{}{
			"id":      acc.Key,
			"name":    acc.Name,
			"balance": balances[acc.Key].String(),
		})
	}
	return result, nil
}

func GetAccountBalancesByType(accountID int) (map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	today := int(time.Now().Unix() / 86400)
	balances, err := report.AccountBalancesByType(currentBook, today, report.TransactionFilter{})
	if err != nil {
		return nil, fmt.Errorf("failed to get balances: %w", err)
	}

	bal, ok := balances[accountID]
	if !ok {
		return nil, fmt.Errorf("account not found")
	}

	return map[string]interface{}{
		"reconciled": bal.Reconciled.String(),
		"cleared":    bal.Cleared.String(),
		"today":      bal.Today.String(),
		"future":     bal.Future.String(),
	}, nil
}

func GetAccountByID(id int) (map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	for _, acc := range currentBook.Accounts {
		if acc.Key == id {
			return map[string]interface{}{
				"id":            acc.Key,
				"name":          acc.Name,
				"number":        acc.Number,
				"bankName":      acc.BankName,
				"type":          acc.Type,
				"currencyID":    acc.CurrencyID,
				"initialAmount": acc.InitialAmount.String(),
				"minimum":       acc.Minimum,
				"maximum":       acc.Maximum,
				"position":      acc.Position,
				"groupID":       acc.GroupID,
				"website":       acc.Website,
				"notes":         acc.Notes,
				"creditDay":     acc.CreditDay,
				"remindDate":    acc.RemindDate,
			}, nil
		}
	}
	return nil, fmt.Errorf("account not found")
}

func AddAccount(data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	acc := model.Account{
		Key:        intFromMap(data, "id"),
		Name:       stringFromMap(data, "name"),
		Number:     stringFromMap(data, "number"),
		BankName:   stringFromMap(data, "bankName"),
		Type:       intFromMap(data, "type"),
		CurrencyID: intFromMap(data, "currencyID"),
		Initial:    stringFromMap(data, "initial"),
		Minimum:    stringFromMap(data, "minimum"),
		Maximum:    stringFromMap(data, "maximum"),
		Position:   intFromMap(data, "position"),
		GroupID:    intFromMap(data, "groupID"),
		Website:    stringFromMap(data, "website"),
		Notes:      stringFromMap(data, "notes"),
		CreditDay:  intFromMap(data, "creditDay"),
		RemindDate: intFromMap(data, "remindDate"),
	}

	currentBook.Accounts = append(currentBook.Accounts, acc)
	MarkDirty()
	return nil
}

func UpdateAccount(id int, data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	for i, acc := range currentBook.Accounts {
		if acc.Key == id {
			currentBook.Accounts[i].Name = stringFromMap(data, "name")
			currentBook.Accounts[i].Number = stringFromMap(data, "number")
			currentBook.Accounts[i].BankName = stringFromMap(data, "bankName")
			currentBook.Accounts[i].Type = intFromMap(data, "type")
			currentBook.Accounts[i].CurrencyID = intFromMap(data, "currencyID")
			currentBook.Accounts[i].Initial = stringFromMap(data, "initial")
			currentBook.Accounts[i].Minimum = stringFromMap(data, "minimum")
			currentBook.Accounts[i].Maximum = stringFromMap(data, "maximum")
			currentBook.Accounts[i].Position = intFromMap(data, "position")
			currentBook.Accounts[i].GroupID = intFromMap(data, "groupID")
			currentBook.Accounts[i].Website = stringFromMap(data, "website")
			currentBook.Accounts[i].Notes = stringFromMap(data, "notes")
			currentBook.Accounts[i].CreditDay = intFromMap(data, "creditDay")
			currentBook.Accounts[i].RemindDate = intFromMap(data, "remindDate")
			MarkDirty()
			return nil
		}
	}
	return fmt.Errorf("account not found")
}

func DeleteAccount(id int) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	for i, acc := range currentBook.Accounts {
		if acc.Key == id {
			currentBook.Accounts = append(currentBook.Accounts[:i], currentBook.Accounts[i+1:]...)
			MarkDirty()
			return nil
		}
	}
	return fmt.Errorf("account not found")
}

func GetGroups() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	result := make([]map[string]interface{}, 0, len(currentBook.Groups))
	for _, group := range currentBook.Groups {
		result = append(result, map[string]interface{}{
			"id":   group.Key,
			"name": group.Name,
		})
	}
	return result, nil
}

func AddGroup(data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	group := model.Group{
		Key:  intFromMap(data, "id"),
		Name: stringFromMap(data, "name"),
	}

	currentBook.Groups = append(currentBook.Groups, group)
	MarkDirty()
	return nil
}

func UpdateGroup(id int, data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	for i, group := range currentBook.Groups {
		if group.Key == id {
			currentBook.Groups[i].Name = stringFromMap(data, "name")
			MarkDirty()
			return nil
		}
	}
	return fmt.Errorf("group not found")
}

func DeleteGroup(id int) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	for i, group := range currentBook.Groups {
		if group.Key == id {
			currentBook.Groups = append(currentBook.Groups[:i], currentBook.Groups[i+1:]...)
			for j := range currentBook.Accounts {
				if currentBook.Accounts[j].GroupID == id {
					currentBook.Accounts[j].GroupID = 0
				}
			}
			MarkDirty()
			return nil
		}
	}
	return fmt.Errorf("group not found")
}

func GetCurrencies() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	result := make([]map[string]interface{}, 0, len(currentBook.Currencies))
	for _, curr := range currentBook.Currencies {
		result = append(result, map[string]interface{}{
			"id":             curr.Key,
			"isoCode":        curr.ISOCode,
			"name":           curr.Name,
			"symbol":         curr.Symbol,
			"symbolPrefix":   curr.SymbolPrefix,
			"decimalChar":    curr.DecimalChar,
			"groupingChar":   curr.GroupingChar,
			"fractionDigits": curr.FractionDigits,
			"rate":           curr.Rate,
		})
	}
	return result, nil
}

func GetBaseCurrency() (map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	for _, curr := range currentBook.Currencies {
		if curr.Key == currentBook.BaseCurrencyID {
			return map[string]interface{}{
				"id":             curr.Key,
				"isoCode":        curr.ISOCode,
				"name":           curr.Name,
				"symbol":         curr.Symbol,
				"symbolPrefix":   curr.SymbolPrefix,
				"decimalChar":    curr.DecimalChar,
				"groupingChar":   curr.GroupingChar,
				"fractionDigits": curr.FractionDigits,
				"rate":           curr.Rate,
			}, nil
		}
	}
	return nil, fmt.Errorf("base currency not found")
}

func intFromMap(m map[string]interface{}, key string) int {
	v, ok := m[key]
	if !ok {
		return 0
	}
	switch val := v.(type) {
	case int:
		return val
	case float64:
		return int(val)
	default:
		return 0
	}
}

func stringFromMap(m map[string]interface{}, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	if str, ok := v.(string); ok {
		return str
	}
	return ""
}
