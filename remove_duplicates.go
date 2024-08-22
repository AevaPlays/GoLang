package sprint

func RemoveDuplicates(arr []int) []int {
	seen := make(map[int]bool)
	var result []int

	for _, num := range arr {
		if !seen[num] {
			seen[num] = true
			result = append(result, num)
		}
	}

	return result
}