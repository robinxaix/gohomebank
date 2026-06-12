package schedule

import (
	"fmt"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

// PostScheduledTransactions posts scheduled transactions that are due on or before the given date.
// Returns the list of newly created transactions and a report of what was posted.
func PostScheduledTransactions(book *model.Book, asOfDate int) ([]model.Transaction, error) {
	if book == nil {
		return nil, fmt.Errorf("book is nil")
	}

	var posted []model.Transaction
	for _, fav := range book.Favorites {
		if !isScheduled(fav) {
			continue
		}

		nextDate := fav.NextDate
		if nextDate == 0 || nextDate > asOfDate {
			continue
		}

		favoritePosted := 0
		for nextDate <= asOfDate {
			txn, err := createTransactionFromFavorite(fav, nextDate, book)
			if err != nil {
				return nil, err
			}
			posted = append(posted, txn)
			favoritePosted++

			nextDate, err = calculateNextDate(fav, nextDate)
			if err != nil {
				return nil, err
			}

			if fav.Limit > 0 && favoritePosted >= fav.Limit {
				break
			}
		}
	}

	book.Transactions = append(book.Transactions, posted...)

	return posted, nil
}

// isScheduled returns true if the favorite is a scheduled transaction.
func isScheduled(fav model.Favorite) bool {
	return fav.RecurrenceFlags&model.TF_RECUR != 0
}

// calculateNextDate computes the next occurrence date for a scheduled transaction.
// Mirrors archive_next_date() in hb-archive.c.
func calculateNextDate(fav model.Favorite, currentDate int) (int, error) {
	if fav.Every <= 0 {
		fav.Every = 1
	}

	switch fav.Unit {
	case 0: // daily
		return currentDate + fav.Every, nil
	case 1: // weekly
		return currentDate + fav.Every*7, nil
	case 2: // monthly
		return addMonthsApprox(currentDate, fav.Every)
	case 3: // yearly
		return addYearsApprox(currentDate, fav.Every)
	default:
		return 0, fmt.Errorf("unknown recurrence unit: %d", fav.Unit)
	}
}

// addMonthsApprox adds the specified number of months to a HomeBank date.
// Uses an approximation of 30.4375 days per month (365.25/12).
func addMonthsApprox(date int, months int) (int, error) {
	days := int(float64(months) * 30.4375)
	return date + days, nil
}

// addYearsApprox adds the specified number of years to a HomeBank date.
// Uses 365.25 days per year to account for leap years.
func addYearsApprox(date int, years int) (int, error) {
	days := int(float64(years) * 365.25)
	return date + days, nil
}

// createTransactionFromFavorite creates a transaction from a favorite template.
func createTransactionFromFavorite(fav model.Favorite, date int, book *model.Book) (model.Transaction, error) {
	txn := model.Transaction{
		Date:             date,
		Amount:           fav.Amount,
		ParsedAmount:     fav.ParsedAmount,
		AccountID:        fav.AccountID,
		XferAmount:       fav.XferAmount,
		ParsedXferAmount: fav.ParsedXferAmount,
		DstAccountID:     fav.DstAccountID,
		Paymode:          fav.Paymode,
		GroupFlags:       fav.GroupFlags,
		Status:           model.TXN_STATUS_NONE,
		Flags:            fav.Flags,
		PayeeID:          fav.PayeeID,
		CategoryID:       fav.CategoryID,
		Memo:             fav.Memo,
		Number:           fav.Number,
		Tags:             fav.Tags,
		Splits:           make([]model.Split, len(fav.Splits)),
	}

	copy(txn.Splits, fav.Splits)

	txn.NormalizeIncomeFlag()

	return txn, nil
}

// julianToGregorian converts a Julian day number to Gregorian year/month/day.
func julianToGregorian(jd int) (year, month, day int) {
	JGREG := 2299161
	var j int

	if jd >= JGREG {
		j = 4*jd + 139361631
		j = j/146097*3 + (4*jd+183187720)/146097
		j = j - (jd/1461)*4 + 3908
	} else {
		j = jd
	}

	year = j/1461*4 - 4716
	j = j % 1461

	if j >= 366 {
		j--
		year += j/365*4 + 1
		j = j % 365
	}

	month = (j*5+308)/153 - 2
	day = j - (month+4)*153/5 + 122

	if month > 12 {
		month -= 12
		year++
	}

	year += 4800
	return
}

// gregorianToJulian converts a Gregorian year/month/day to a Julian day number.
func gregorianToJulian(year, month, day int) (int, error) {
	if month < 1 || month > 12 || day < 1 {
		return 0, fmt.Errorf("invalid date: %d-%d-%d", year, month, day)
	}

	if year < -4800 {
		return 0, fmt.Errorf("year %d out of range", year)
	}

	adjYear := year
	adjMonth := month

	if adjMonth <= 2 {
		adjYear--
		adjMonth += 12
	}

	a := adjYear / 100
	b := 2 - a + a/4
	c := int(float64(365.25 * float64(adjYear+4716)))
	d := int(float64(30.6001 * float64(adjMonth+1)))

	jd := b + c + d + day - 1524

	return jd, nil
}

// ScheduledTransactionInfo provides information about upcoming scheduled transactions.
type ScheduledTransactionInfo struct {
	FavoriteID   int
	NextDate     int
	Amount       money.Amount
	AccountID    int
	AccountName  string
	PayeeID      int
	PayeeName    string
	CategoryID   int
	CategoryName string
	Memo         string
}

// GetUpcomingScheduledTransactions returns information about scheduled transactions
// that will occur on or before the given date.
func GetUpcomingScheduledTransactions(book *model.Book, asOfDate int) ([]ScheduledTransactionInfo, error) {
	if book == nil {
		return nil, fmt.Errorf("book is nil")
	}

	var info []ScheduledTransactionInfo
	for _, fav := range book.Favorites {
		if !isScheduled(fav) {
			continue
		}

		nextDate := fav.NextDate
		if nextDate == 0 || nextDate > asOfDate {
			continue
		}

		info = append(info, ScheduledTransactionInfo{
			FavoriteID:   fav.Key,
			NextDate:     nextDate,
			Amount:       fav.ParsedAmount,
			AccountID:    fav.AccountID,
			AccountName:  accountName(book, fav.AccountID),
			PayeeID:      fav.PayeeID,
			PayeeName:    payeeName(book, fav.PayeeID),
			CategoryID:   fav.CategoryID,
			CategoryName: categoryName(book, fav.CategoryID),
			Memo:         fav.Memo,
		})
	}

	return info, nil
}

func accountName(book *model.Book, accountID int) string {
	acc := book.AccountByKey(accountID)
	if acc == nil {
		return ""
	}
	return acc.Name
}

func payeeName(book *model.Book, payeeID int) string {
	pay := book.PayeeByKey(payeeID)
	if pay == nil {
		return ""
	}
	return pay.Name
}

func categoryName(book *model.Book, categoryID int) string {
	cat := book.CategoryByKey(categoryID)
	if cat == nil {
		return ""
	}
	return cat.Name
}
