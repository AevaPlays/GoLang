package sprint

//import "strconv"

func IntVsFloat(i int, f float32) string {

	var text string
	convert_i := float32(i)

	if convert_i > f {

		text := "Integer"
		return text
	} else if convert_i < f {

		text := "Float"
		return text
	} else if convert_i == f {

		text := "Same"
		return text
	}

	return text

}
