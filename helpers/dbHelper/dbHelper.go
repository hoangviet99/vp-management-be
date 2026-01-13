package dbHelper

import "strings"

func IsDuplicateKeyError(err error) bool {
	// Convert error to string and check for the specific error message
	errMsg := err.Error()
	return strings.Contains(errMsg, "duplicate key value violates unique constraint")
}
