type MaxHeap struct {
    heap [][]int
}

func dist2(p []int) int {
    return p[0]*p[0] + p[1]*p[1]
}

func (h *MaxHeap) size() int {
    return len(h.heap) - 1
}

func (h *MaxHeap) push(p []int) {
    h.heap = append(h.heap, p)
    i := len(h.heap) - 1

    for i > 1 && dist2(h.heap[i]) > dist2(h.heap[i/2]) {
        h.heap[i], h.heap[i/2] = h.heap[i/2], h.heap[i]
        i /= 2
    }
}

func (h *MaxHeap) popMax() []int {
    n := len(h.heap)
    if n == 1 {
        return nil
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

        if right < n && dist2(h.heap[right]) > dist2(h.heap[left]) && dist2(h.heap[i]) < dist2(h.heap[right]) {
            largest = right
        } else if dist2(h.heap[i]) < dist2(h.heap[left]) {
            largest = left
        } else {
            break
        }

        h.heap[i], h.heap[largest] = h.heap[largest], h.heap[i]
        i = largest
    }
}

func kClosest(points [][]int, k int) [][]int {
    h := &MaxHeap{heap: [][]int{{}}}

    for _, v := range points {
        h.push(v)
        if h.size() > k {
            h.popMax()
        }
    }

    out := make([][]int, 0, k)
    for h.size() > 0 {
        out = append(out, h.popMax())
    }

    return out
}
