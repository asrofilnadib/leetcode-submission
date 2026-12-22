class Solution:
    def maxAreaOfIsland(self, grid: list[list[int]]) -> int:
        if not grid:
            return 0
        
        rows, cols = len(grid), len(grid[0])
        island = 0
        visit = set()

        def dfs(r, c):
            if (
                r < 0 or c < 0
                or r >= rows or c >= cols
                or (r, c) in visit
                or grid[r][c] == 0
            ):
                return 0
            
            visit.add((r, c))
            return (
                1
                + dfs(r + 1, c)
                + dfs(r - 1, c)
                + dfs(r, c + 1)
                + dfs(r, c - 1) 
            )

        for r in range(len(grid)):
            for c in range(len(grid[0])):
                if grid[r][c] == 1 and (r, c) not in visit:
                    island = max(island, dfs(r, c))
        
        return island
