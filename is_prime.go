package sprint

func IsPrime(n int) bool {
    if n <= 1 {
        return false // Prime numbers are greater than 1
    }
    if n == 2 || n == 3 {
        return true // 2 and 3 are prime numbers
    }
    if n%2 == 0 || n%3 == 0 {
        return false // Eliminate multiples of 2 and 3
    }

    // Check for factors from 5 up to the square root of n
    for i := 5; i*i <= n; i += 6 {
        if n%i == 0 || n%(i+2) == 0 {
            return false
        }
    }
    return true
}