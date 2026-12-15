type MinHeap struct {
    k int
    heap []int
}

func (h *MinHeap) size() int {
    return len(h.heap) - 1
}

func (h *MinHeap) push(val int) {
    h.heap = append(h.heap, val)
    i := len(h.heap) - 1

    for i > 1 && h.heap[i] < h.heap[i/2] {
        h.heap[i], h.heap[i/2] = h.heap[i/2], h.heap[i]
        i /= 2
    }
}

func (h *MinHeap) popMin() {
    n := len(h.heap)
    h.heap[1] = h.heap[n-1]
    h.heap = h.heap[:n-1]
    h.parcelateDown(1)
}

func (h *MinHeap) parcelateDown(i int) {
    n := len(h.heap)

    for 2*i < n {
        left := 2 * i
        right := 2 * i + 1
        smallest := left

        if right < n && h.heap[left] > h.heap[right] && h.heap[i] > h.heap[right] {
            smallest = right
        } else if h.heap[i] > h.heap[left] {
            smallest = left
        } else {
            break
        }

        h.heap[i], h.heap[smallest] = h.heap[smallest], h.heap[i]
        i = smallest
    }
}

func findKthLargest(nums []int, k int) int {
    h := &MinHeap{
        k: k,
        heap: []int{0},
    }

    for _, v := range nums {
        h.push(v)

        if h.size() > k {
            h.popMin()
        }
    }

    if h.size() == 0 {
        return 0
    }
    
    return h.heap[1]
}
