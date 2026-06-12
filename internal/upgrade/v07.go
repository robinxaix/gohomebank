package upgrade

import "github.com/robinxaix/gohomebank/internal/model"

// toV07 inverts the budget flag on accounts.
// Old: AF_OLDBUDGET (1<<0) = "include in budget"
// New: AF_NOBUDGET (1<<5) = "exclude from budget"
// C reference: homebank_upgrade_to_v07() in hb-xml.c:199-223
func toV07(book *model.Book, result *Result) {
	for i := range book.Accounts {
		acc := &book.Accounts[i]
		if acc.Flags&model.AF_OLDBUDGET != 0 {
			// Was included in budget → just clear the old flag (now included by default)
			acc.Flags &^= model.AF_OLDBUDGET
		} else {
			// Was NOT included → set NOBUDGET flag
			acc.Flags |= model.AF_NOBUDGET
		}
	}
	record(result, "v07: invert budget flag (AF_OLDBUDGET -> AF_NOBUDGET)")
}
