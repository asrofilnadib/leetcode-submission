func containsDuplicate(nums []int) bool {
    ans := make(map[int]bool)

    for _, x := range nums {
        if ans[x] {
            return true
        }
        ans[x] = true
    }
    return false
}
