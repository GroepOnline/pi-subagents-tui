package widget

import "strconv"

// Itoa converts an integer to its string representation.
// Uses strconv.Itoa for correct handling of all integer values.
func Itoa(i int) string {
	return strconv.Itoa(i)
}
