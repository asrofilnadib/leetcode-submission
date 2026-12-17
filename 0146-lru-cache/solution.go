type Node struct {
    key, val int
    prev, next *Node
}

type LRUCache struct {
    cap int
    cache map[int]*Node
    head, tail *Node
}

func Constructor(capacity int) LRUCache {
    h, t := &Node{}, &Node{}
    h.next, t.prev = t, h
    return LRUCache{
        cap: capacity,
        cache: make(map[int]*Node),
        head: h,
        tail: t,
    }
}

func (this *LRUCache) remove(n *Node) {
    n.prev.next = n.next
    n.next.prev = n.prev
}

func (this *LRUCache) insertFront(n *Node) {
    n.next = this.head.next
    n.prev = this.head
    this.head.next.prev = n
    this.head.next = n
}

func (this *LRUCache) Get(key int) int {
    n, ok := this.cache[key]

    if !ok {
        return -1
    }
    this.remove(n)
    this.insertFront(n)
    return n.val
}

func (this *LRUCache) Put(key int, value int) {
    if n, ok := this.cache[key]; ok {
        n.val = value
        this.remove(n)
        this.insertFront(n)
        return
    }

    n := &Node{key: key, val: value}
    this.cache[key] = n
    this.insertFront(n)

    if len(this.cache) > this.cap {
        lru := this.tail.prev
        this.remove(lru)
        delete(this.cache, lru.key)
    }
}
