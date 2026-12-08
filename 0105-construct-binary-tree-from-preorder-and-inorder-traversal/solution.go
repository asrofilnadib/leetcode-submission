/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func buildTree(preorder []int, inorder []int) *TreeNode {
    pos := make(map[int]int, len(inorder))
    for i, v := range inorder {
        pos[v] = i
    }

    preIdx := 0

    var dfs func(int, int) *TreeNode
    dfs = func(l, r int) *TreeNode {
        if l > r {
            return nil
        }

        val := preorder[preIdx]
        preIdx++
        root := &TreeNode{Val: val}
        i := pos[val]

        root.Left = dfs(l, i-1)
        root.Right = dfs(i+1, r)
        return root
    }

    return dfs(0, len(inorder)-1)
}
