// Package scorer provides health scoring for Kubernetes resources.
// Each namespace/workload gets a 0-100 score based on multiple dimensions.
package scorer

import (
	"math"
	"time"

	"github.com/XR-stb/kubevigil/internal/analyzer"
	"github.com/XR-stb/kubevigil/internal/collector"
)

// HealthScore represents a scored entity.
type HealthScore struct {
	// Entity identification
	Kind      string `json:"kind"`      // "cluster", "namespace", "workload"
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`

	// Overall score 0-100
	Score int `json:"score"`

	// Grade: A (90+), B (70-89), C (50-69), D (30-49), F (<30)
	Grade string `json:"grade"`

	// Dimensional scores
	Availability  int `json:"availability"`   // Pod readiness, uptime
	ResourceHealth int `json:"resource_health"` // Resource config quality
	Stability     int `json:"stability"`       // Restart count, events
	ConfigQuality int `json:"config_quality"`  // Best practices
	Security      int `json:"security"`        // Security posture

	// Issue summary
	CriticalCount int `json:"critical_count"`
	WarningCount  int `json:"warning_count"`
	InfoCount     int `json:"info_count"`

	// Timestamp
	ScoredAt time.Time `json:"scored_at"`
}

// Scorer computes health scores from cluster data and findings.
type Scorer struct {
	weights Weights
}

// Weights defines the scoring weights for each dimension.
type Weights struct {
	Availability  float64
	ResourceHealth float64
	Stability     float64
	ConfigQuality float64
	Security      float64
}

// DefaultWeights returns the default scoring weights.
func DefaultWeights() Weights {
	return Weights{
		Availability:  0.30,
		ResourceHealth: 0.25,
		Stability:     0.20,
		ConfigQuality: 0.15,
		Security:      0.10,
	}
}

// NewScorer creates a new health scorer with default weights.
func NewScorer() *Scorer {
	return &Scorer{weights: DefaultWeights()}
}

// ScoreCluster generates a cluster-wide health score.
func (s *Scorer) ScoreCluster(snapshot *collector.ClusterSnapshot, findings []analyzer.Finding) *HealthScore {
	score := &HealthScore{
		Kind:     "cluster",
		Name:     "cluster",
		ScoredAt: time.Now(),
	}

	// Count findings by severity
	for _, f := range findings {
		switch f.Severity {
		case analyzer.SeverityCritical:
			score.CriticalCount++
		case analyzer.SeverityWarning:
			score.WarningCount++
		case analyzer.SeverityInfo:
			score.InfoCount++
		}
	}

	// Availability: what percentage of pods are ready?
	score.Availability = s.scoreAvailability(snapshot)

	// Resource Health: how well are resources configured?
	score.ResourceHealth = s.scoreResourceHealth(snapshot, findings)

	// Stability: how stable are the workloads?
	score.Stability = s.scoreStability(snapshot)

	// Config Quality: are best practices followed?
	score.ConfigQuality = s.scoreConfigQuality(snapshot, findings)

	// Security: security posture
	score.Security = s.scoreSecurity(findings)

	// Weighted total
	total := float64(score.Availability)*s.weights.Availability +
		float64(score.ResourceHealth)*s.weights.ResourceHealth +
		float64(score.Stability)*s.weights.Stability +
		float64(score.ConfigQuality)*s.weights.ConfigQuality +
		float64(score.Security)*s.weights.Security

	score.Score = int(math.Round(total))
	score.Grade = scoreToGrade(score.Score)

	return score
}

// ScoreNamespaces generates per-namespace health scores.
func (s *Scorer) ScoreNamespaces(snapshot *collector.ClusterSnapshot, findings []analyzer.Finding) []*HealthScore {
	// Group pods and findings by namespace
	nsPods := make(map[string][]collector.PodInfo)
	for _, pod := range snapshot.Pods {
		nsPods[pod.Namespace] = append(nsPods[pod.Namespace], pod)
	}

	nsFindings := make(map[string][]analyzer.Finding)
	for _, f := range findings {
		ns := f.Resource.Namespace
		if ns == "" {
			ns = "cluster"
		}
		nsFindings[ns] = append(nsFindings[ns], f)
	}

	var scores []*HealthScore
	for ns, pods := range nsPods {
		nsSnapshot := &collector.ClusterSnapshot{
			Pods:  pods,
			Nodes: snapshot.Nodes,
		}
		score := s.ScoreCluster(nsSnapshot, nsFindings[ns])
		score.Kind = "namespace"
		score.Name = ns
		score.Namespace = ns
		scores = append(scores, score)
	}

	return scores
}

func (s *Scorer) scoreAvailability(snapshot *collector.ClusterSnapshot) int {
	if len(snapshot.Pods) == 0 {
		return 100
	}

	readyCount := 0
	for _, pod := range snapshot.Pods {
		if pod.Ready || pod.Phase == "Succeeded" {
			readyCount++
		}
	}

	readyRatio := float64(readyCount) / float64(len(snapshot.Pods))

	// Also check node readiness
	if len(snapshot.Nodes) > 0 {
		readyNodes := 0
		for _, node := range snapshot.Nodes {
			if node.Ready {
				readyNodes++
			}
		}
		nodeRatio := float64(readyNodes) / float64(len(snapshot.Nodes))
		readyRatio = (readyRatio + nodeRatio) / 2
	}

	return int(math.Round(readyRatio * 100))
}

func (s *Scorer) scoreResourceHealth(snapshot *collector.ClusterSnapshot, findings []analyzer.Finding) int {
	score := 100

	// Deduct for resource-related findings
	for _, f := range findings {
		if f.ID == "resource-no-limits" {
			score -= 5
		}
		if f.ID == "resource-no-requests" {
			score -= 3
		}
		if f.ID == "pod-oomkilled" {
			score -= 15
		}
	}

	if score < 0 {
		score = 0
	}
	return score
}

func (s *Scorer) scoreStability(snapshot *collector.ClusterSnapshot) int {
	if len(snapshot.Pods) == 0 {
		return 100
	}

	score := 100.0
	for _, pod := range snapshot.Pods {
		if pod.RestartCount > 0 {
			// Deduct more for higher restart counts
			penalty := math.Min(float64(pod.RestartCount)*2, 20)
			score -= penalty / float64(len(snapshot.Pods))
		}
	}

	return int(math.Max(0, math.Round(score)))
}

func (s *Scorer) scoreConfigQuality(snapshot *collector.ClusterSnapshot, findings []analyzer.Finding) int {
	score := 100

	for _, f := range findings {
		switch f.ID {
		case "resource-no-limits":
			score -= 5
		case "resource-no-requests":
			score -= 3
		case "service-no-endpoints":
			score -= 10
		}
	}

	if score < 0 {
		score = 0
	}
	return score
}

func (s *Scorer) scoreSecurity(findings []analyzer.Finding) int {
	score := 100

	for _, f := range findings {
		switch f.ID {
		case "security-privileged":
			score -= 20
		case "security-run-as-root":
			score -= 10
		}
	}

	if score < 0 {
		score = 0
	}
	return score
}

func scoreToGrade(score int) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 70:
		return "B"
	case score >= 50:
		return "C"
	case score >= 30:
		return "D"
	default:
		return "F"
	}
}
