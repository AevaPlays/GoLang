package sprint

func ToCapitalCase(s string) string {

	var result string

	text := []rune(s)
	length := len(text)

	if length == 0 {
		return result
	}

	//first character seperatly so ' ' can work
	if text[0] >= 97 && text[0] <= 122 {
		result += string(text[0] - 32)
	} else {
		result += string(text[0])
	}

	for i := 1; i < length; i++ {
		if (text[i-1] > 31 && text[i-1] < 48 || text[i-1] > 57 && text[i-1] < 65 || text[i-1] > 90 && text[i-1] < 97 || text[i-1] > 122) && text[i] >= 97 && text[i] <= 122 {
			result += string(text[i] - 32)
		} else if text[i] >= 65 && text[i] <= 90 && text[i-1] != ' ' {
			result += string(text[i] + 32)
		} else {
			result += string(text[i])
		}
	}

	return result
}
