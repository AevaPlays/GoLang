package sprint

func ToUpperCase(s string) string {

	var result string

	text := []rune(s)
	length := len(text)

	//A - 65, a - 97  +32/-32

	for i := 0; i < length; i++ {

		if text[i] >= 97 && text[i] <= 122 {

			result += string(text[i] - 32)
		}

		if text[i] > 122 || text[i] < 96 {

			result += string(text[i])
		}
	}

	return result

}