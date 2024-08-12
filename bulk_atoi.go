package sprint

import (
	"strconv"
)

// BulkAtoi converts an array of strings to an array of integers.
// If a string cannot be converted, it returns 0 for that string.
func BulkAtoi(arr []string) []int {
	result := make([]int, len(arr))
	for i, s := range arr {
		// Convert string to integer
		val, err := strconv.Atoi(s)
		if err != nil {
			// On error, set value to 0
			val = 0
		}
		result[i] = val
	}
	return result
}
