package upgrade

import "github.com/robinxaix/gohomebank/internal/model"

// toV13 assigns sequential keys to favorites (archives).
// C reference: homebank_upgrade_to_v13() in hb-xml.c:358-376
func toV13(book *model.Book, result *Result) {
	newKey := 1
	for i := range book.Favorites {
		book.Favorites[i].Key = newKey
		newKey++
	}
	record(result, "v13: assign sequential keys to favorites")
}
