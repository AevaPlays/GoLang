package sprint

func StrCompress(input string) string {
	if len(input) == 0 {
		return ""
	}

	var compressed string
	count := 1

	for i := 1; i < len(input); i++ {
		if input[i] == input[i-1] {
			count++
		} else {
			if count > 1 {
				compressed += toString(count)
			}
			compressed += string(input[i-1])
			count = 1
		}
	}

	if count > 1 {
		compressed += toString(count)
	}
	compressed += string(input[len(input)-1])

	return compressed
}

func toString(n int) string {
	if n == 0 {
		return "0"
	}
	var s string
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
