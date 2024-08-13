package sprint

func GetLastRune(s string) rune {

	space := len(s) - 1
	result := []rune(s)[space]
	return result

}