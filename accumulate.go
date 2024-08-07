package sprint

func Accumulate(n int) int {

	var sum int

	if n > 0 {

		sum := (n * (n + 1)) / 2
		return sum

	} else if n < 0 {

		sum := 0
		return sum
	}

	return sum

}
