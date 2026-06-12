package app

import (
	"fmt"
	"github.com/robinxaix/gohomebank/internal/model"
)

func GetTags() ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	result := make([]map[string]interface{}, 0, len(currentBook.Tags))
	for _, tag := range currentBook.Tags {
		result = append(result, map[string]interface{}{
			"id":    tag.Key,
			"name":  tag.Name,
			"nbUse": tag.NbUse,
		})
	}
	return result, nil
}

func AddTag(data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	name := stringFromMap(data, "name")

	newKey := 1
	if len(currentBook.Tags) > 0 {
		newKey = currentBook.Tags[len(currentBook.Tags)-1].Key + 1
	}

	currentBook.Tags = append(currentBook.Tags, model.Tag{
		Key:   newKey,
		Name:  name,
		NbUse: 0,
	})

	MarkDirty()
	return nil
}

func UpdateTag(id int, data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	name := stringFromMap(data, "name")

	for i, tag := range currentBook.Tags {
		if tag.Key == id {
			currentBook.Tags[i].Name = name
			MarkDirty()
			return nil
		}
	}

	return fmt.Errorf("tag not found")
}

func DeleteTag(id int) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	for i, tag := range currentBook.Tags {
		if tag.Key == id {
			currentBook.Tags = append(currentBook.Tags[:i], currentBook.Tags[i+1:]...)
			MarkDirty()
			return nil
		}
	}

	return fmt.Errorf("tag not found")
}
