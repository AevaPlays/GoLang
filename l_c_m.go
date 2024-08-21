package speint

func GCD(a, b int) int {
    if b == 0 {
        return a
    }
    return GCD(b, a % b)
}

func LCM(a, b int) int {
    return abs(a * b) / GCD(a, b)
}

func abs(x int) int {
    if x < 0 {
        return -x
    }
    return x
}

