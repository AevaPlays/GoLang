package sprint

func Payout(amount int, denominations []int) (payout []int) {
	sortDescending(denominations) // Sort denominations in descending order

	for _, denom := range denominations {
		for amount >= denom {
			amount -= denom
			payout = append(payout, denom)
		}
		if amount == 0 {
			return payout
		}
	}

	// If we finish the loop and amount is not zero, return an empty slice
	return nil
}

func sortDescending(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if arr[j] < arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
}
