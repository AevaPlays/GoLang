package sprint

func BetweenLimits(from, to rune) string {

	var result string
	from_int := int(from)
	to_int := int(to)

	if from_int > to_int {

		from_int, to_int = to_int, from_int
	}

	for i := from_int + 1; i < to_int; i++ {
		result += string(rune(i))

	}

	return result

}
