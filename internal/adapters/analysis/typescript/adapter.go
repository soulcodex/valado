package typescript

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/soulcodex/valado/internal/application/changeguard"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

const operationCeiling = 5 * time.Minute

// Adapter emits TypeScript facts from one admitted private collector process.
type Adapter struct {
	admission       profileAdmission
	admissionErr    error
	projects        []string
	subjectRoots    []string
	enforceSubjects bool
	mu              sync.Mutex
	observations    map[string]snapshotObservation
}

var _ port.Adapter = (*Adapter)(nil)

func (a *Adapter) Describe(ctx context.Context) (domainanalysis.AdapterCapabilities, error) {
	if err := ctx.Err(); err != nil {
		return domainanalysis.AdapterCapabilities{}, err
	}
	if err := a.admit(); err != nil {
		return domainanalysis.AdapterCapabilities{}, err
	}
	identity, err := domainanalysis.NewAdapterIdentity("typescript", "v1")
	if err != nil {
		return domainanalysis.AdapterCapabilities{}, err
	}
	return domainanalysis.NewAdapterCapabilities(identity, false)
}

func (a *Adapter) Analyze(
	ctx context.Context,
	request domainanalysis.AnalysisRequest,
	sink port.AnalysisRecordSink,
) (domainanalysis.AnalysisSummary, error) {
	key, err := observationKey(request.Target().Root())
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	a.forget(key)
	if err := ctx.Err(); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	if err := a.admit(); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, operationCeiling)
	defer cancel()
	child, err := a.startChild(ctx, request.Target().Root())
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	writer := newRecordWriter(ctx, sink)
	stream, err := decodeStream(child, a.admission, a.projects, writer)
	if err != nil {
		reapErr := child.terminate()
		if ctx.Err() != nil {
			return domainanalysis.AnalysisSummary{}, ctx.Err()
		}
		return domainanalysis.AnalysisSummary{}, errors.Join(err, reapErr)
	}
	if err := child.wait(); err != nil {
		if ctx.Err() != nil {
			return domainanalysis.AnalysisSummary{}, ctx.Err()
		}
		return domainanalysis.AnalysisSummary{}, fmt.Errorf("typescript collector exited unsuccessfully")
	}
	summary, err := mapStream(ctx, request.Target().Root(), stream, writer)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	observation, err := observeSnapshot(stream, a.admission)
	if err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	a.remember(key, observation)
	return summary, nil
}

// ObserveContext returns the retained baseline and candidate summaries from
// this operation's own completed analyses, never a second native invocation.
func (a *Adapter) ObserveContext(
	ctx context.Context,
	baseRoot, candidateRoot string,
) (changeguard.ObservedContext, error) {
	if err := ctx.Err(); err != nil {
		return changeguard.ObservedContext{}, err
	}
	baseline, ok := a.observation(baseRoot)
	if !ok {
		return changeguard.ObservedContext{}, fmt.Errorf("typescript baseline observation is unavailable")
	}
	candidate, ok := a.observation(candidateRoot)
	if !ok {
		return changeguard.ObservedContext{}, fmt.Errorf("typescript candidate observation is unavailable")
	}
	return changeguard.NewTypeScriptObservedContext(changeguard.TypeScriptObservation{
		Protocol:         candidate.protocol,
		Profile:          candidate.profile,
		Projects:         candidate.projects,
		BuildID:          candidate.buildID,
		LockSHA256:       candidate.lockSHA256,
		Target:           candidate.target,
		ExecutableSHA256: candidate.executableSHA256,
		Baseline:         snapshotEvidence(baseline),
		Candidate:        snapshotEvidence(candidate),
	})
}

// ReachedInputs returns the control paths retained from one completed analysis.
func (a *Adapter) ReachedInputs(ctx context.Context, root string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	observation, ok := a.observation(root)
	if !ok {
		return nil, fmt.Errorf("typescript snapshot observation is unavailable")
	}
	return append([]string{}, observation.controls...), nil
}

// ExpectedContext binds the selected projects and admitted native compatibility.
func (a *Adapter) ExpectedContext() (changeguard.ExpectedContext, error) {
	target := ""
	if a.admission.target.OS != "" && a.admission.target.Arch != "" {
		target = a.admission.target.String()
	}
	return changeguard.NewTypeScriptExpectedContext(changeguard.TypeScriptContext{
		Protocol:         protocolName,
		Profile:          profileName,
		Projects:         append([]string{}, a.projects...),
		BuildID:          a.admission.buildID,
		LockSHA256:       a.admission.lockSHA256,
		Target:           target,
		ExecutableSHA256: a.admission.executableSHA256,
	})
}

func snapshotEvidence(observation snapshotObservation) changeguard.TypeScriptSnapshotObservation {
	return changeguard.TypeScriptSnapshotObservation{
		ConfigurationDigest:   observation.configurationDigest,
		RequiredSourceDigest:  observation.requiredSourceDigest,
		ResolutionInputDigest: observation.resolutionInputDigest,
	}
}

func observationKey(root string) (string, error) {
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("resolve typescript observation root: %w", err)
	}
	return filepath.Clean(resolved), nil
}

func (a *Adapter) forget(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.observations, key)
}

func (a *Adapter) remember(key string, observation snapshotObservation) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.observations == nil {
		a.observations = make(map[string]snapshotObservation)
	}
	a.observations[key] = observation
}

func (a *Adapter) observation(root string) (snapshotObservation, bool) {
	key, err := observationKey(root)
	if err != nil {
		return snapshotObservation{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	observation, ok := a.observations[key]
	return observation, ok
}

func (a *Adapter) admit() error {
	if a.admissionErr != nil {
		return a.admissionErr
	}
	digest, err := fileSHA256(a.admission.executable)
	if err != nil {
		return err
	}
	if digest != a.admission.executableSHA256 {
		return fmt.Errorf("typescript collector executable changed after admission")
	}
	return nil
}

func (a *Adapter) checkSubjectRoots(analysisRoot string) error {
	if !a.enforceSubjects {
		return nil
	}
	roots := append(append([]string{}, a.subjectRoots...), analysisRoot)
	candidates := []string{a.admission.family, a.admission.profilePath, a.admission.executable}
	return rejectSubjectOverlap(roots, candidates...)
}
