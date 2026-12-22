package typescript

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	adaptercollector "github.com/soulcodex/valado/internal/adapters/analysis/collector"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

const (
	maxProfileBytes    = 64 * 1024
	maxFrameBytes      = 8 * 1024 * 1024
	maxRequiredSources = 100_000
	maxOccurrences     = 1_000_000
)

// profileAdmission binds one admitted executable to the exact protocol,
// profile, build, target and embedded lock identity it must report.
type profileAdmission struct {
	family           string
	profilePath      string
	executable       string
	executableSHA256 string
	lockSHA256       string
	buildID          string
	target           hostTarget
}

type profileDescriptor struct {
	Schema           string          `json:"schema"`
	Protocol         string          `json:"protocol"`
	Profile          string          `json:"profile"`
	CoreVersion      string          `json:"coreVersion"`
	BuildID          string          `json:"buildID"`
	LockSHA256       string          `json:"lockSHA256"`
	Target           json.RawMessage `json:"target"`
	ExecutableSHA256 string          `json:"executableSHA256"`
	target           hostTarget
}

func NewInstalled(
	family string,
	coreVersion buildversion.Version,
	selection applicationanalysisport.AnalysisSelection,
	subjectRoots ...string,
) (*Adapter, error) {
	projects, err := typeScriptProjects(selection)
	if err != nil {
		return nil, err
	}
	admission, admissionErr := installedAdmission(family, coreVersion, subjectRoots)
	return constructed(admission, admissionErr, projects, subjectRoots), nil
}

// constructed keeps unavailable collector inputs at the Describe/Analyze boundary
// so the existing application result remains a safe non-pass rather than an
// invocation failure.
func constructed(
	admission profileAdmission,
	admissionErr error,
	projects []string,
	subjectRoots []string,
) *Adapter {
	return &Adapter{
		admission:    admission,
		admissionErr: admissionErr,
		projects:     projects,
		subjectRoots: append([]string{}, subjectRoots...),
	}
}

func installedAdmission(
	family string,
	coreVersion buildversion.Version,
	subjectRoots []string,
) (profileAdmission, error) {
	ctx := context.Background()
	family, err := adaptercollector.TrustedDirectory(ctx, family)
	if err != nil {
		return profileAdmission{}, err
	}
	profilePath := filepath.Join(family, "profile.json")
	executable := filepath.Join(family, "bin", "valado-typescript-collector")
	subject, err := adaptercollector.NewSubjectRoots(ctx, subjectRoots)
	if err != nil {
		return profileAdmission{}, err
	}
	if err := subject.RejectOverlap(ctx, family, profilePath, executable); err != nil {
		return profileAdmission{}, err
	}
	descriptor, err := readProfile(profilePath)
	if err != nil {
		return profileAdmission{}, err
	}
	if err := descriptor.validate(coreVersion); err != nil {
		return profileAdmission{}, err
	}
	digest, err := adaptercollector.RegularFileSHA256(ctx, executable)
	if err != nil {
		return profileAdmission{}, err
	}
	if digest != descriptor.ExecutableSHA256 {
		return profileAdmission{}, fmt.Errorf("typescript collector executable does not match its profile")
	}
	return profileAdmission{
		family:           family,
		profilePath:      profilePath,
		executable:       executable,
		executableSHA256: digest,
		lockSHA256:       descriptor.LockSHA256,
		buildID:          descriptor.BuildID,
		target:           descriptor.target,
	}, nil
}

func typeScriptProjects(selection applicationanalysisport.AnalysisSelection) ([]string, error) {
	if selection.Language() != applicationanalysisport.AnalysisLanguageTypeScript {
		return nil, fmt.Errorf("typescript adapter requires a typescript selection")
	}
	return selection.Projects(), nil
}

func readProfile(path string) (profileDescriptor, error) {
	info, err := os.Stat(path)
	if err != nil {
		return profileDescriptor{}, fmt.Errorf("read typescript profile: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() > maxProfileBytes {
		return profileDescriptor{}, fmt.Errorf("typescript profile is not an admitted regular file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return profileDescriptor{}, fmt.Errorf("read typescript profile: %w", err)
	}
	descriptor := profileDescriptor{}
	if err := adaptercollector.DecodeExactObject(
		data,
		[]string{"schema", "protocol", "profile", "coreVersion", "buildID", "lockSHA256", "target", "executableSHA256"},
		[]string{"schema", "protocol", "profile", "coreVersion", "buildID", "lockSHA256", "target", "executableSHA256"},
		&descriptor,
	); err != nil {
		return profileDescriptor{}, fmt.Errorf("typescript profile: %w", err)
	}
	target := hostTarget{}
	if err := adaptercollector.DecodeExactObject(descriptor.Target, []string{"os", "arch"}, []string{"os", "arch"}, &target); err != nil {
		return profileDescriptor{}, fmt.Errorf("typescript profile target: %w", err)
	}
	descriptor.target = target
	return descriptor, nil
}

func (d profileDescriptor) validate(coreVersion buildversion.Version) error {
	if d.Schema != profileSchema || d.Protocol != protocolName || d.Profile != profileName {
		return fmt.Errorf("typescript profile schema, protocol or profile is incompatible")
	}
	if !d.matchesCore(coreVersion) {
		return fmt.Errorf("typescript profile core version is incompatible")
	}
	if !isCollectorBuildID(d.BuildID) || !isLowerHex64(d.LockSHA256) || !isLowerHex64(d.ExecutableSHA256) {
		return fmt.Errorf("typescript profile build identity is invalid")
	}
	target, err := hostTargetForCurrentHost()
	if err != nil {
		return err
	}
	if d.target != target {
		return fmt.Errorf("typescript profile target is incompatible with this host")
	}
	return nil
}

// matchesCore binds the profile to the running core identity. A released core
// admits only the collector from the same release cohort; the ordinary
// development route keeps the existing dev-profile check.
func (d profileDescriptor) matchesCore(coreVersion buildversion.Version) bool {
	display := coreVersion.Display()
	if display == buildversion.Development {
		return d.CoreVersion == buildversion.Development
	}
	if !isReleasedCoreVersion(display) || d.CoreVersion != display {
		return false
	}
	return d.BuildID == releaseCollectorBuildID(display)
}

func (a profileAdmission) acceptsStart(start collectorStart, projects []string) error {
	if start.Schema != protocolName || start.Profile != profileName {
		return fmt.Errorf("typescript collector protocol or profile is incompatible")
	}
	if start.LockSHA256 != a.lockSHA256 {
		return fmt.Errorf("typescript collector lock identity is incompatible")
	}
	if start.BuildID != a.buildID {
		return fmt.Errorf("typescript collector build identity is incompatible")
	}
	if start.target != a.target {
		return fmt.Errorf("typescript collector target is incompatible with this host")
	}
	if len(start.Projects) != len(projects) {
		return fmt.Errorf("typescript collector project selection changed")
	}
	for index, project := range projects {
		if start.Projects[index] != project {
			return fmt.Errorf("typescript collector project selection changed")
		}
	}
	if start.RequiredSources > maxRequiredSources {
		return fmt.Errorf("typescript collector required source count exceeds the admitted limit")
	}
	return nil
}
