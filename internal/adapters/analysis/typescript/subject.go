package typescript

import (
	"context"

	"github.com/soulcodex/valado/internal/adapters/analysis/collector"
)

func (a *Adapter) checkSubjectRoots(ctx context.Context, analysisRoot string) error {
	roots := append(append([]string{}, a.subjectRoots...), analysisRoot)
	subject, err := collector.NewSubjectRoots(ctx, roots)
	if err != nil {
		return err
	}
	candidates := []string{a.admission.family, a.admission.profilePath, a.admission.executable}
	return subject.RejectOverlap(ctx, candidates...)
}
