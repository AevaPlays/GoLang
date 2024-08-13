package sprint

func StrReverse(s string) string {

	runes := []rune(s)
	s_start := 0
	s_end := len([]rune(s)) - 1

	for s_start < s_end {

		runes[s_end], runes[s_start] = runes[s_start], runes[s_end]
		s_end--
		s_start++
	}

	return string(runes)
}