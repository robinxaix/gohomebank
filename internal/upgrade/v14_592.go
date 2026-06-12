package upgrade

import "github.com/robinxaix/gohomebank/internal/model"

// toV14_592 fixes invalid archive limits from HomeBank 5.9.0 and 5.9.1.
// C reference: homebank_upgrade_to_v14_592() in hb-xml.c:448-470
func toV14_592(book *model.Book, result *Result) {
	for i := range book.Favorites {
		fav := &book.Favorites[i]
		if fav.RecurrenceFlags&model.TF_LIMIT != 0 {
			if fav.Limit >= 366 || fav.NextDate >= model.HBMaxDate {
				fav.RecurrenceFlags &^= model.TF_LIMIT | model.TF_RECUR
				fav.Limit = 0
			}
		}
	}
	record(result, "v14_592: fix invalid archive limits")
}
