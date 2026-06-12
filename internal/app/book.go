package app

import (
	"fmt"
	"os"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/xhb"
)

var currentBook *model.Book
var currentFilePath string
var isDirtyFlag bool
var dirtyFlags *xhb.DirtyFlags

func init() {
	dirtyFlags = xhb.NewDirtyFlags()
}

func LoadBook(path string) (map[string]interface{}, error) {
	book, err := xhb.LoadAuto(path)
	if err != nil {
		return nil, fmt.Errorf("failed to load book: %w", err)
	}
	currentBook = book
	currentFilePath = path
	isDirtyFlag = false
	dirtyFlags = xhb.NewDirtyFlags()

	BuildTransactionIndex(book)

	return map[string]interface{}{
		"title":        book.Title,
		"accounts":     len(book.Accounts),
		"transactions": len(book.Transactions),
		"categories":   len(book.Categories),
		"payees":       len(book.Payees),
		"tags":         len(book.Tags),
		"currencies":   len(book.Currencies),
		"baseCurrency": book.BaseCurrencyISO(),
	}, nil
}

func LoadBookFromContent(content string, filename string) (map[string]interface{}, error) {
	book, _, err := xhb.LoadString(content)
	if err != nil {
		return nil, fmt.Errorf("failed to load book: %w", err)
	}
	currentBook = book
	currentFilePath = filename
	isDirtyFlag = false

	BuildTransactionIndex(book)

	return map[string]interface{}{
		"title":        book.Title,
		"accounts":     len(book.Accounts),
		"transactions": len(book.Transactions),
		"categories":   len(book.Categories),
		"payees":       len(book.Payees),
		"tags":         len(book.Tags),
		"currencies":   len(book.Currencies),
		"baseCurrency": book.BaseCurrencyISO(),
	}, nil
}

func SaveBookToString() (string, error) {
	if currentBook == nil {
		return "", fmt.Errorf("no book loaded")
	}
	return xhb.WriteToString(currentBook)
}

func SaveBook(path string) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	err = xhb.WriteStreaming(file, currentBook)
	if err == nil {
		currentFilePath = path
		isDirtyFlag = false
		dirtyFlags.Reset()
	}
	return err
}

func SaveBookCompressed(path string) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	err := xhb.SaveCompressed(path, currentBook)
	if err == nil {
		currentFilePath = path
		isDirtyFlag = false
		dirtyFlags.Reset()
	}
	return err
}

func SaveBookAuto() error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}
	if currentFilePath == "" {
		return fmt.Errorf("no file path set")
	}

	err := xhb.SaveAuto(currentFilePath, currentBook)
	if err == nil {
		isDirtyFlag = false
		dirtyFlags.Reset()
	}
	return err
}

func GetBookSummary() (map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}
	summary := currentBook.Summary()
	return map[string]interface{}{
		"title":        summary.Title,
		"accounts":     summary.Accounts,
		"transactions": summary.Transactions,
		"categories":   summary.Categories,
		"payees":       summary.Payees,
		"tags":         summary.Tags,
		"currencies":   summary.Currencies,
		"baseCurrency": summary.BaseCurrency,
	}, nil
}

func NewBook() (map[string]interface{}, error) {
	currentBook = &model.Book{
		Version:        "1.0",
		DataVersion:    "1.4",
		Title:          "My Finances",
		BaseCurrencyID: 0,
	}

	currentBook.Currencies = append(currentBook.Currencies, model.Currency{
		Key:            0,
		ISOCode:        "USD",
		Name:           "US Dollar",
		Symbol:         "$",
		SymbolPrefix:   1,
		DecimalChar:    ".",
		GroupingChar:   ",",
		FractionDigits: 2,
		Rate:           "1.0",
	})

	currentFilePath = ""
	isDirtyFlag = false
	BuildTransactionIndex(currentBook)

	return map[string]interface{}{
		"title":        currentBook.Title,
		"accounts":     0,
		"transactions": 0,
		"categories":   0,
		"payees":       0,
		"tags":         0,
		"currencies":   1,
		"baseCurrency": "USD",
	}, nil
}

func CloseBook() error {
	if currentBook == nil {
		return nil
	}
	currentBook = nil
	currentFilePath = ""
	isDirtyFlag = false
	dirtyFlags = xhb.NewDirtyFlags()
	return nil
}

func GetBookProperties() (map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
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

func SetBookProperties(props map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	if title, ok := props["title"].(string); ok {
		currentBook.Title = title
	}
	if baseCurrencyID, ok := props["baseCurrencyID"].(float64); ok {
		currentBook.BaseCurrencyID = int(baseCurrencyID)
	}
	if vehicleCategoryID, ok := props["vehicleCategoryID"].(float64); ok {
		currentBook.VehicleCategoryID = int(vehicleCategoryID)
	}
	if autoScheduleMode, ok := props["autoScheduleMode"].(float64); ok {
		currentBook.AutoScheduleMode = int(autoScheduleMode)
	}
	if autoScheduleWeekday, ok := props["autoScheduleWeekday"].(float64); ok {
		currentBook.AutoScheduleWeekday = int(autoScheduleWeekday)
	}
	if autoScheduleMonths, ok := props["autoScheduleMonths"].(float64); ok {
		currentBook.AutoScheduleMonths = int(autoScheduleMonths)
	}
	if autoScheduleDays, ok := props["autoScheduleDays"].(float64); ok {
		currentBook.AutoScheduleDays = int(autoScheduleDays)
	}
	if earnByHour, ok := props["earnByHour"].(float64); ok {
		currentBook.EarnByHour = earnByHour
	}

	isDirtyFlag = true
	return nil
}

func GetFilePath() string {
	return currentFilePath
}

func HasBookLoaded() bool {
	return currentBook != nil
}

func IsDirty() bool {
	return isDirtyFlag
}

func MarkDirty() {
	isDirtyFlag = true
	if dirtyFlags != nil {
		dirtyFlags.MarkAll()
	}
}

func GetDirtyFlags() *xhb.DirtyFlags {
	return dirtyFlags
}
