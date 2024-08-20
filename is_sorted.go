package sprint

func IsSorted(f func(a, b string) int, arr []string) bool {
	for i := 0; i < len(arr)-1; i++ {
		if f(arr[i], arr[i+1]) > 0 {
			return false
		}
	}
	return true
}

func StrCompare(a, b string) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	}
	return 0
}