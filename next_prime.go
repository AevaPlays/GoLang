package sprint

func IsPrime(n int) bool {
    if n <= 1 {
        return false
    }
    if n == 2 || n == 3 {
        return true
    }
    if n%2 == 0 || n%3 == 0 {
        return false
    }
    for i := 5; i*i <= n; i += 6 {
        if n%i == 0 || n%(i+2) == 0 {
            return false
        }
    }
    return true
}

func NextPrime(n int) int {
    if n <= 1 {
        return 2 // The smallest prime number is 2
    }
    if IsPrime(n) {
        return n // Return the number itself if it's prime
    }
    // Increment the number and check for the next prime
    next := n + 1
    for !IsPrime(next) {
        next++
    }
    return next
}