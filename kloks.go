package kloksgo

import (
	"sort"

	krnlgo "github.com/dinilmusick/KrnlGO"
)

// Capability describes a reusable backend capability.
type Capability struct {
	Name        string
	Description string
	Handler     krnlgo.Handler
}

// CapabilityRegistry registers reusable capabilities into KrnlGO.
type CapabilityRegistry struct {
	Kernel       *krnlgo.KernelRegistry
	capabilities map[string]Capability
}

// NewCapabilityRegistry creates a CapabilityRegistry backed by KrnlGO.
func NewCapabilityRegistry(kernel *krnlgo.KernelRegistry) *CapabilityRegistry {
	if kernel == nil {
		kernel = krnlgo.NewKernelRegistry()
	}
	return &CapabilityRegistry{
		Kernel:       kernel,
		capabilities: make(map[string]Capability),
	}
}

// Register adds a capability and exposes it through the kernel.
func (r *CapabilityRegistry) Register(cap Capability) {
	r.capabilities[cap.Name] = cap
	r.Kernel.Register(cap.Name, cap.Handler)
}

// Names returns all registered capability names.
func (r *CapabilityRegistry) Names() []string {
	names := make([]string, 0, len(r.capabilities))
	for name := range r.capabilities {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
