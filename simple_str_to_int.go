package sprint

func SimpleStrToInt(s string) int {
	result := 0

	for _, ch := range s {
		// Check if the character is a digit
		if ch < '0' || ch > '9' {
			return 0
		}

		// Convert the character to an integer value and add it to the result
		result = result*10 + int(ch-'0')
	}

	return result
}
