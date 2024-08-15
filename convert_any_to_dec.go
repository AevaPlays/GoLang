package sprint

import (
	"math"
	"strings"
)

func ConvertAnyToDec(s string, base string) int {

	if len(base) < 2 || strings.Contains(base, "+") || strings.Contains(base, "-") {
		return 0
	}

	charSet := make(map[rune]bool)
	for _, char := range base {
		if charSet[char] {
			return 0
		}
		charSet[char] = true
	}

	decimalValue := 0
	baseLen := len(base)
	sLen := len(s)

	for i := 0; i < sLen; i++ {
		digitValue := -1
		for j := 0; j < baseLen; j++ {
			if s[i] == base[j] {
				digitValue = j
				break
			}
		}

		if digitValue == -1 {
			return 0
		}

		power := sLen - i - 1
		decimalValue += digitValue * int(math.Pow(float64(baseLen), float64(power)))
	}

	return decimalValue
}
