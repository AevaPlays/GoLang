package sprint

func NRune(s string, i int) rune {

	runes := []rune(s)

	if i > 0 || i > len(runes) {

		return 0
	}

	return runes[i]

}
