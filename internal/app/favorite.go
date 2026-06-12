package app

import (
	"fmt"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/schedule"
)

func GetFavorites() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	result := make([]map[string]interface{}, 0, len(currentBook.Favorites))
	for _, fav := range currentBook.Favorites {
		isScheduled := fav.RecurrenceFlags&model.TF_RECUR != 0
		result = append(result, map[string]interface{}{
			"id":             fav.Key,
			"amount":         fav.Amount,
			"accountID":      fav.AccountID,
			"accountName":    accountName(fav.AccountID),
			"dstAccountID":   fav.DstAccountID,
			"dstAccountName": accountName(fav.DstAccountID),
			"paymode":        fav.Paymode,
			"payeeID":        fav.PayeeID,
			"payeeName":      payeeName(fav.PayeeID),
			"categoryID":     fav.CategoryID,
			"categoryName":   categoryName(fav.CategoryID),
			"memo":           fav.Memo,
			"number":         fav.Number,
			"tags":           fav.Tags,
			"isScheduled":    isScheduled,
			"nextDate":       fav.NextDate,
			"every":          fav.Every,
			"unit":           fav.Unit,
			"limit":          fav.Limit,
			"weekend":        fav.Weekend,
			"dayGap":         fav.DayGap,
			"ordinal":        fav.Ordinal,
			"weekday":        fav.Weekday,
		})
	}
	return result, nil
}

func AddFavorite(data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	fav := model.Favorite{
		Key:         currentBook.MaxFavoriteKey() + 1,
		AccountID:   getInt(data, "accountID"),
		DstAccountID: getInt(data, "dstAccountID"),
		Paymode:     getInt(data, "paymode"),
		PayeeID:     getInt(data, "payeeID"),
		CategoryID:  getInt(data, "categoryID"),
		Memo:        getString(data, "memo"),
		Number:      getString(data, "number"),
		Tags:        getString(data, "tags"),
		NextDate:    getInt(data, "nextDate"),
		Every:       getInt(data, "every"),
		Unit:        getInt(data, "unit"),
		Limit:       getInt(data, "limit"),
		Weekend:     getInt(data, "weekend"),
		DayGap:      getInt(data, "dayGap"),
		Ordinal:     getInt(data, "ordinal"),
		Weekday:     getInt(data, "weekday"),
	}

	if amount, ok := data["amount"].(string); ok {
		fav.Amount = amount
	}

	if fav.Every <= 0 {
		fav.Every = 1
	}

	if fav.Unit >= 1 && fav.Unit <= 3 {
		fav.RecurrenceFlags |= model.TF_RECUR
	}

	currentBook.Favorites = append(currentBook.Favorites, fav)
	MarkDirty()
	return nil
}

