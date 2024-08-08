package sprint

func AlphaNumber(n int) string {
	if n == 0 {
		return "a"
	}

	var str string
	negative := false

	if n < 0 {
		negative = true
		n = -n
	}

	for n > 0 {
		digit := n % 10
		str = string('a'+digit) + str
		n /= 10
	}

	if negative {
		str = "-" + str
	}

	return str
}