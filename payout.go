package sprint

func Payout(amount int, denominations []int) (payout []int) {
	sort(denominations) // Sort denominations in descending order

	originalAmount := amount // Preserve the original amount

	for _, denom := range denominations {
		for amount >= denom {
			amount -= denom
			payout = append(payout, denom)
		}
	}

	if amount != 0 {
		return []int{} // Return an empty slice if the exact amount can't be paid
	}

	return payout
}

func sort(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if arr[j] < arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
}
