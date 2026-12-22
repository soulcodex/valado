package jsonoutput

import applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"

type GuardTypeScriptContextValue struct {
	Adapter          string                   `json:"adapter"`
	Protocol         string                   `json:"protocol"`
	Profile          string                   `json:"profile"`
	Projects         []string                 `json:"projects"`
	BuildID          string                   `json:"buildId,omitempty"`
	LockSHA256       string                   `json:"lockSha256,omitempty"`
	Target           string                   `json:"target,omitempty"`
	ExecutableSHA256 string                   `json:"executableSha256,omitempty"`
	Baseline         *GuardTypeScriptSnapshot `json:"baseline,omitempty"`
	Candidate        *GuardTypeScriptSnapshot `json:"candidate,omitempty"`
}

type GuardTypeScriptSnapshot struct {
	Configuration   string `json:"configuration"`
	RequiredSource  string `json:"requiredSource"`
	ResolutionInput string `json:"resolutionInput"`
}

func guardTypeScriptExpectedValue(context applicationchangeguard.TypeScriptContext) GuardTypeScriptContextValue {
	return GuardTypeScriptContextValue{
		Adapter:          applicationchangeguard.TypeScriptAdapterIdentity,
		Protocol:         context.Protocol,
		Profile:          context.Profile,
		Projects:         append([]string{}, context.Projects...),
		BuildID:          context.BuildID,
		LockSHA256:       context.LockSHA256,
		Target:           context.Target,
		ExecutableSHA256: context.ExecutableSHA256,
	}
}

func guardTypeScriptObservedValue(
	observation applicationchangeguard.TypeScriptObservation,
) GuardTypeScriptContextValue {
	return GuardTypeScriptContextValue{
		Adapter:          applicationchangeguard.TypeScriptAdapterIdentity,
		Protocol:         observation.Protocol,
		Profile:          observation.Profile,
		Projects:         append([]string{}, observation.Projects...),
		BuildID:          observation.BuildID,
		LockSHA256:       observation.LockSHA256,
		Target:           observation.Target,
		ExecutableSHA256: observation.ExecutableSHA256,
		Baseline:         guardTypeScriptSnapshotValue(observation.Baseline),
		Candidate:        guardTypeScriptSnapshotValue(observation.Candidate),
	}
}

func guardTypeScriptSnapshotValue(
	observation applicationchangeguard.TypeScriptSnapshotObservation,
) *GuardTypeScriptSnapshot {
	return &GuardTypeScriptSnapshot{
		Configuration:   observation.ConfigurationDigest,
		RequiredSource:  observation.RequiredSourceDigest,
		ResolutionInput: observation.ResolutionInputDigest,
	}
}
