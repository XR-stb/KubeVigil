package analyzer

import (
	"context"
	"fmt"

	"github.com/XR-stb/kubevigil/internal/collector"
)

// ResourceAnalyzer checks for resource configuration issues.
type ResourceAnalyzer struct {
	snapshot *collector.ClusterSnapshot
}

func NewResourceAnalyzer(snapshot *collector.ClusterSnapshot) *ResourceAnalyzer {
	return &ResourceAnalyzer{snapshot: snapshot}
}

func (a *ResourceAnalyzer) Name() string        { return "resource" }
func (a *ResourceAnalyzer) Description() string  { return "Checks for resource misconfigurations: missing requests/limits" }

func (a *ResourceAnalyzer) Analyze(ctx context.Context) ([]Finding, error) {
	var findings []Finding

	for _, pod := range a.snapshot.Pods {
		// Skip completed/succeeded pods
		if pod.Phase == "Succeeded" {
			continue
		}
		findings = append(findings, a.checkMissingLimits(pod)...)
		findings = append(findings, a.checkMissingRequests(pod)...)
	}

	return findings, nil
}

// checkMissingLimits detects containers without resource limits.
func (a *ResourceAnalyzer) checkMissingLimits(pod collector.PodInfo) []Finding {
	var findings []Finding

	for _, c := range pod.Containers {
		missing := []string{}
		if c.CPULimit == 0 {
			missing = append(missing, "CPU")
		}
		if c.MemLimit == 0 {
			missing = append(missing, "Memory")
		}

		if len(missing) == 0 {
			continue
		}

		findings = append(findings, Finding{
			ID:       "resource-no-limits",
			Severity: SeverityWarning,
			Title:    fmt.Sprintf("Container %s has no %s limit", c.Name, joinAnd(missing)),
			TitleZh:  fmt.Sprintf("容器 %s 未设置 %s 限制", c.Name, joinAndZh(missing)),
			Message: fmt.Sprintf("Container '%s' in Pod '%s' (namespace '%s') has no %s limits set. "+
				"Without limits, this container could consume all available resources on the node, "+
				"affecting other workloads.",
				c.Name, pod.Name, pod.Namespace, joinAnd(missing)),
			MessageZh: fmt.Sprintf("命名空间 '%s' 中 Pod '%s' 的容器 '%s' 未设置 %s 限制。"+
				"没有限制的容器可能耗尽节点上所有可用资源，影响其他工作负载。",
				pod.Namespace, pod.Name, c.Name, joinAndZh(missing)),
			Suggestion: fmt.Sprintf("Set limits: kubectl set resources deployment/%s -n %s -c %s --limits=cpu=500m,memory=256Mi",
				pod.OwnerName, pod.Namespace, c.Name),
			SuggestionZh: fmt.Sprintf("设置限制: kubectl set resources deployment/%s -n %s -c %s --limits=cpu=500m,memory=256Mi",
				pod.OwnerName, pod.Namespace, c.Name),
			Resource: ResourceRef{
				Kind:      "Pod",
				Name:      pod.Name,
				Namespace: pod.Namespace,
			},
			Details: map[string]interface{}{
				"container":   c.Name,
				"cpu_limit":   c.CPULimit,
				"mem_limit":   c.MemLimit,
				"missing":     missing,
				"image":       c.Image,
				"owner":       pod.OwnerKind + "/" + pod.OwnerName,
			},
		})
	}
	return findings
}

// checkMissingRequests detects containers without resource requests.
func (a *ResourceAnalyzer) checkMissingRequests(pod collector.PodInfo) []Finding {
	var findings []Finding

	for _, c := range pod.Containers {
		missing := []string{}
		if c.CPURequest == 0 {
			missing = append(missing, "CPU")
		}
		if c.MemRequest == 0 {
			missing = append(missing, "Memory")
		}

		if len(missing) == 0 {
			continue
		}

		findings = append(findings, Finding{
			ID:       "resource-no-requests",
			Severity: SeverityInfo,
			Title:    fmt.Sprintf("Container %s has no %s request", c.Name, joinAnd(missing)),
			TitleZh:  fmt.Sprintf("容器 %s 未设置 %s 请求", c.Name, joinAndZh(missing)),
			Message: fmt.Sprintf("Container '%s' in Pod '%s' has no %s requests. "+
				"Without requests, the scheduler cannot make optimal placement decisions, "+
				"and the container gets best-effort QoS class.",
				c.Name, pod.Name, joinAnd(missing)),
			MessageZh: fmt.Sprintf("Pod '%s' 的容器 '%s' 未设置 %s 请求。"+
				"没有请求值，调度器无法做出最优调度决策，容器将获得 BestEffort QoS 级别。",
				pod.Name, c.Name, joinAndZh(missing)),
			Suggestion: fmt.Sprintf("Set requests: kubectl set resources deployment/%s -n %s -c %s --requests=cpu=100m,memory=128Mi",
				pod.OwnerName, pod.Namespace, c.Name),
			SuggestionZh: fmt.Sprintf("设置请求: kubectl set resources deployment/%s -n %s -c %s --requests=cpu=100m,memory=128Mi",
				pod.OwnerName, pod.Namespace, c.Name),
			Resource: ResourceRef{
				Kind:      "Pod",
				Name:      pod.Name,
				Namespace: pod.Namespace,
			},
			Details: map[string]interface{}{
				"container":   c.Name,
				"cpu_request": c.CPURequest,
				"mem_request": c.MemRequest,
				"missing":     missing,
			},
		})
	}
	return findings
}

func joinAnd(items []string) string {
	if len(items) == 1 {
		return items[0]
	}
	return items[0] + " and " + items[1]
}

func joinAndZh(items []string) string {
	if len(items) == 1 {
		return items[0]
	}
	return items[0] + " 和 " + items[1]
}
