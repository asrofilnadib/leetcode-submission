type KthLargest struct {
    k int
    heap []int // heap[0] dummy
}


func Constructor(k int, nums []int) KthLargest {
    h := KthLargest{
        k: k,
        heap: []int{0},
    }
    for _, v := range nums {
        h.push(v)
        if h.size() > k {
            h.popMin()
        }
    }
    return h
}

func (h *KthLargest) push(val int) {
    h.heap = append(h.heap, val)
    i := len(h.heap) - 1
    for i > 1 && h.heap[i] < h.heap[i/2] {
        h.heap[i], h.heap[i/2] = h.heap[i/2], h.heap[i]
        i /= 2
    }
}

func (this *KthLargest) Add(val int) int {
    this.push(val)
    if this.size() > this.k {
        this.popMin()
    }
    return this.heap[1]
}

func (h *KthLargest) size() int {
    return len(h.heap) - 1
}

func (h *KthLargest) popMin() {
    n := len(h.heap)
    if n <= 1 {
        return
    }

    h.heap[1] = h.heap[n-1]
    h.heap = h.heap[:n-1]
    h.parcelateDown(1)
}

func (h *KthLargest) parcelateDown(i int) {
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

/**
 * Your KthLargest object will be instantiated and called as such:
 * obj := Constructor(k, nums);
 * param_1 := obj.Add(val);
 */
