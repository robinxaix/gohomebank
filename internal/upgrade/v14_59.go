package upgrade

import "github.com/robinxaix/gohomebank/internal/model"

// toV14_59 moves archive schedule flags to rec_flags, migrates remind from
// status to flag, and renumbers void status.
// C reference: homebank_upgrade_to_v14_59() in hb-xml.c:474-543
func toV14_59(book *model.Book, result *Result) {
	// Part 1: Move OLDF_AUTO/OLDF_LIMIT from Favorite.Flags to Favorite.RecurrenceFlags
	for i := range book.Favorites {
		fav := &book.Favorites[i]
		if fav.Flags&(model.OLDF_AUTO|model.OLDF_LIMIT) != 0 {
			fav.RecurrenceFlags = 0
			if fav.Flags&model.OLDF_AUTO != 0 {
				fav.RecurrenceFlags |= model.TF_RECUR
			}
			if fav.Flags&model.OLDF_LIMIT != 0 {
				fav.RecurrenceFlags |= model.TF_LIMIT
			}
			fav.Flags &^= model.OLDF_AUTO | model.OLDF_LIMIT
		}
		// Clean up stale edit-tracking flags
		fav.Flags &^= model.OLDF_ADDED | model.OLDF_CHANGED
	}

	// Part 2: Migrate remind from status to flag, renumber void
	for i := range book.Transactions {
		txn := &book.Transactions[i]
		// Clear remind and old schedule flags
		txn.Flags &^= model.OF_REMIND | model.OLDF_AUTO | model.OLDF_LIMIT
		// If status is old remind (3), move to OF_REMIND flag
		if txn.Status == model.TXN_OLDSTATUS_REMIND {
			txn.Flags |= model.OF_REMIND
			txn.Status = 0
		}
		// If status is old void (4), renumber to 3
		if txn.Status == model.TXN_OLDSTATUS_VOID {
			txn.Status = model.TXN_STATUS_VOID
		}
	}

	record(result, "v14_59: move schedule flags to rec_flags, migrate remind to flag")
}
