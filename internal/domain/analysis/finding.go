package analysis

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/gowebpki/jcs"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type FindingID struct {
	value string
}

func ParseFindingID(value string) (FindingID, error) {
	if len(value) != 67 || value[:3] != "f1_" {
		return FindingID{}, fmt.Errorf("finding id must be f1_ followed by 64 hexadecimal characters")
	}
	for _, char := range value[3:] {
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') {
			return FindingID{}, fmt.Errorf("finding id must use lowercase hexadecimal")
		}
	}
	return FindingID{value: value}, nil
}

func (id FindingID) String() string { return id.value }

func (id FindingID) IsZero() bool { return id.value == "" }

type FindingInput struct {
	Adapter    AdapterIdentity
	PolicyHash domainpolicy.PolicyHash
	State      ResultState
	Code       Code
	Subject    Subject
	Location   *Location
	Message    *Message
}

type Finding struct {
	id         FindingID
	state      ResultState
	code       Code
	adapter    AdapterIdentity
	policyHash domainpolicy.PolicyHash
	subject    Subject
	location   *Location
	message    *Message
}

func NewFinding(input FindingInput) (Finding, error) {
	if _, err := ParseResultState(input.State.String()); err != nil {
		return Finding{}, err
	}
	if !input.State.IsNonPass() {
		return Finding{}, fmt.Errorf("finding state must be violation, incomplete, or invalid-policy")
	}
	if input.Code.IsZero() {
		return Finding{}, fmt.Errorf("finding code must not be zero")
	}
	if input.Adapter.IsZero() {
		return Finding{}, fmt.Errorf("finding adapter must not be zero")
	}
	if input.PolicyHash.IsZero() {
		return Finding{}, fmt.Errorf("finding policy hash must not be zero")
	}

	finding := Finding{
		state:      input.State,
		code:       input.Code,
		adapter:    input.Adapter,
		policyHash: input.PolicyHash,
		subject:    input.Subject,
	}
	if input.Location != nil && !input.Location.IsZero() {
		location := *input.Location
		finding.location = &location
	}
	if input.Message != nil && !input.Message.IsZero() {
		message := *input.Message
		finding.message = &message
	}

	id, err := findingID(input.Adapter, input.PolicyHash, input.State, input.Code, input.Subject)
	if err != nil {
		return Finding{}, fmt.Errorf("compute finding id: %w", err)
	}
	finding.id = id
	return finding, nil
}

func (f Finding) ID() FindingID { return f.id }

func (f Finding) State() ResultState { return f.state }

func (f Finding) Code() Code { return f.code }

func (f Finding) Adapter() AdapterIdentity { return f.adapter }

func (f Finding) PolicyHash() domainpolicy.PolicyHash { return f.policyHash }

func (f Finding) Subject() Subject { return f.subject }

func (f Finding) Location() (Location, bool) {
	if f.location == nil {
		return Location{}, false
	}
	return *f.location, true
}

func (f Finding) Message() (Message, bool) {
	if f.message == nil {
		return Message{}, false
	}
	return *f.message, true
}

type findingFingerprint struct {
	APIVersion string             `json:"apiVersion"`
	Adapter    adapterFingerprint `json:"adapter"`
	PolicyHash string             `json:"policyHash"`
	State      string             `json:"state"`
	Code       string             `json:"code"`
	Subject    subjectFingerprint `json:"subject"`
}

type adapterFingerprint struct {
	ID      string `json:"id"`
	Version string `json:"version"`
}

type subjectFingerprint struct {
	SourceUnit      string                 `json:"sourceUnit,omitempty"`
	SourceComponent string                 `json:"sourceComponent,omitempty"`
	Dependency      *dependencyFingerprint `json:"dependency,omitempty"`
	Rule            string                 `json:"rule,omitempty"`
	Capability      string                 `json:"capability,omitempty"`
	Context         string                 `json:"context,omitempty"`
}

type dependencyFingerprint struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

func findingID(
	adapter AdapterIdentity,
	policyHash domainpolicy.PolicyHash,
	state ResultState,
	code Code,
	subject Subject,
) (FindingID, error) {
	fingerprint := findingFingerprint{
		APIVersion: domainpolicy.APIVersion,
		Adapter: adapterFingerprint{
			ID:      adapter.ID(),
			Version: adapter.Version(),
		},
		PolicyHash: policyHash.String(),
		State:      state.String(),
		Code:       code.String(),
	}
	if sourceUnit, ok := subject.SourceUnit(); ok {
		fingerprint.Subject.SourceUnit = sourceUnit.String()
	}
	if sourceComponent, ok := subject.SourceComponent(); ok {
		fingerprint.Subject.SourceComponent = sourceComponent.String()
	}
	if dependency, ok := subject.Dependency(); ok {
		fingerprint.Subject.Dependency = &dependencyFingerprint{
			ID:   dependency.ID().String(),
			Kind: dependency.Kind().String(),
		}
	}
	if rule, ok := subject.Rule(); ok {
		fingerprint.Subject.Rule = rule.String()
	}
	if capability, ok := subject.Capability(); ok {
		fingerprint.Subject.Capability = capability.String()
	}
	if context, ok := subject.Context(); ok {
		fingerprint.Subject.Context = context.String()
	}

	encoded, err := json.Marshal(fingerprint)
	if err != nil {
		return FindingID{}, fmt.Errorf("marshal finding fingerprint: %w", err)
	}
	canonicalJSON, err := jcs.Transform(encoded)
	if err != nil {
		return FindingID{}, fmt.Errorf("canonicalize finding fingerprint: %w", err)
	}
	digest := sha256.Sum256(canonicalJSON)
	return FindingID{value: "f1_" + hex.EncodeToString(digest[:])}, nil
}
