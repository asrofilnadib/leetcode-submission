class MyHashSet:

    def __init__(self):
        self.cap = 1000
        self.buckets = [[] for _ in range(self.cap)]

    def _idx(self, key: int) -> int:
        return key % self.cap

    def add(self, key: int) -> None:
        b = self.buckets[self._idx(key)]
        if key not in b:
            b.append(key)

    def remove(self, key: int) -> None:
        b = self.buckets[self._idx(key)]
        if key in b:
            b.remove(key)

    def contains(self, key: int) -> bool:
        return key in self.buckets[self._idx(key)]


# Your MyHashSet object will be instantiated and called as such:
# obj = MyHashSet()
# obj.add(key)
# obj.remove(key)
# param_3 = obj.contains(key)
