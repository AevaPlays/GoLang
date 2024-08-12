package sprint

// FilterBySum filters out subarrays where the sum of elements is lower than the limit
func FilterBySum(arr [][]int, limit int) [][]int {
    result := [][]int{} // Initialize an empty 2D slice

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

    return result // Return the filtered 2D array
}
