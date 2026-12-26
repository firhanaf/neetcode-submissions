func hasDuplicate(nums []int) bool {
    maps := make(map[int]int)
	for _, v := range nums {
		maps[v]++
			if maps[v] > 1 {
		return true
	}

	}
	return false
}
