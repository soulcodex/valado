package typescript

import "encoding/json"

const (
	profileSchema       = "valado-typescript-profile/v1"
	protocolName        = "valado-typescript-facts/v1"
	profileName         = "oxc-static-v2"
	collectorBuildIDKey = "valado-typescript-collector/"
)

// ProfileID is the installed family directory name for this source profile.
const ProfileID = profileName

type hostTarget struct {
	OS   string `json:"os"`
	Arch string `json:"arch"`
}

func (t hostTarget) String() string { return t.OS + "/" + t.Arch }

type collectorStart struct {
	Schema          string          `json:"schema"`
	Profile         string          `json:"profile"`
	BuildID         string          `json:"buildID"`
	LockSHA256      string          `json:"lockSHA256"`
	Target          json.RawMessage `json:"target"`
	Projects        []string        `json:"projects"`
	RequiredSources uint64          `json:"requiredSources"`
	ContextCount    uint64          `json:"contextCount"`
	target          hostTarget
}

type collectorContext struct {
	ID                string   `json:"id"`
	References        []string `json:"references"`
	Module            string   `json:"module"`
	Preset            string   `json:"preset"`
	ImportConditions  []string `json:"importConditions"`
	RequireConditions []string `json:"requireConditions"`
}

type collectorEntry struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type collectorInput struct {
	Path       string `json:"path"`
	Role       string `json:"role"`
	State      string `json:"state"`
	SHA256     string `json:"sha256"`
	LinkTarget string `json:"linkTarget"`
	entries    []collectorEntry
}

type collectorSource struct {
	Path      string   `json:"path"`
	SHA256    string   `json:"sha256"`
	Media     string   `json:"media"`
	Contexts  []string `json:"contexts"`
	ParseGoal *string  `json:"parseGoal"`
	Format    *string  `json:"format"`
}

type collectorSpan struct {
	Start uint64 `json:"start"`
	End   uint64 `json:"end"`
}

type collectorProjectTarget struct {
	Unit        string `json:"unit"`
	LexicalPath string `json:"lexicalPath"`
	RealPath    string `json:"realPath"`
}

type collectorExternalTarget struct {
	Identity    string `json:"identity"`
	LexicalPath string `json:"lexicalPath"`
	RealPath    string `json:"realPath"`
}

type collectorTarget struct {
	project         *collectorProjectTarget
	external        *collectorExternalTarget
	standardLibrary string
}

type collectorOccurrence struct {
	Source    string          `json:"source"`
	Span      json.RawMessage `json:"span"`
	Raw       string          `json:"raw"`
	Specifier string          `json:"specifier"`
	Form      string          `json:"form"`
	TypeOnly  bool            `json:"typeOnly"`
	Line      uint64          `json:"line"`
	Column    uint64          `json:"column"`
	Target    json.RawMessage `json:"target"`
	span      collectorSpan
	target    collectorTarget
}

type collectorDiagnostic struct {
	Code   string  `json:"code"`
	Path   *string `json:"path"`
	Line   *uint64 `json:"line"`
	Column *uint64 `json:"column"`
}

type collectorEnd struct {
	RequiredSources  uint64 `json:"requiredSources"`
	CompletedSources uint64 `json:"completedSources"`
	Contexts         uint64 `json:"contexts"`
	Inputs           uint64 `json:"inputs"`
	Sources          uint64 `json:"sources"`
	Occurrences      uint64 `json:"occurrences"`
	Diagnostics      uint64 `json:"diagnostics"`
}

type collectorFrame struct {
	Sequence uint64          `json:"sequence"`
	Kind     string          `json:"kind"`
	Payload  json.RawMessage `json:"payload"`
}

type collectorStream struct {
	start       collectorStart
	contexts    []collectorContext
	inputs      []collectorInput
	sources     []collectorSource
	occurrences []collectorOccurrence
	diagnostics []collectorDiagnostic
	end         collectorEnd
}

var collectorForms = map[string]struct{}{
	"static-import": {}, "side-effect-import": {}, "re-export": {}, "import-type": {},
	"dynamic-import": {}, "require": {}, "import-equals": {}, "create-require": {}, "file-url": {},
}

var collectorDiagnosticMessages = map[string]string{
	"unsupported-profile":     "typescript profile is unsupported",
	"config-load":             "typescript configuration could not be loaded",
	"config-diagnostic":       "typescript configuration has diagnostics",
	"missing-required-source": "typescript required source is missing",
	"unsupported-source":      "typescript source is unsupported",
	"parse-error":             "typescript source could not be parsed",
	"semantic-error":          "typescript source has semantic errors",
	"unresolved-target":       "typescript import target could not be resolved",
	"unsupported-form":        "typescript dependency form is unsupported",
	"unrepresentable-path":    "typescript path is not repository-relative",
	"input-read":              "typescript input could not be read",
	"limit-exceeded":          "typescript analysis limit was exceeded",
	"conflicting-context":     "typescript source has conflicting contexts",
	"internal":                "typescript collector failed internally",
}
