package sprint

// FilterBySum filters subarrays where the sum of elements is >= limit
func FilterBySum(arr [][]int, limit int) [][]int {
    var result [][]int // Initialize an empty 2D slice to store the result

    // Iterate over each subarray
    for _, subarray := range arr {
        sum := 0
        // Calculate the sum of the current subarray
        for _, num := range subarray {
            sum += num
        }
        // Check if the sum is greater than or equal to the limit
        if sum >= limit {
            result = append(result, subarray) // Add the subarray to the result
        }
    }

    // Return the result which is either empty or contains the filtered subarrays
    return result
}
