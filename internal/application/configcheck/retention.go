package configcheck

import (
	"container/heap"
	"sort"
)

// retainedFindings keeps at most limit findings in deterministic order while
// callers retain exact totals separately.
type retainedFindings struct {
	limit     int
	items     findingHeap
	truncated bool
}

func newRetainedFindings(limit int) *retainedFindings {
	return &retainedFindings{limit: limit}
}

func (r *retainedFindings) add(finding Finding) {
	if r.limit <= 0 {
		r.truncated = true
		return
	}
	if len(r.items) < r.limit {
		heap.Push(&r.items, finding)
		return
	}
	if findingLess(finding, r.items[0]) {
		heap.Pop(&r.items)
		heap.Push(&r.items, finding)
	}
	r.truncated = true
}

func (r *retainedFindings) final() ([]Finding, bool) {
	findings := make([]Finding, len(r.items))
	copy(findings, r.items)
	sort.Slice(findings, func(i, j int) bool {
		return findingLess(findings[i], findings[j])
	})
	return findings, r.truncated
}

// findingHeap is a max-heap on the canonical finding order so the largest
// retained finding can be evicted first.
type findingHeap []Finding

func (h findingHeap) Len() int { return len(h) }

func (h findingHeap) Less(i, j int) bool { return findingLess(h[j], h[i]) }

func (h findingHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *findingHeap) Push(value any) {
	*h = append(*h, value.(Finding)) //nolint:forcetypeassert // findingHeap stores only Finding values.
}

func (h *findingHeap) Pop() any {
	old := *h
	last := old[len(old)-1]
	*h = old[:len(old)-1]
	return last
}
