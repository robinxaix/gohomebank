package upgrade

import (
	"github.com/robinxaix/gohomebank/internal/model"
)

// toV02 increments all account keys and FK references by 1.
// Pre-v0.2 files used 0-based account keys; shifting to 1-based.
// C reference: homebank_upgrade_to_v02() in hb-xml.c:48-94
func toV02(book *model.Book, result *Result) {
	// Increment account keys
	for i := range book.Accounts {
		book.Accounts[i].Key++
		book.Accounts[i].Position++
	}
	// Increment account FK references in transactions
	for i := range book.Transactions {
		book.Transactions[i].AccountID++
		if book.Transactions[i].DstAccountID != 0 {
			book.Transactions[i].DstAccountID++
		}
	}
	// Increment account FK references in favorites
	for i := range book.Favorites {
		if book.Favorites[i].AccountID != 0 {
			book.Favorites[i].AccountID++
		}
		if book.Favorites[i].DstAccountID != 0 {
			book.Favorites[i].DstAccountID++
		}
	}
	record(result, "v02: increment account keys and FK references")
}
