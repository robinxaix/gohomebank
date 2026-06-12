package upgrade

import "github.com/robinxaix/gohomebank/internal/model"

// toV14 converts OLDPAYMODE_INTXFER (paymode value 5) to the OF_INTXFER flag,
// and initializes assignment positions from keys.
// C reference: homebank_upgrade_to_v14() in hb-xml.c:379-434
func toV14(book *model.Book, result *Result) {
	// Transactions: convert old paymode to flag
	for i := range book.Transactions {
		if book.Transactions[i].Paymode == model.OLDPAYMODE_INTXFER {
			book.Transactions[i].Flags |= model.OF_INTXFER
			book.Transactions[i].Paymode = model.PAYMODE_NONE
		}
	}
	// Favorites: same conversion
	for i := range book.Favorites {
		if book.Favorites[i].Paymode == model.OLDPAYMODE_INTXFER {
			book.Favorites[i].Flags |= model.OF_INTXFER
			book.Favorites[i].Paymode = model.PAYMODE_NONE
		}
	}
	// Assignments: initialize position from key
	for i := range book.Assignments {
		if book.Assignments[i].Position == 0 {
			book.Assignments[i].Position = book.Assignments[i].Key
		}
	}
	record(result, "v14: convert OLDPAYMODE_INTXFER to OF_INTXFER flag")
}
