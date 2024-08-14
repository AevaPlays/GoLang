package sprint

func NbrBase(n int, base string) string {

	var result string

	for _, char := range base {
		if char == '+' || char == '-' || len(base) < 2 {
			return "NV"
		}
	}

	isNegative := n < 0
	if isNegative {
		n = -n
	}

	if n == 0 {
		return string(base[0])
	}

	for n > 0 {

		quotient := n / len(base)
		remainder := n % len(base)
		result = string(base[remainder]) + result
		n = quotient
	}

	if isNegative {
		result = "-" + result
		return result
	}

	return result

}
