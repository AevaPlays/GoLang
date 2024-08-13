package sprint

func IsNumeric(s string) bool {

	text := []rune(s)
	length := len(text)

	for i := 0; i < length; i++ {

		if text[i] < 48 || text[i] > 57 {

			return false
		}
	}

	return true

}