package sprint

func BalanceOut(arr []bool) []bool {
    trueCount := 0
    falseCount := 0

    // Count the number of true and false values
    for _, val := range arr {
        if val {
            trueCount++
        } else {
            falseCount++
        }
    }

    // Determine how many more true or false values are needed
    if trueCount > falseCount {
        toAdd := trueCount - falseCount
        // Append `toAdd` number of false values
        arr = append(arr, make([]bool, toAdd)...)
    } else if falseCount > trueCount {
        toAdd := falseCount - trueCount
        // Append `toAdd` number of true values
        arr = append(arr, make([]bool, toAdd)...)
        // Set the newly added values to true
        for i := len(arr) - toAdd; i < len(arr); i++ {
            arr[i] = true
        }
    }

    return arr
}