package analyzer

import (
	"github.com/XR-stb/kubevigil/internal/collector"
)

// NewDefaultRegistry creates a registry with all built-in analyzers.
func NewDefaultRegistry(snapshot *collector.ClusterSnapshot) *Registry {
	r := NewRegistry()

	r.Register(NewPodAnalyzer(snapshot))
	r.Register(NewNodeAnalyzer(snapshot))
	r.Register(NewServiceAnalyzer(snapshot))
	r.Register(NewResourceAnalyzer(snapshot))
	r.Register(NewSecurityAnalyzer(snapshot))

	return r
}
