class Solution:
    def orangesRotting(self, grid: list[list[int]]) -> int:
        ROWS, COLS = len(grid), len(grid[0])
        visit = set()
        queue = deque()
        fresh = 0

        for r in range(ROWS):
            for c in range(COLS):
                if grid[r][c] == 2:
                    queue.append((r, c))
                elif grid[r][c] == 1:
                    fresh += 1
        
        if fresh == 0:
            return 0
        
        minutes = 0
        dirs = (
            (0, 1), (0, -1), (1, 0), (-1, 0)
        )

        while queue and fresh > 0:
            for _ in range(len(queue)):
                r, c = queue.popleft()
                if r == ROWS and c == COLS:
                    return minutes
                
                for dr, dc in dirs:
                    nr, nc = r+dr, c+dc
                    if (
                        min(nr, nc) < 0
                        or nr == ROWS
                        or nc == COLS
                        or (nr, nc) in visit
                        or grid[nr][nc] != 1
                    ):
                        continue
                        
                    grid[nr][nc] = 2
                    fresh -= 1
                    queue.append((nr, nc))
            minutes += 1
        return minutes if fresh == 0 else -1
