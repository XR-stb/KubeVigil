// Package analyzer defines the interface for all diagnostic analyzers.
// Each analyzer checks for a specific category of Kubernetes issues.
package analyzer

import "context"

// Severity represents the severity level of a finding.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityWarning  Severity = "warning"
	SeverityInfo     Severity = "info"
)

// Finding represents a single diagnostic result.
type Finding struct {
	// Unique identifier for this type of finding
	ID string `json:"id"`

	// Severity level
	Severity Severity `json:"severity"`

	// Human-readable title
	Title    string `json:"title"`
	TitleZh  string `json:"title_zh"`

	// Detailed description of the issue
	Message   string `json:"message"`
	MessageZh string `json:"message_zh"`

	// Suggested fix or action
	Suggestion   string `json:"suggestion"`
	SuggestionZh string `json:"suggestion_zh"`

	// Affected Kubernetes resource
	Resource ResourceRef `json:"resource"`

	// Optional: AI-enhanced analysis (filled later by AI engine)
	AIAnalysis string `json:"ai_analysis,omitempty"`

	// Raw details for AI context
	Details map[string]interface{} `json:"details,omitempty"`
}

// ResourceRef identifies a Kubernetes resource.
type ResourceRef struct {
	Kind      string `json:"kind"`      // Pod, Deployment, Node, Service, etc.
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
}

// Analyzer is the interface that all diagnostic analyzers must implement.
type Analyzer interface {
	// Name returns the analyzer's unique identifier.
	Name() string

	// Description returns what this analyzer checks for.
	Description() string

	// Analyze runs the diagnostic and returns findings.
	Analyze(ctx context.Context) ([]Finding, error)
}

// Registry manages all registered analyzers.
type Registry struct {
	analyzers map[string]Analyzer
}

// NewRegistry creates a new analyzer registry.
func NewRegistry() *Registry {
	return &Registry{
		analyzers: make(map[string]Analyzer),
	}
}

// Register adds an analyzer to the registry.
func (r *Registry) Register(a Analyzer) {
	r.analyzers[a.Name()] = a
}

// RunAll executes all registered analyzers and collects findings.
func (r *Registry) RunAll(ctx context.Context) ([]Finding, error) {
	var allFindings []Finding

	for _, a := range r.analyzers {
		findings, err := a.Analyze(ctx)
		if err != nil {
			// Log error but continue with other analyzers
			allFindings = append(allFindings, Finding{
				ID:        "analyzer-error",
				Severity:  SeverityWarning,
				Title:     "Analyzer error: " + a.Name(),
				TitleZh:   "分析器错误：" + a.Name(),
				Message:   err.Error(),
				MessageZh: "分析器执行失败：" + err.Error(),
			})
			continue
		}
		allFindings = append(allFindings, findings...)
	}

	return allFindings, nil
}

// Run executes specific analyzers by name.
func (r *Registry) Run(ctx context.Context, names []string) ([]Finding, error) {
	var allFindings []Finding

	for _, name := range names {
		a, ok := r.analyzers[name]
		if !ok {
			continue
		}
		findings, err := a.Analyze(ctx)
		if err != nil {
			continue
		}
		allFindings = append(allFindings, findings...)
	}

	return allFindings, nil
}

// List returns all registered analyzer names.
func (r *Registry) List() []string {
	names := make([]string, 0, len(r.analyzers))
	for name := range r.analyzers {
		names = append(names, name)
	}
	return names
}
