package sprint

func bubbleSort(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
}

func Overlap(arr1, arr2 []int) []int {
	if len(arr1) == 1 && len(arr2) == 1 {
		if arr1[0] == arr2[0] {
			return []int{arr1[0]}
		}
		return []int{}
	}

	count1 := make(map[int]int)
	count2 := make(map[int]int)
	
	for _, num := range arr1 {
		count1[num]++
	}

	for _, num := range arr2 {
		count2[num]++
	}

	var common []int
	for num, countInArr1 := range count1 {
		if countInArr2, exists := count2[num]; exists {
			minCount := countInArr1
			if countInArr2 < minCount {
				minCount = countInArr2
			}
			for i := 0; i < minCount; i++ {
				common = append(common, num)
			}
		}
	}

	bubbleSort(common)
	return common
}
