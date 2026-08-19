package domain

import "strings"

func ResolveBatchItemWindow(batchWindow, itemWindow string) (string, error) {
	item := strings.TrimSpace(itemWindow)
	if item != "" {
		return item, nil
	}
	batch := strings.TrimSpace(batchWindow)
	if batch == "" {
		return "", ValidationError{Field: "service_station_id", Message: "must not be empty"}
	}
	return batch, nil
}
