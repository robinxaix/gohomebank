package app

import (
	"github.com/robinxaix/gohomebank/internal/model"
)

func GetPreferences() (map[string]interface{}, error) {
	if currentBook == nil {
		return nil, nil
	}
	
	return map[string]interface{}{
		"title":               currentBook.Title,
		"baseCurrencyID":      currentBook.BaseCurrencyID,
		"vehicleCategoryID":   currentBook.VehicleCategoryID,
		"autoScheduleMode":    currentBook.AutoScheduleMode,
		"autoScheduleWeekday": currentBook.AutoScheduleWeekday,
		"autoScheduleMonths":  currentBook.AutoScheduleMonths,
		"autoScheduleDays":    currentBook.AutoScheduleDays,
		"earnByHour":          currentBook.EarnByHour,
	}, nil
}

func SetPreferences(prefs map[string]interface{}) error {
	if currentBook == nil {
		return nil
	}
	
	if title, ok := prefs["title"].(string); ok {
		currentBook.Title = title
	}
	if baseCurrencyID, ok := prefs["baseCurrencyID"].(float64); ok {
		currentBook.BaseCurrencyID = int(baseCurrencyID)
	}
	if vehicleCategoryID, ok := prefs["vehicleCategoryID"].(float64); ok {
		currentBook.VehicleCategoryID = int(vehicleCategoryID)
	}
	if autoScheduleMode, ok := prefs["autoScheduleMode"].(float64); ok {
		currentBook.AutoScheduleMode = int(autoScheduleMode)
	}
	if autoScheduleWeekday, ok := prefs["autoScheduleWeekday"].(float64); ok {
		currentBook.AutoScheduleWeekday = int(autoScheduleWeekday)
	}
	if autoScheduleMonths, ok := prefs["autoScheduleMonths"].(float64); ok {
		currentBook.AutoScheduleMonths = int(autoScheduleMonths)
	}
	if autoScheduleDays, ok := prefs["autoScheduleDays"].(float64); ok {
		currentBook.AutoScheduleDays = int(autoScheduleDays)
	}
	if earnByHour, ok := prefs["earnByHour"].(float64); ok {
		currentBook.EarnByHour = earnByHour
	}
	
	MarkDirty()
	return nil
}

func GetDictionaries() (map[string]interface{}, error) {
	return map[string]interface{}{
		"accountTypes": map[int]string{
			0: "None",
			1: "Bank",
			2: "Cash",
			3: "Asset",
			4: "Credit Card",
			5: "Liability",
		},
		"paymodes": map[int]string{
			model.PAYMODE_NONE:       "None",
			model.PAYMODE_CCARD:     "Card",
			model.PAYMODE_CHECK:     "Check",
			model.PAYMODE_CASH:      "Cash",
			model.PAYMODE_XFER:      "Transfer",
			5: "Standing Order",
			6: "Direct Debit",
			7: "Salary",
			8: "Interest",
			9: "Fee",
		},
		"statuses": map[int]string{
			model.TXN_STATUS_NONE:       "None",
			model.TXN_STATUS_CLEARED:    "Cleared",
			model.TXN_STATUS_RECONCILED: "Reconciled",
			model.TXN_STATUS_VOID:       "Void",
		},
		"transactionFlags": map[int]string{
			model.OF_INCOME:  "Income",
			model.OF_INTXFER: "Transfer",
			model.OF_SPLIT:   "Split",
			model.OF_REMIND:  "Reminder",
		},
		"recurrenceTypes": map[int]string{
			0: "None",
			1: "Daily",
			2: "Weekly",
			3: "Biweekly",
			4: "Monthly",
			5: "Bimonthly",
			6: "Quarterly",
			7: "Biannual",
			8: "Annual",
		},
	}, nil
}
