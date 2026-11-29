package analysis

import "fmt"

type AdapterIdentity struct {
	id      string
	version string
}

func NewAdapterIdentity(id, version string) (AdapterIdentity, error) {
	if err := validateKebab(id); err != nil {
		return AdapterIdentity{}, fmt.Errorf("adapter id %q: %w", id, err)
	}
	if len(version) < 2 || version[0] != 'v' {
		return AdapterIdentity{}, fmt.Errorf("adapter version %q must be v followed by digits", version)
	}
	for _, char := range version[1:] {
		if char < '0' || char > '9' {
			return AdapterIdentity{}, fmt.Errorf("adapter version %q must be v followed by digits", version)
		}
	}
	return AdapterIdentity{id: id, version: version}, nil
}

func (a AdapterIdentity) ID() string { return a.id }

func (a AdapterIdentity) Version() string { return a.version }

func (a AdapterIdentity) IsZero() bool { return a.id == "" && a.version == "" }
