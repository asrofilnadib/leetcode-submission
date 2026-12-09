func combinationSum(candidates []int, target int) [][]int {
    res := [][]int{}
    path := []int{}

    var dfs func(start, remaining int)
    dfs = func(start, remaining int) {
        if remaining == 0 {
            res = append(res, append([]int{}, path...))
            return
        }
        if remaining < 0 {
            return
        }

        for i := start; i < len(candidates); i++ {
            path = append(path, candidates[i])
            dfs(i, remaining - candidates[i])
            path = path[:len(path)-1]
        }
    }

    dfs(0, target)
    return res
}