func UpdateFavorite(id int, data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	for i, fav := range currentBook.Favorites {
		if fav.Key == id {
			if v, ok := data["amount"].(string); ok {
				currentBook.Favorites[i].Amount = v
			}
			if v, ok := data["accountID"].(float64); ok {
				currentBook.Favorites[i].AccountID = int(v)
			}
			if v, ok := data["dstAccountID"].(float64); ok {
				currentBook.Favorites[i].DstAccountID = int(v)
			}
			if v, ok := data["paymode"].(float64); ok {
				currentBook.Favorites[i].Paymode = int(v)
			}
			if v, ok := data["payeeID"].(float64); ok {
				currentBook.Favorites[i].PayeeID = int(v)
			}
			if v, ok := data["categoryID"].(float64); ok {
				currentBook.Favorites[i].CategoryID = int(v)
			}
			if v, ok := data["memo"].(string); ok {
				currentBook.Favorites[i].Memo = v
			}
			if v, ok := data["number"].(string); ok {
				currentBook.Favorites[i].Number = v
			}
			if v, ok := data["tags"].(string); ok {
				currentBook.Favorites[i].Tags = v
			}
			if v, ok := data["nextDate"].(float64); ok {
				currentBook.Favorites[i].NextDate = int(v)
			}
			if v, ok := data["every"].(float64); ok {
				currentBook.Favorites[i].Every = int(v)
			}
			if v, ok := data["unit"].(float64); ok {
				currentBook.Favorites[i].Unit = int(v)
			}
			if v, ok := data["limit"].(float64); ok {
				currentBook.Favorites[i].Limit = int(v)
			}
			if v, ok := data["weekend"].(float64); ok {
				currentBook.Favorites[i].Weekend = int(v)
			}
			if v, ok := data["dayGap"].(float64); ok {
				currentBook.Favorites[i].DayGap = int(v)
			}
			if v, ok := data["ordinal"].(float64); ok {
				currentBook.Favorites[i].Ordinal = int(v)
			}
			if v, ok := data["weekday"].(float64); ok {
				currentBook.Favorites[i].Weekday = int(v)
			}

			if currentBook.Favorites[i].Every <= 0 {
				currentBook.Favorites[i].Every = 1
			}

			if currentBook.Favorites[i].Unit >= 1 && currentBook.Favorites[i].Unit <= 3 {
				currentBook.Favorites[i].RecurrenceFlags |= model.TF_RECUR
			}

			MarkDirty()
			return nil
		}
	}

	return fmt.Errorf("favorite %d not found", id)
}

func DeleteFavorite(id int) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	for i, fav := range currentBook.Favorites {
		if fav.Key == id {
			currentBook.Favorites = append(currentBook.Favorites[:i], currentBook.Favorites[i+1:]...)
			MarkDirty()
			return nil
		}
	}

	return fmt.Errorf("favorite %d not found", id)
}

func PostScheduledTransactions(asOfDate int) ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	posted, err := schedule.PostScheduledTransactions(currentBook, asOfDate)
	if err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, 0, len(posted))
	for _, txn := range posted {
		result = append(result, map[string]interface{}{
			"date":         txn.Date,
			"amount":       txn.Amount,
			"accountID":    txn.AccountID,
			"payeeID":      txn.PayeeID,
			"categoryID":   txn.CategoryID,
			"memo":         txn.Memo,
			"number":       txn.Number,
			"tags":         txn.Tags,
		})
	}

	if len(posted) > 0 {
		MarkDirty()
	}

	return result, nil
}

func GetUpcomingScheduledTransactions(asOfDate int) ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	info, err := schedule.GetUpcomingScheduledTransactions(currentBook, asOfDate)
	if err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, 0, len(info))
	for _, item := range info {
		result = append(result, map[string]interface{}{
			"favoriteID":   item.FavoriteID,
			"nextDate":     item.NextDate,
			"amount":       item.Amount.String(),
			"accountID":    item.AccountID,
			"accountName":  item.AccountName,
			"payeeID":      item.PayeeID,
			"payeeName":    item.PayeeName,
			"categoryID":   item.CategoryID,
			"categoryName": item.CategoryName,
			"memo":         item.Memo,
		})
	}

	return result, nil
}

func accountName(accountID int) string {
	if currentBook == nil {
		return ""
	}
	acc := currentBook.AccountByKey(accountID)
	if acc == nil {
		return ""
	}
	return acc.Name
}

func payeeName(payeeID int) string {
	if currentBook == nil {
		return ""
	}
	pay := currentBook.PayeeByKey(payeeID)
	if pay == nil {
		return ""
	}
	return pay.Name
}

func categoryName(categoryID int) string {
	if currentBook == nil {
		return ""
	}
	cat := currentBook.CategoryByKey(categoryID)
	if cat == nil {
		return ""
	}
	return cat.Name
}

func getInt(data map[string]interface{}, key string) int {
	if v, ok := data[key].(float64); ok {
		return int(v)
	}
	return 0
}

func getString(data map[string]interface{}, key string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return ""
}