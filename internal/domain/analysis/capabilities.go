package analysis

import "fmt"

type AdapterCapabilities struct {
	identity             AdapterIdentity
	capabilityResolution bool
}

func NewAdapterCapabilities(
	identity AdapterIdentity,
	capabilityResolution bool,
) (AdapterCapabilities, error) {
	if identity.IsZero() {
		return AdapterCapabilities{}, fmt.Errorf("adapter capabilities identity must not be zero")
	}
	return AdapterCapabilities{
		identity:             identity,
		capabilityResolution: capabilityResolution,
	}, nil
}

func (c AdapterCapabilities) Identity() AdapterIdentity { return c.identity }

func (c AdapterCapabilities) CapabilityResolution() bool { return c.capabilityResolution }
