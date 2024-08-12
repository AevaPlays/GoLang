package sprint

func RemoveElementsInRange(arr []float64, from, to int) []float64 {
    // Ensure 'from' is less than 'to'. If not, swap them.
    if from > to {
        from, to = to, from
    }

    // Handle cases where 'from' or 'to' are out of bounds
    if from < 0 {
        from = 0
    }
    if to > len(arr) {
        to = len(arr)
    }

    // If 'from' is greater than or equal to 'to', return the array as-is
    if from >= to {
        return arr
    }

    // Remove elements between 'from' (inclusive) and 'to' (exclusive)
    result := append(arr[:from], arr[to:]...)

    return result
}
