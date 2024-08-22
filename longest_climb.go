package sprint

func LongestClimb(arr []int) []int {
	if len(arr) == 0 {
		return nil
	}

	var start, end, currentStart int
	longestLength, currentLength := 0, 1

	for i := 1; i < len(arr); i++ {
		if arr[i] > arr[i-1] {
			currentLength++
		} else {
			if currentLength > longestLength {
				longestLength = currentLength
				start = currentStart
				end = i - 1
			}
			currentStart = i
			currentLength = 1
		}
	}

	if currentLength > longestLength {
		longestLength = currentLength
		start = currentStart
		end = len(arr) - 1
	}

	return arr[start : end+1]
}
