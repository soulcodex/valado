package typescript

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

const (
	maxProfileBytes    = 64 * 1024
	maxFrameBytes      = 8 * 1024 * 1024
	maxRequestBytes    = 1024 * 1024
	maxRequiredSources = 100_000
	maxOccurrences     = 1_000_000
	checkoutLock       = "tools/typescript-collector/Cargo.lock"
	checkoutExecutable = "tools/typescript-collector/target/release/valado-typescript-collector"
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
	selection port.AnalysisSelection,
	subjectRoots ...string,
) (*Adapter, error) {
	projects, err := typeScriptProjects(selection)
	if err != nil {
		return nil, err
	}
	admission, admissionErr := installedAdmission(family, coreVersion, subjectRoots)
	return constructed(admission, admissionErr, projects, subjectRoots, true), nil
}

func NewCheckout(checkout string, selection port.AnalysisSelection) (*Adapter, error) {
	projects, err := typeScriptProjects(selection)
	if err != nil {
		return nil, err
	}
	admission, admissionErr := checkoutAdmission(checkout)
	return constructed(admission, admissionErr, projects, nil, false), nil
}

// constructed keeps unavailable native inputs at the Describe/Analyze boundary
// so the existing application result remains a safe non-pass rather than an
// invocation failure.
func constructed(
	admission profileAdmission,
	admissionErr error,
	projects []string,
	subjectRoots []string,
	enforceSubjects bool,
) *Adapter {
	return &Adapter{
		admission:       admission,
		admissionErr:    admissionErr,
		projects:        projects,
		subjectRoots:    append([]string{}, subjectRoots...),
		enforceSubjects: enforceSubjects,
	}
}

func installedAdmission(
	family string,
	coreVersion buildversion.Version,
	subjectRoots []string,
) (profileAdmission, error) {
	family, err := trustedDirectory(family)
	if err != nil {
		return profileAdmission{}, err
	}
	profilePath := filepath.Join(family, "profile.json")
	executable := filepath.Join(family, "bin", "valado-typescript-collector")
	if err := rejectSubjectOverlap(subjectRoots, family, profilePath, executable); err != nil {
		return profileAdmission{}, err
	}
	descriptor, err := readProfile(profilePath)
	if err != nil {
		return profileAdmission{}, err
	}
	if err := descriptor.validate(coreVersion); err != nil {
		return profileAdmission{}, err
	}
	digest, err := fileSHA256(executable)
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

func checkoutAdmission(checkout string) (profileAdmission, error) {
	checkout, err := trustedDirectory(checkout)
	if err != nil {
		return profileAdmission{}, err
	}
	lock, err := os.ReadFile(filepath.Join(checkout, checkoutLock))
	if err != nil {
		return profileAdmission{}, fmt.Errorf("read typescript collector lock: %w", err)
	}
	executable := filepath.Join(checkout, checkoutExecutable)
	digest, err := fileSHA256(executable)
	if err != nil {
		return profileAdmission{}, err
	}
	target, err := hostTargetForCurrentHost()
	if err != nil {
		return profileAdmission{}, err
	}
	return profileAdmission{
		executable:       executable,
		executableSHA256: digest,
		lockSHA256:       hex.EncodeToString(sha256Bytes(lock)),
		target:           target,
	}, nil
}

func typeScriptProjects(selection port.AnalysisSelection) ([]string, error) {
	if selection.Language() != port.AnalysisLanguageTypeScript {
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
	if err := decodeExactObject(
		data,
		[]string{"schema", "protocol", "profile", "coreVersion", "buildID", "lockSHA256", "target", "executableSHA256"},
		[]string{"schema", "protocol", "profile", "coreVersion", "buildID", "lockSHA256", "target", "executableSHA256"},
		&descriptor,
	); err != nil {
		return profileDescriptor{}, fmt.Errorf("typescript profile: %w", err)
	}
	target := hostTarget{}
	if err := decodeExactObject(descriptor.Target, []string{"os", "arch"}, []string{"os", "arch"}, &target); err != nil {
		return profileDescriptor{}, fmt.Errorf("typescript profile target: %w", err)
	}
	descriptor.target = target
	return descriptor, nil
}

func (d profileDescriptor) validate(coreVersion buildversion.Version) error {
	if d.Schema != profileSchema || d.Protocol != protocolName || d.Profile != profileName {
		return fmt.Errorf("typescript profile schema, protocol or profile is incompatible")
	}
	if d.CoreVersion != coreVersion.Display() || !isReleasedCoreVersion(d.CoreVersion) {
		return fmt.Errorf("typescript profile core version is incompatible")
	}
	if !isNativeBuildID(d.BuildID) || !isLowerHex64(d.LockSHA256) || !isLowerHex64(d.ExecutableSHA256) {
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

func (a profileAdmission) acceptsStart(start nativeStart, projects []string) error {
	if start.Schema != protocolName || start.Profile != profileName {
		return fmt.Errorf("typescript collector protocol or profile is incompatible")
	}
	if start.LockSHA256 != a.lockSHA256 {
		return fmt.Errorf("typescript collector lock identity is incompatible")
	}
	if a.buildID != "" && start.BuildID != a.buildID {
		return fmt.Errorf("typescript collector build identity is incompatible")
	}
	if a.buildID == "" && !isNativeBuildID(start.BuildID) {
		return fmt.Errorf("typescript collector build identity is invalid")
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
