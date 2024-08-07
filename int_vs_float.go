package sprint

import "strconv"

func IntVsFloat(i int, f float32) (string, string) {

	convert_i := strconv.Itoa(i)
	float_f := float64(f)
	convert_f := strconv.FormatFloat(float_f, 'f', -1, 32)
	return convert_i, convert_f

}
