func FilterBySum(arr [][]int, limit int) [][]int {
    result := [][]int{}
    
    for _, subarray := range arr {
        sum := 0
        for _, num := range subarray {
            sum += num
        }
        if sum >= limit {
            result = append(result, subarray) // Add subarray if its sum meets the condition
        }
    }
    
    return result
}
