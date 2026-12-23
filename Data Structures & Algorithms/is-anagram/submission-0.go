func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	smap := make(map[rune]int)
	for _, v := range s {
		smap[v]++
	}
	for _, w := range t {
		smap[w]--
		if smap[w] < 0 {
			return false
		}
	}
	return true
}
