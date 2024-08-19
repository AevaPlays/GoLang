package sprint

func ToThePowerRecursive(n int, power int) int {
    if power < 0 {
        return 0 // Return 0 for negative powers
    }
    if power == 0 {
        return 1 // Base case: any number to the power of 0 is 1
    }
    return n * ToThePowerRecursive(n, power - 1) // Recursive case
}