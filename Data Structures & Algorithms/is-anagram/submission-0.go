func isAnagram(s string, t string) bool {
	new_s := []rune(s)
	new_t := []rune(t)
	count := make(map[rune]int)
	if len(s) == len(t) {
		for _, c := range new_s {
			count[c]++
		}
		for _, c := range new_t {
			count[c]--
			if count[c] < 0 {
				return false
			}
		}
        return true
	}else {
        return false
    }
}
