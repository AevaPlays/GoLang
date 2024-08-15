package sprint

import (
	//"fmt"
	"math"
)

func ConvertAnyToAny(nbr, baseFrom, baseTo string) string {
	decimalValue := 0
	baseFromLen := len(baseFrom)
	nbrLen := len(nbr)

	for i := 0; i < nbrLen; i++ {
		digitValue := -1
		for j := 0; j < baseFromLen; j++ {
			if nbr[i] == baseFrom[j] {
				digitValue = j
				break
			}
		}

		if digitValue == -1 {
			return "NV"
		}

		power := nbrLen - i - 1
		decimalValue += digitValue * int(math.Pow(float64(baseFromLen), float64(power)))
	}

	if decimalValue == 0 {
		return string(baseTo[0])
	}

	baseToLen := len(baseTo)
	result := ""

	for decimalValue > 0 {
		remainder := decimalValue % baseToLen
		result = string(baseTo[remainder]) + result
		decimalValue /= baseToLen
	}

	return result
}
