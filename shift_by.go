package sprint

func ShiftBy(r rune, step int) rune {

	output := int32(r) + int32(step)

	if output > 'z' {

		return rune(output - 26)

	}

	if output < 'z' {

		return rune(output + 26)

	}

	return rune(output)
}
