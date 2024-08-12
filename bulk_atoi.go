package sprint

// StrToInt converts a single string to an integer, returning 0 for invalid inputs
func StrToInt(s string) int {
    result := 0
    isNegative := false
    start := 0
    
    if len(s) == 0 {
        return 0
    }
    
    // Check if the number is negative
    if s[0] == '-' {
        isNegative = true
        start = 1
    }
    
    // Convert each character to an integer
    for i := start; i < len(s); i++ {
        digit := s[i] - '0'
        if digit < 0 || digit > 9 {
            return 0 // Return 0 if it's not a valid digit
        }
        result = result*10 + int(digit)
    }
    
    if isNegative {
        result = -result
    }
    
    return result
}

// BulkAtoi converts an array of strings to an array of integers
func BulkAtoi(arr []string) []int {
    result := []int{}
    
    for _, str := range arr {
        result = append(result, StrToInt(str))
    }
    
    return result
}
