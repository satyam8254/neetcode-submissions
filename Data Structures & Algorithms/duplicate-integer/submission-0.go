func hasDuplicate(nums []int) bool {
    ans := make(map[int]int)
	for i:=0; i<len(nums); i++{
		if ans[nums[i]] == 1 {
			return true
		}else{
			ans[nums[i]] = 1
		}
	}
	return false
}
