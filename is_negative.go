package sprint

func IsNegative(n int) bool {

	var output bool

	if n < 0 {
		output := true
		return output

	} else if n >= 0 {
		output := false
		return output
	}

	return output
}
