package upgrade

import "github.com/robinxaix/gohomebank/internal/model"

// toV11 migrates archive (favorite) flags OLDF_VALID and OLDF_REMIND to the
// status field. Same as toV10 but for favorites.
// C reference: homebank_upgrade_to_v11() in hb-xml.c:290-314
func toV11(book *model.Book, result *Result) {
	for i := range book.Favorites {
		fav := &book.Favorites[i]
		fav.Status = model.TXN_STATUS_NONE
		if fav.Flags&model.OLDF_VALID != 0 {
			fav.Status = model.TXN_STATUS_RECONCILED
		} else if fav.Flags&model.OLDF_REMIND != 0 {
			fav.Status = model.TXN_OLDSTATUS_REMIND
		}
		fav.Flags &^= model.OLDF_VALID | model.OLDF_REMIND
	}
	record(result, "v11: migrate OLDF_VALID/OLDF_REMIND to status field (favorites)")
}
