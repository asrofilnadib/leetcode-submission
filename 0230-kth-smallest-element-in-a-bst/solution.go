/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func kthSmallest(root *TreeNode, k int) int {
    ans := 0
    
    var dfs func(*TreeNode)
    dfs = func(node *TreeNode) {
        if node == nil || k == 0 {
            return
        }
        dfs(node.Left)
        if k == 0 {
            return
        }
        k--
        if k == 0 {
            ans = node.Val
            return
        }
        dfs(node.Right)
    }

    dfs(root)
    return ans
}
