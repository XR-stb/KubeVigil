package analyzer

import (
	"context"
	"fmt"

	"github.com/XR-stb/kubevigil/internal/collector"
)

// ServiceAnalyzer checks for service-level issues.
type ServiceAnalyzer struct {
	snapshot *collector.ClusterSnapshot
}

func NewServiceAnalyzer(snapshot *collector.ClusterSnapshot) *ServiceAnalyzer {
	return &ServiceAnalyzer{snapshot: snapshot}
}

func (a *ServiceAnalyzer) Name() string        { return "service" }
func (a *ServiceAnalyzer) Description() string  { return "Checks for service issues: empty endpoints, selector mismatch" }

func (a *ServiceAnalyzer) Analyze(ctx context.Context) ([]Finding, error) {
	var findings []Finding

	for _, svc := range a.snapshot.Services {
		findings = append(findings, a.checkEmptyEndpoints(svc)...)
	}

	return findings, nil
}

// checkEmptyEndpoints detects services with no backing endpoints.
func (a *ServiceAnalyzer) checkEmptyEndpoints(svc collector.ServiceInfo) []Finding {
	// Skip headless services and services without selectors
	if svc.ClusterIP == "None" || len(svc.Selector) == 0 {
		return nil
	}

	if svc.EndpointCount > 0 {
		return nil
	}

	return []Finding{{
		ID:       "service-no-endpoints",
		Severity: SeverityWarning,
		Title:    fmt.Sprintf("Service %s has no endpoints", svc.Name),
		TitleZh:  fmt.Sprintf("Service %s 没有后端 Endpoint", svc.Name),
		Message: fmt.Sprintf("Service '%s' in namespace '%s' has 0 endpoints. "+
			"This means no pods are matching the service selector, "+
			"so traffic to this service will fail.",
			svc.Name, svc.Namespace),
		MessageZh: fmt.Sprintf("命名空间 '%s' 中的 Service '%s' 有 0 个 Endpoint。"+
			"这意味着没有 Pod 匹配该 Service 的 Selector，"+
			"发往此 Service 的流量将全部失败。",
			svc.Namespace, svc.Name),
		Suggestion: fmt.Sprintf("Check selector match: kubectl get pods -n %s -l %s\n"+
			"View service details: kubectl describe svc %s -n %s",
			svc.Namespace, selectorString(svc.Selector), svc.Name, svc.Namespace),
		SuggestionZh: fmt.Sprintf("检查 Selector 匹配: kubectl get pods -n %s -l %s\n"+
			"查看 Service 详情: kubectl describe svc %s -n %s",
			svc.Namespace, selectorString(svc.Selector), svc.Name, svc.Namespace),
		Resource: ResourceRef{
			Kind:      "Service",
			Name:      svc.Name,
			Namespace: svc.Namespace,
		},
		Details: map[string]interface{}{
			"type":           svc.Type,
			"selector":       svc.Selector,
			"endpoint_count": svc.EndpointCount,
			"ports":          svc.Ports,
		},
	}}
}

func selectorString(selector map[string]string) string {
	result := ""
	for k, v := range selector {
		if result != "" {
			result += ","
		}
		result += k + "=" + v
	}
	return result
}
