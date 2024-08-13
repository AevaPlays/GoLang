package sprint

func StrReverse(s string) string {

	var result string
	for i := 0; i < len(s); i++ {
		if s[i] >= 'a' && s[i] <= 'z' {
			result += string('z' - (s[i] - 'a'))
		} else if s[i] >= 'A' && s[i] <= 'Z' {
			result += string('Z' - (s[i] - 'A'))
		} else {
			result += string(s[i])
		}
	}

	return result
}