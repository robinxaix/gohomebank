package app

import (
	"fmt"
	"github.com/robinxaix/gohomebank/internal/model"
)

func GetPayees() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	result := make([]map[string]interface{}, 0, len(currentBook.Payees))
	for _, payee := range currentBook.Payees {
		result = append(result, map[string]interface{}{
			"id":         payee.Key,
			"name":       payee.Name,
			"flags":       payee.Flags,
			"categoryID": payee.CategoryID,
			"paymode":    payee.Paymode,
			"notes":       payee.Notes,
			"nbUse":      payee.NbUse,
		})
	}
	return result, nil
}

func AddPayee(data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	name := stringFromMap(data, "name")
	categoryID := intFromMap(data, "categoryID")
	paymode := intFromMap(data, "paymode")
	notes := stringFromMap(data, "notes")

	newKey := 1
	if len(currentBook.Payees) > 0 {
		newKey = currentBook.Payees[len(currentBook.Payees)-1].Key + 1
	}

	currentBook.Payees = append(currentBook.Payees, model.Payee{
		Key:        newKey,
		Name:       name,
		Flags:      0,
		CategoryID: categoryID,
		Paymode:    paymode,
		Notes:      notes,
		NbUse:      0,
	})

	MarkDirty()
	return nil
}

func UpdatePayee(id int, data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	name := stringFromMap(data, "name")
	categoryID := intFromMap(data, "categoryID")
	paymode := intFromMap(data, "paymode")
	notes := stringFromMap(data, "notes")

	for i, payee := range currentBook.Payees {
		if payee.Key == id {
			currentBook.Payees[i].Name = name
			currentBook.Payees[i].CategoryID = categoryID
			currentBook.Payees[i].Paymode = paymode
			currentBook.Payees[i].Notes = notes
			MarkDirty()
			return nil
		}
	}

	return fmt.Errorf("payee not found")
}

func DeletePayee(id int) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	for i, payee := range currentBook.Payees {
		if payee.Key == id {
			currentBook.Payees = append(currentBook.Payees[:i], currentBook.Payees[i+1:]...)
			MarkDirty()
			return nil
		}
	}

	return fmt.Errorf("payee not found")
}

// MergePayee merges the payee at fromID into the payee at toID.
func MergePayee(fromID, toID int) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	var source *model.Payee
	var target *model.Payee

	for _, p := range currentBook.Payees {
		if p.Key == fromID {
			source = &p
		}
		if p.Key == toID {
			target = &p
		}
	}

	if source == nil || target == nil {
		return fmt.Errorf("could not find both source and destination payees")
	}

	// Update all transactions associated with the source payee
	for i, txn := range currentBook.Transactions {
		if txn.PayeeID == fromID {
			currentBook.Transactions[i].PayeeID = toID
		}
	}

	// Merge metadata if necessary (e.g., Notes)
	target.Notes += " merged with " + source.Notes

	// Mark the source for deletion in the UI/logic
	source.Flags |= 0x80 // Example flag for 'to-be-merged' or similar

	MarkDirty()
	return nil
}
