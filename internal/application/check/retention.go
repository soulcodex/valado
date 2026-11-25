package check

import (
	"container/heap"
	"sort"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

// retainedFindings keeps the smallest finding IDs in bounded memory. The
// smallest-ID set is independent of evidence order, so output stays
// deterministic under permutations while counts remain exact.
type retainedFindings struct {
	limit     int
	items     findingHeap
	seen      map[string]struct{}
	truncated bool
}

func newRetainedFindings(limit int) *retainedFindings {
	return &retainedFindings{
		limit: limit,
		seen:  make(map[string]struct{}, limit),
	}
}

func (r *retainedFindings) add(finding domainanalysis.Finding) {
	if r.limit <= 0 {
		r.truncated = true
		return
	}
	key := finding.ID().String()
	if _, ok := r.seen[key]; ok {
		return
	}
	if len(r.items) < r.limit {
		heap.Push(&r.items, finding)
		r.seen[key] = struct{}{}
		return
	}
	if key < r.items[0].ID().String() {
		evicted := heap.Pop(&r.items).(domainanalysis.Finding) //nolint:forcetypeassert // findingHeap stores only domainanalysis.Finding values.
		delete(r.seen, evicted.ID().String())
		heap.Push(&r.items, finding)
		r.seen[key] = struct{}{}
	}
	r.truncated = true
}

func (r *retainedFindings) final() ([]Finding, bool) {
	retained := make([]domainanalysis.Finding, len(r.items))
	copy(retained, r.items)
	sort.Slice(retained, func(i, j int) bool {
		return retained[i].ID().String() < retained[j].ID().String()
	})
	findings := make([]Finding, 0, len(retained))
	for _, finding := range retained {
		findings = append(findings, findingFromDomain(finding))
	}
	return findings, r.truncated
}

// findingHeap is a max-heap on finding ID so the largest retained ID can be
// evicted first.
type findingHeap []domainanalysis.Finding

func (h findingHeap) Len() int { return len(h) }

func (h findingHeap) Less(i, j int) bool {
	return h[i].ID().String() > h[j].ID().String()
}

func (h findingHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *findingHeap) Push(value any) {
	*h = append(*h, value.(domainanalysis.Finding)) //nolint:forcetypeassert // findingHeap stores only domainanalysis.Finding values.
}

func (h *findingHeap) Pop() any {
	old := *h
	last := old[len(old)-1]
	*h = old[:len(old)-1]
	return last
}
