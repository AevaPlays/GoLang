package sprint

func IsSorted(f func(a, b string) int, arr []string, ascending bool) bool {
    n := len(arr)
    
    if ascending {
        for i := 0; i < n-1; i++ {
            if f(arr[i], arr[i+1]) > 0 {
                return false
            }
        }
    } else {
        for i := 0; i < n-1; i++ {
            if f(arr[i], arr[i+1]) < 0 {
                return false
            }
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