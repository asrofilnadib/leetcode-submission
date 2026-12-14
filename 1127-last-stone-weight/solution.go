type MaxHeap struct {
    heap []int
}

func newMaxHeap(vals []int) *MaxHeap {
    h := &MaxHeap{heap: []int{0}}
    for _, v := range vals {
        h.push(v)
    }
    return h
}

func (h *MaxHeap) size() int {
    return len(h.heap) - 1
}

func (h *MaxHeap) push(val int) {
    h.heap = append(h.heap, val)
    i := len(h.heap)-1

    for i > 1 && h.heap[i] > h.heap[i/2] {
        h.heap[i], h.heap[i/2] = h.heap[i/2], h.heap[i]
        i /= 2
    }
}

func (h *MaxHeap) popMax() int {
    n := len(h.heap)
    if n <= 1 {
        return 0
    }
    if n == 2 {
        v := h.heap[1]
        h.heap = h.heap[:1]
        return v
    }

    res := h.heap[1]
    h.heap[1] = h.heap[n-1]
    h.heap = h.heap[:n-1]
    h.parcelateDown(1)
    return res
}

func (h *MaxHeap) parcelateDown(i int) {
    n := len(h.heap)
    for 2*i < n {
        left := 2 * i
        right := 2 * i + 1
        largest := left

        if right < n && h.heap[right] > h.heap[left] && h.heap[i] < h.heap[right] {
            largest = right
        } else if h.heap[i] < h.heap[left] {
            largest = left
        } else {
            break
        }

        h.heap[i], h.heap[largest] = h.heap[largest], h.heap[i]
        i = largest
    }
}

func lastStoneWeight(stones []int) int {
    h := newMaxHeap(stones)

    for h.size() >= 2 {
        y := h.popMax()
        x := h.popMax()
        if x != y {
            h.push(y - x)
        }
    }

    if h.size() == 0 {
        return 0
    }

    return h.heap[1]
}
