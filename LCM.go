package sprint

func LCM(a, b int) int {
    return abs(a * b) / GCD(a, b)
}
