package sprint

func ShiftBy(r rune, step int) rune {

	output := int32(r) + int32(step)
	var z int32 = 123
	var a int32 = 97

	if output > z {

		return rune(output - 26)

	} else if output < a {

		return rune(output + 26)

	} else if step < 1 {

		return rune(output)
	}
	return rune(output)
}
