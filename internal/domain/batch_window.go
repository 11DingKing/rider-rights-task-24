package domain

import (
	"fmt"
	"strings"
)

// ResolveBatchItemWindow determines the service station id carried by a single
// batch row. An item-level id takes precedence; otherwise the row inherits the
// batch-level id. Surrounding whitespace is trimmed from both levels. When
// neither level supplies an id the row is rejected.
func ResolveBatchItemWindow(batchWindow, itemWindow string) (string, error) {
	batchWindow = strings.TrimSpace(batchWindow)
	itemWindow = strings.TrimSpace(itemWindow)
	if itemWindow != "" {
		return itemWindow, nil
	}
	if batchWindow != "" {
		return batchWindow, nil
	}
	return "", fmt.Errorf("service station id required: %w", ErrValidation)
}
