package sprint

func StrLength(s string) []int {

	runes := []rune(s)
	numRunes := len(runes)
	byteLength := len(s)

	return []int{numRunes, byteLength}

}
