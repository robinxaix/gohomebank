package app

import (
	"fmt"
	"github.com/robinxaix/gohomebank/internal/model"
)

func GetCategories() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	result := make([]map[string]interface{}, 0, len(currentBook.Categories))
	for _, cat := range currentBook.Categories {
		result = append(result, map[string]interface{}{
			"id":       cat.Key,
			"name":     cat.Name,
			"parentID": cat.ParentID,
			"flags":    cat.Flags,
			"nbUse":    cat.NbUse,
		})
	}
	return result, nil
}

func AddCategory(data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	name := stringFromMap(data, "name")
	parentID := intFromMap(data, "parentID")

	newKey := 1
	if len(currentBook.Categories) > 0 {
		newKey = currentBook.Categories[len(currentBook.Categories)-1].Key + 1
	}

	currentBook.Categories = append(currentBook.Categories, model.Category{
		Key:      newKey,
		Name:     name,
		ParentID: parentID,
		Flags:    0,
		Budgets:  map[int]string{},
		NbUse:    0,
	})

	MarkDirty()
	return nil
}

func UpdateCategory(id int, data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	name := stringFromMap(data, "name")
	parentID := intFromMap(data, "parentID")

	for i, cat := range currentBook.Categories {
		if cat.Key == id {
			currentBook.Categories[i].Name = name
			currentBook.Categories[i].ParentID = parentID
			MarkDirty()
			return nil
		}
	}

	return fmt.Errorf("category not found")
}

func DeleteCategory(id int) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	for i, cat := range currentBook.Categories {
		if cat.Key == id {
			currentBook.Categories = append(currentBook.Categories[:i], currentBook.Categories[i+1:]...)
			MarkDirty()
			return nil
		}
	}

	return fmt.Errorf("category not found")
}

func SetCategoryBudget(id int, month int, budget string) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	for i, cat := range currentBook.Categories {
		if cat.Key == id {
			if currentBook.Categories[i].Budgets == nil {
				currentBook.Categories[i].Budgets = map[int]string{}
			}
			currentBook.Categories[i].Budgets[month] = budget
			MarkDirty()
			return nil
		}
	}

	return fmt.Errorf("category not found")
}
