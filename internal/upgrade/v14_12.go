package upgrade

import "github.com/robinxaix/gohomebank/internal/model"

// toV14_12 converts old auto_smode values to ARC_POSTMODE_* values.
// C reference: homebank_upgrade_to_v14_12() in hb-xml.c:546-572
func toV14_12(book *model.Book, result *Result) {
	switch book.AutoScheduleMode {
	case 0:
		book.AutoScheduleMode = model.ARC_POSTMODE_PAYOUT
	case 1:
		if book.AutoScheduleDays == 0 {
			book.AutoScheduleMode = model.ARC_POSTMODE_DUEDATE
		} else {
			book.AutoScheduleMode = model.ARC_POSTMODE_ADVANCE
		}
	}
	record(result, "v14_12: convert auto_smode to ARC_POSTMODE_*")
}
