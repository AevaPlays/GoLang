package sprint

func IsLower(s string) bool {

	text := []rune(s)
	length := len(text)

	for i := 0; i < length; i++ {

		if text[i] < 97 || text[i] > 122 {

			return false
		}
	}

	return true

}