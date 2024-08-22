package sprint

func SortWordArr(a []string) []string {
	sortSlice := func(slice []string, less func(i, j int) bool) {
		for i := 0; i < len(slice)-1; i++ {
			for j := i + 1; j < len(slice); j++ {
				if less(j, i) {
					slice[i], slice[j] = slice[j], slice[i]
				}
			}
		}
	}

	less := func(i, j int) bool {
		return a[i] < a[j]
	}

	sortSlice(a, less)
	return a
}
