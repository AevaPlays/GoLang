package sprint

func LongestCommonSubstr(str1, str2 string) string {
	m, n := len(str1), len(str2)
	if m == 0 || n == 0 {
		return ""
	}

	// Initialize the DP table
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	maxLen := 0
	endIndex := 0

	// Fill the DP table
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if str1[i-1] == str2[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
				if dp[i][j] > maxLen {
					maxLen = dp[i][j]
					endIndex = i
				}
			} else {
				dp[i][j] = 0
			}
		}
	}

	// Extract the longest common substring
	if maxLen == 0 {
		return ""
	}

	return str1[endIndex-maxLen : endIndex]
}