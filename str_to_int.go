package sprint

func StrToInt(s string) int {
    if len(s) == 0 {
        return 0
    }

    sign := 1
    index := 0

    // Check for a sign at the beginning of the string
    if s[0] == '-' {
        sign = -1
        index++
    } else if s[0] == '+' {
        index++
    }

    result := 0

    // Iterate over the remaining characters
    for ; index < len(s); index++ {
        ch := s[index]

        // If the character is not a digit, return 0
        if ch < '0' || ch > '9' {
            return 0
        }

        // Convert the character to an integer and accumulate the result
        result = result*10 + int(ch-'0')
    }

    return result * sign
}
