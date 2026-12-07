func findKthLargest(nums []int, k int) int {
	target := len(nums) - k
	
	var quickSelect func(s, e int) int
	quickSelect = func(s, e int) int {
		if s >= e {
			return nums[s]
		}
		
		pivot := nums[e]
		left := s
		
		for i := s; i < e; i++ {
            if nums[i] < pivot {
                nums[i], nums[left] = nums[left], nums[i]
			    left++
            }
		}
		nums[e], nums[left] = nums[left], pivot
		
		if left == target {
			return nums[left]
		}
		if left < target {
			return quickSelect(left + 1, e)
		}
		return quickSelect(s, left - 1)
	}
	
	return quickSelect(0, len(nums)-1)
}
