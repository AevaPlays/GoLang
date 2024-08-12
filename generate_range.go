package sprint

func GenerateRange(min, max int) []int {

	if min > max {

		return nil
		// var slice []int      nil slice
		/* s2 := []int{}         non-nil, empty slice
		s3 := make([]int, 0)    non-nil, empty slice */
	}

	slice := []int{}

	for i := min; i < max; i++ {
		slice = append(slice, i)

	}

	return slice
}