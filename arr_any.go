package sprint

func ArrAny(f func(string) bool, a []string) bool {

	for _, v := range a {
		if f(v) {
			return true
		}
	}
	return false
}

func IsUpper(s string) bool {

	text := []rune(s)
	length := len(text)

	for i := 0; i < length; i++ {

		if text[i] < 65 || text[i] > 90 {

			return false
		}
	}

	return true

}

func IsAlphanumeric(s string) bool {

	text := []rune(s)
	length := len(text)

	for i := 0; i < length; i++ {

		if (text[i] >= 48 && text[i] <= 57) || (text[i] >= 65 && text[i] <= 90) || (text[i] < 97 && text[i] > 122) {

			return true
		}
	}

	return true

}

func IsLower(s string) bool {
	for _, r := range s {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return true
}
