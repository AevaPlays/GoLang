package sprint

func Doop(a int, op string, b int) int {

	var result int

	switch op {
	case "+":
		result := a + b
		return result

	case "-":
		result := a - b
		return result

	case "*":
		result := a * b
		return result

	case "/":
		if b > 0 || b < 0 {

			result := a / b
			return result
		} else {

			result := 0
			return result
		}

	case "%":
		result := a % b
		return result

	default:
		result := 0
		return result
	}

	return result

}
