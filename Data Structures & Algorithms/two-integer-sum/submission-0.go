func twoSum(nums []int, target int) []int {
    maps := make(map[int]int)
	for i, v := range nums {
		complement := target - v
		if idx, ok := maps[complement]; ok {
			return []int{idx, i}
		}
		maps[v] = i
	}
	return []int{}
}
