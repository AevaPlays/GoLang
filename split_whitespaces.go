package sprint

func SplitWhitespaces(s string) []string {
    var result []string = make([]string, 0)
    var temp string

    for _, char := range s {
        if char == ' ' || char == '\n' || char == '\t' || char == '\r' || char == '\v' {
            if temp != "" {
                result = append(result, temp)
                temp = ""
            } else {
                temp += string(char)
            }

    if temp != "" {
        result = append(result, temp)
    }

    return result
}