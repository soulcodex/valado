package analysis

type AdapterCapabilities struct {
	capabilityResolution bool
}

func NewAdapterCapabilities(capabilityResolution bool) AdapterCapabilities {
	return AdapterCapabilities{capabilityResolution: capabilityResolution}
}

func (c AdapterCapabilities) CapabilityResolution() bool { return c.capabilityResolution }
