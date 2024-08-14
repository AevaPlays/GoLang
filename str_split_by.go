package sprint

func StrSplitBy(s, sep string) []string {
    if s == "" {
        return []string{}
    }
    var result []string
    sepLen := len(sep)
    for {
        index := -1
        for i := 0; i <= len(s)-sepLen; i++ {
            if s[i:i+sepLen] == sep {
                index = i
                break
            }
        }
        if index == -1 {
            break
        }
        result = append(result, s[:index])
        s = s[index+sepLen:]
    }
    result = append(result, s)
    return result
}