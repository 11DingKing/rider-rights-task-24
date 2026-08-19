package domain

func ResolveBatchItemWindow(batchWindow, itemWindow string) (string, error) {
	if itemWindow != "" {
		return itemWindow, nil
	}
	return "", nil
}
