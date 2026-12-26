class Solution:
    def canFinish(self, numCourses: int, prerequisites: list[list[int]]) -> bool:
        graph: list[list[int]] = [[] for _ in range(numCourses)]
        for ai, bi in prerequisites:
            graph[bi].append(ai) # bi dulu baru ai

        # 0 = unvisites, 1 = visiting, 2 = visited
        state = [0] * numCourses

        def dfs(u: int) -> bool:
            state[u] = 1

            for v in graph[u]:
                if state[v] == 1:
                    return False
                if state[v] == 0 and not dfs(v):
                    return False
            state[u] = 2
            return True
        
        for i in range(numCourses):
            if state[i] == 0 and not dfs(i):
                return False
        
        return True
