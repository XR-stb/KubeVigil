package analyzer

import (
	"context"
	"fmt"

	"github.com/XR-stb/kubevigil/internal/collector"
)

// SecurityAnalyzer checks for security-related issues.
type SecurityAnalyzer struct {
	snapshot *collector.ClusterSnapshot
}

func NewSecurityAnalyzer(snapshot *collector.ClusterSnapshot) *SecurityAnalyzer {
	return &SecurityAnalyzer{snapshot: snapshot}
}

func (a *SecurityAnalyzer) Name() string        { return "security" }
func (a *SecurityAnalyzer) Description() string  { return "Checks for security risks: privileged containers, root user" }

func (a *SecurityAnalyzer) Analyze(ctx context.Context) ([]Finding, error) {
	var findings []Finding

	for _, pod := range a.snapshot.Pods {
		if pod.Phase == "Succeeded" {
			continue
		}
		findings = append(findings, a.checkPrivileged(pod)...)
		findings = append(findings, a.checkRunAsRoot(pod)...)
	}

	return findings, nil
}

// checkPrivileged detects containers running in privileged mode.
func (a *SecurityAnalyzer) checkPrivileged(pod collector.PodInfo) []Finding {
	var findings []Finding

	for _, c := range pod.Containers {
		if !c.Privileged {
			continue
		}

		findings = append(findings, Finding{
			ID:       "security-privileged",
			Severity: SeverityWarning,
			Title:    fmt.Sprintf("Container %s runs in privileged mode", c.Name),
			TitleZh:  fmt.Sprintf("容器 %s 以特权模式运行", c.Name),
			Message: fmt.Sprintf("Container '%s' in Pod '%s' (namespace '%s') is running in privileged mode. "+
				"Privileged containers have full access to the host, which is a significant security risk. "+
				"If compromised, an attacker gains full host access.",
				c.Name, pod.Name, pod.Namespace),
			MessageZh: fmt.Sprintf("命名空间 '%s' 中 Pod '%s' 的容器 '%s' 以特权模式运行。"+
				"特权容器拥有对宿主机的完全访问权限，这是一个重大安全风险。"+
				"一旦被攻破，攻击者将获得宿主机的完全访问权限。",
				pod.Namespace, pod.Name, c.Name),
			Suggestion:   "Remove 'privileged: true' from securityContext unless absolutely necessary.\nConsider using specific capabilities instead.",
			SuggestionZh: "从 securityContext 中移除 'privileged: true'，除非确实必要。\n考虑使用特定的 capabilities 替代。",
			Resource: ResourceRef{
				Kind:      "Pod",
				Name:      pod.Name,
				Namespace: pod.Namespace,
			},
			Details: map[string]interface{}{
				"container": c.Name,
				"image":     c.Image,
				"owner":     pod.OwnerKind + "/" + pod.OwnerName,
			},
		})
	}
	return findings
}

// checkRunAsRoot detects containers explicitly running as root user.
func (a *SecurityAnalyzer) checkRunAsRoot(pod collector.PodInfo) []Finding {
	var findings []Finding

	for _, c := range pod.Containers {
		if !c.RunAsRoot {
			continue
		}

		findings = append(findings, Finding{
			ID:       "security-run-as-root",
			Severity: SeverityInfo,
			Title:    fmt.Sprintf("Container %s runs as root", c.Name),
			TitleZh:  fmt.Sprintf("容器 %s 以 root 用户运行", c.Name),
			Message: fmt.Sprintf("Container '%s' in Pod '%s' is running as root (UID 0). "+
				"Running as root inside a container increases the attack surface if the container is compromised.",
				c.Name, pod.Name),
			MessageZh: fmt.Sprintf("Pod '%s' 中的容器 '%s' 以 root 用户（UID 0）运行。"+
				"在容器中以 root 运行会增加被攻破后的攻击面。",
				pod.Name, c.Name),
			Suggestion:   "Add 'runAsNonRoot: true' and 'runAsUser: 1000' to securityContext.",
			SuggestionZh: "在 securityContext 中添加 'runAsNonRoot: true' 和 'runAsUser: 1000'。",
			Resource: ResourceRef{
				Kind:      "Pod",
				Name:      pod.Name,
				Namespace: pod.Namespace,
			},
			Details: map[string]interface{}{
				"container": c.Name,
				"image":     c.Image,
			},
		})
	}
	return findings
}
