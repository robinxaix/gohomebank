package app

import (
	"fmt"
	"github.com/robinxaix/gohomebank/internal/model"
)

func GetAssignments() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	result := make([]map[string]interface{}, 0, len(currentBook.Assignments))
	for _, assign := range currentBook.Assignments {
		result = append(result, map[string]interface{}{
			"id":         assign.Key,
			"flags":      assign.Flags,
			"position":   assign.Position,
			"field":      assign.Field,
			"search":     assign.Search,
			"notes":      assign.Notes,
			"payeeID":    assign.PayeeID,
			"categoryID": assign.CategoryID,
			"paymode":    assign.Paymode,
			"amount":     assign.Amount,
			"tags":       assign.Tags,
		})
	}
	return result, nil
}

func AddAssignment(data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	flags := intFromMap(data, "flags")
	position := intFromMap(data, "position")
	field := intFromMap(data, "field")
	search := stringFromMap(data, "search")
	notes := stringFromMap(data, "notes")
	payeeID := intFromMap(data, "payeeID")
	categoryID := intFromMap(data, "categoryID")
	paymode := intFromMap(data, "paymode")
	amount := stringFromMap(data, "amount")
	tags := stringFromMap(data, "tags")

	newKey := 1
	if len(currentBook.Assignments) > 0 {
		newKey = currentBook.Assignments[len(currentBook.Assignments)-1].Key + 1
	}

	currentBook.Assignments = append(currentBook.Assignments, model.Assignment{
		Key:        newKey,
		Flags:      flags,
		Position:   position,
		Field:      field,
		Search:     search,
		Notes:      notes,
		PayeeID:    payeeID,
		CategoryID: categoryID,
		Paymode:    paymode,
		Amount:     amount,
		Tags:       tags,
	})

	MarkDirty()
	return nil
}

func UpdateAssignment(id int, data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	flags := intFromMap(data, "flags")
	position := intFromMap(data, "position")
	field := intFromMap(data, "field")
	search := stringFromMap(data, "search")
	notes := stringFromMap(data, "notes")
	payeeID := intFromMap(data, "payeeID")
	categoryID := intFromMap(data, "categoryID")
	paymode := intFromMap(data, "paymode")
	amount := stringFromMap(data, "amount")
	tags := stringFromMap(data, "tags")

	for i, assign := range currentBook.Assignments {
		if assign.Key == id {
			currentBook.Assignments[i].Flags = flags
			currentBook.Assignments[i].Position = position
			currentBook.Assignments[i].Field = field
			currentBook.Assignments[i].Search = search
			currentBook.Assignments[i].Notes = notes
			currentBook.Assignments[i].PayeeID = payeeID
			currentBook.Assignments[i].CategoryID = categoryID
			currentBook.Assignments[i].Paymode = paymode
			currentBook.Assignments[i].Amount = amount
			currentBook.Assignments[i].Tags = tags
			MarkDirty()
			return nil
		}
	}

	return fmt.Errorf("assignment not found")
}

func DeleteAssignment(id int) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	for i, assign := range currentBook.Assignments {
		if assign.Key == id {
			currentBook.Assignments = append(currentBook.Assignments[:i], currentBook.Assignments[i+1:]...)
			MarkDirty()
			return nil
		}
	}

	return fmt.Errorf("assignment not found")
}

func AutoAssignTransaction(transactionID int) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	return nil
}
