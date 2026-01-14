package utils

import (
	"errors"
)

// FunctionThrowingError just returns some string response and an error
func FunctionThrowingError(first string, second string) (string, error) {
	// See below how errors are generated
	return "Some actual result", errors.New("Here is an error")
}
