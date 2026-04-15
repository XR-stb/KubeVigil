// Package cost provides resource cost analysis for Kubernetes workloads.
package cost

import (
	"fmt"
	"math"
	"sort"

	"github.com/XR-stb/kubevigil/internal/collector"
)

// CostReport represents the overall cost analysis of the cluster.
type CostReport struct {
	// Total estimated monthly cost
	TotalMonthlyCost float64 `json:"total_monthly_cost"`
	Currency         string  `json:"currency"`

	// Per-namespace breakdown
	Namespaces []NamespaceCost `json:"namespaces"`

	// Optimization suggestions
	Suggestions []CostSuggestion `json:"suggestions"`

	// Summary stats
	TotalCPURequested    int64   `json:"total_cpu_requested_millicores"`
	TotalMemRequested    int64   `json:"total_mem_requested_bytes"`
	TotalCPUCapacity     int64   `json:"total_cpu_capacity_millicores"`
	TotalMemCapacity     int64   `json:"total_mem_capacity_bytes"`
	CPUUtilizationPct    float64 `json:"cpu_utilization_pct"`
	MemUtilizationPct    float64 `json:"mem_utilization_pct"`
}

// NamespaceCost represents the cost breakdown for a namespace.
type NamespaceCost struct {
	Namespace    string  `json:"namespace"`
	MonthlyCost  float64 `json:"monthly_cost"`
	CPURequested int64   `json:"cpu_requested_millicores"`
	MemRequested int64   `json:"mem_requested_bytes"`
	PodCount     int     `json:"pod_count"`
	CostPct      float64 `json:"cost_pct"` // percentage of total
}

// CostSuggestion represents a cost optimization suggestion.
type CostSuggestion struct {
	Type        string  `json:"type"`    // "over-provisioned", "idle", "right-size"
	Severity    string  `json:"severity"` // "high", "medium", "low"
	Resource    string  `json:"resource"`
	Namespace   string  `json:"namespace"`
	Title       string  `json:"title"`
	TitleZh     string  `json:"title_zh"`
	Description string  `json:"description"`
	DescZh      string  `json:"description_zh"`
	SavePct     float64 `json:"save_pct"` // estimated savings percentage
}

// Pricing defines the cost per unit of compute resource.
type Pricing struct {
	CPUPerCoreMonth float64 // Cost per CPU core per month
	MemPerGBMonth   float64 // Cost per GB memory per month
	Currency        string
}

// DefaultPricing returns sensible cloud pricing defaults (approximate).
func DefaultPricing() *Pricing {
	return &Pricing{
		CPUPerCoreMonth: 30.0, // ~$30/core/month
		MemPerGBMonth:   4.0,  // ~$4/GB/month
		Currency:        "USD",
	}
}

// Analyzer performs cost analysis on cluster resources.
type Analyzer struct {
	pricing *Pricing
}

// NewAnalyzer creates a new cost analyzer.
func NewAnalyzer(pricing *Pricing) *Analyzer {
	if pricing == nil {
		pricing = DefaultPricing()
	}
	return &Analyzer{pricing: pricing}
}

// Analyze generates a cost report from the cluster snapshot.
func (a *Analyzer) Analyze(snapshot *collector.ClusterSnapshot) *CostReport {
	report := &CostReport{
		Currency: a.pricing.Currency,
	}

	// Calculate total capacity from nodes
	for _, node := range snapshot.Nodes {
		report.TotalCPUCapacity += node.CPUAllocatable
		report.TotalMemCapacity += node.MemAllocatable
	}

	// Group pods by namespace and calculate costs
	nsPods := make(map[string][]collector.PodInfo)
	for _, pod := range snapshot.Pods {
		if pod.Phase == "Succeeded" || pod.Phase == "Failed" {
			continue
		}
		nsPods[pod.Namespace] = append(nsPods[pod.Namespace], pod)
	}

	for ns, pods := range nsPods {
		nsCost := NamespaceCost{
			Namespace: ns,
			PodCount:  len(pods),
		}

		for _, pod := range pods {
			for _, c := range pod.Containers {
				nsCost.CPURequested += c.CPURequest
				nsCost.MemRequested += c.MemRequest
			}
		}

		// Calculate monthly cost
		cpuCores := float64(nsCost.CPURequested) / 1000.0
		memGB := float64(nsCost.MemRequested) / (1024 * 1024 * 1024)
		nsCost.MonthlyCost = cpuCores*a.pricing.CPUPerCoreMonth + memGB*a.pricing.MemPerGBMonth

		report.TotalCPURequested += nsCost.CPURequested
		report.TotalMemRequested += nsCost.MemRequested
		report.TotalMonthlyCost += nsCost.MonthlyCost

		report.Namespaces = append(report.Namespaces, nsCost)
	}

	// Calculate percentages
	for i := range report.Namespaces {
		if report.TotalMonthlyCost > 0 {
			report.Namespaces[i].CostPct = (report.Namespaces[i].MonthlyCost / report.TotalMonthlyCost) * 100
		}
	}

	// Sort by cost descending
	sort.Slice(report.Namespaces, func(i, j int) bool {
		return report.Namespaces[i].MonthlyCost > report.Namespaces[j].MonthlyCost
	})

	// Calculate utilization
	if report.TotalCPUCapacity > 0 {
		report.CPUUtilizationPct = float64(report.TotalCPURequested) / float64(report.TotalCPUCapacity) * 100
	}
	if report.TotalMemCapacity > 0 {
		report.MemUtilizationPct = float64(report.TotalMemRequested) / float64(report.TotalMemCapacity) * 100
	}

	// Generate suggestions
	report.Suggestions = a.generateSuggestions(snapshot, report)

	return report
}

