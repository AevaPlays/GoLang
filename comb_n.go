package sprint

import "fmt"

func CombN(n int) []string {
	var result []string

	// A helper function that will build the combinations recursively
	var build func(current string, start int)
	build = func(current string, start int) {
		// If the length of the current string equals n, add it to the result
		if len(current) == n {
			result = append(result, current)
			return
		}
		// Iterate from start to 9 to build the combinations
		for i := start; i <= 9; i++ {
			build(current+fmt.Sprintf("%d", i), i+1)
		}
	}

	// Start building combinations with an empty string and starting digit 0
	build("", 0)
	return result

}