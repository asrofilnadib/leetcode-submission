func subsets(nums []int) [][]int {
    out := [][]int{{}}

    for _, x := range nums {
        n := len(out)
        for i := 0; i < n; i++ {
            newSubset := append([]int{}, out[i]...)
            newSubset = append(newSubset, x)
            out = append(out, newSubset)
        }
    }

    return out
}
