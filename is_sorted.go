package sprint

func IsSorted(f func(a, b string) int, arr []string) bool {
    isAscending := true
    isDescending := true

    n := len(arr)
    for i := 0; i < n-1; i++ {
        comparison := f(arr[i], arr[i+1])
        if comparison > 0 {
            isAscending = false
        }
        if comparison < 0 {
            isDescending = false
        }
    }
    
    return isAscending || isDescending
}

func StrCompare(a, b string) int {
    if a < b {
        return -1
    } else if a > b {
        return 1
    }
    return 0
}