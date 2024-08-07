package sprint

func IsLeapYear(year int) bool {

	if year%4 == 0 && year%100 != 0 || year%400 == 0 {

		result := true
		return result

	} else {

		result := false
		return result

	}
}
