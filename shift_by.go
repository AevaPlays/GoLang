package sprint

func ShiftBy(r rune, step int) string {

	var calculate int32 = int32(r) + int32(step)
	var output string = string(calculate)
	return output

}