func (a *Analyzer) generateSuggestions(snapshot *collector.ClusterSnapshot, report *CostReport) []CostSuggestion {
	var suggestions []CostSuggestion

	// Check for over-provisioned containers (request >> what's typical)
	for _, pod := range snapshot.Pods {
		if pod.Phase != "Running" {
			continue
		}
		for _, c := range pod.Containers {
			// Flag containers with very high CPU requests (>2 cores) without limits
			if c.CPURequest > 2000 && c.CPULimit == 0 {
				suggestions = append(suggestions, CostSuggestion{
					Type:      "over-provisioned",
					Severity:  "medium",
					Resource:  fmt.Sprintf("%s/%s (container: %s)", pod.OwnerKind, pod.OwnerName, c.Name),
					Namespace: pod.Namespace,
					Title:     fmt.Sprintf("Container %s requests %dm CPU without limit", c.Name, c.CPURequest),
					TitleZh:   fmt.Sprintf("容器 %s 请求了 %dm CPU 但未设置上限", c.Name, c.CPURequest),
					Description: "High CPU request without limits may indicate over-provisioning. Consider profiling actual usage.",
					DescZh:      "高 CPU 请求且无上限可能表示过量分配。建议分析实际使用量。",
					SavePct:   30,
				})
			}

			// Flag containers with very high memory requests (>4GB)
			memGB := float64(c.MemRequest) / (1024 * 1024 * 1024)
			if memGB > 4 {
				suggestions = append(suggestions, CostSuggestion{
					Type:      "over-provisioned",
					Severity:  "medium",
					Resource:  fmt.Sprintf("%s/%s (container: %s)", pod.OwnerKind, pod.OwnerName, c.Name),
					Namespace: pod.Namespace,
					Title:     fmt.Sprintf("Container %s requests %.1fGB memory", c.Name, memGB),
					TitleZh:   fmt.Sprintf("容器 %s 请求了 %.1fGB 内存", c.Name, memGB),
					Description: "High memory request. Consider profiling actual memory usage with 'kubectl top pods'.",
					DescZh:      "内存请求过高。建议使用 'kubectl top pods' 分析实际内存使用量。",
					SavePct:   25,
				})
			}
		}
	}

	// Check cluster-level utilization
	if report.CPUUtilizationPct < 30 && report.TotalCPUCapacity > 0 {
		suggestions = append(suggestions, CostSuggestion{
			Type:     "idle",
			Severity: "high",
			Resource: "cluster",
			Title:    fmt.Sprintf("Cluster CPU utilization is only %.0f%%", report.CPUUtilizationPct),
			TitleZh:  fmt.Sprintf("集群 CPU 利用率仅 %.0f%%", report.CPUUtilizationPct),
			Description: fmt.Sprintf("Only %.0f%% of allocatable CPU is requested. Consider scaling down nodes.", report.CPUUtilizationPct),
			DescZh:      fmt.Sprintf("仅 %.0f%% 的可分配 CPU 被请求。考虑缩减节点数。", report.CPUUtilizationPct),
			SavePct: math.Round(100 - report.CPUUtilizationPct - 20), // leave 20% headroom
		})
	}

	if report.MemUtilizationPct < 30 && report.TotalMemCapacity > 0 {
		suggestions = append(suggestions, CostSuggestion{
			Type:     "idle",
			Severity: "high",
			Resource: "cluster",
			Title:    fmt.Sprintf("Cluster memory utilization is only %.0f%%", report.MemUtilizationPct),
			TitleZh:  fmt.Sprintf("集群内存利用率仅 %.0f%%", report.MemUtilizationPct),
			Description: fmt.Sprintf("Only %.0f%% of allocatable memory is requested. Consider scaling down.", report.MemUtilizationPct),
			DescZh:      fmt.Sprintf("仅 %.0f%% 的可分配内存被请求。考虑缩减规模。", report.MemUtilizationPct),
			SavePct: math.Round(100 - report.MemUtilizationPct - 20),
		})
	}

	return suggestions
}
