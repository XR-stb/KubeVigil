package analyzer

import (
	"context"
	"fmt"

	"github.com/XR-stb/kubevigil/internal/collector"
)

// PodAnalyzer checks for common pod-level issues.
type PodAnalyzer struct {
	snapshot *collector.ClusterSnapshot
}

func NewPodAnalyzer(snapshot *collector.ClusterSnapshot) *PodAnalyzer {
	return &PodAnalyzer{snapshot: snapshot}
}

func (a *PodAnalyzer) Name() string        { return "pod" }
func (a *PodAnalyzer) Description() string  { return "Checks for pod-level issues: CrashLoop, OOM, Pending, ImagePull" }

func (a *PodAnalyzer) Analyze(ctx context.Context) ([]Finding, error) {
	var findings []Finding

	for _, pod := range a.snapshot.Pods {
		findings = append(findings, a.checkCrashLoop(pod)...)
		findings = append(findings, a.checkOOMKilled(pod)...)
		findings = append(findings, a.checkPending(pod)...)
		findings = append(findings, a.checkImagePull(pod)...)
		findings = append(findings, a.checkFrequentRestarts(pod)...)
	}

	return findings, nil
}

// checkCrashLoop detects containers in CrashLoopBackOff state.
func (a *PodAnalyzer) checkCrashLoop(pod collector.PodInfo) []Finding {
	var findings []Finding

	for _, c := range pod.Containers {
		if c.StateReason == "CrashLoopBackOff" {
			detail := fmt.Sprintf("Exit code: %d", c.ExitCode)
			if c.StateMessage != "" {
				detail += ", Message: " + c.StateMessage
			}

			suggestion := "Check container logs: kubectl logs %s -n %s -c %s --previous"
			suggestionZh := "查看容器日志: kubectl logs %s -n %s -c %s --previous"

			findings = append(findings, Finding{
				ID:       "pod-crashloop",
				Severity: SeverityCritical,
				Title:    fmt.Sprintf("Container %s in CrashLoopBackOff", c.Name),
				TitleZh:  fmt.Sprintf("容器 %s 处于 CrashLoopBackOff 状态", c.Name),
				Message: fmt.Sprintf("Container '%s' in Pod '%s' is crash-looping. "+
					"It has restarted %d times. %s",
					c.Name, pod.Name, c.RestartCount, detail),
				MessageZh: fmt.Sprintf("Pod '%s' 中的容器 '%s' 正在崩溃循环。"+
					"已重启 %d 次。%s",
					pod.Name, c.Name, c.RestartCount, detail),
				Suggestion:   fmt.Sprintf(suggestion, pod.Name, pod.Namespace, c.Name),
				SuggestionZh: fmt.Sprintf(suggestionZh, pod.Name, pod.Namespace, c.Name),
				Resource: ResourceRef{
					Kind:      "Pod",
					Name:      pod.Name,
					Namespace: pod.Namespace,
				},
				Details: map[string]interface{}{
					"container":     c.Name,
					"restart_count": c.RestartCount,
					"exit_code":     c.ExitCode,
					"state_reason":  c.StateReason,
					"state_message": c.StateMessage,
					"image":         c.Image,
				},
			})
		}
	}
	return findings
}

// checkOOMKilled detects containers killed due to Out Of Memory.
func (a *PodAnalyzer) checkOOMKilled(pod collector.PodInfo) []Finding {
	var findings []Finding

	for _, c := range pod.Containers {
		if c.StateReason == "OOMKilled" || c.ExitCode == 137 {
			memLimit := "not set"
			if c.MemLimit > 0 {
				memLimit = fmt.Sprintf("%dMi", c.MemLimit/(1024*1024))
			}

			findings = append(findings, Finding{
				ID:       "pod-oomkilled",
				Severity: SeverityCritical,
				Title:    fmt.Sprintf("Container %s OOMKilled", c.Name),
				TitleZh:  fmt.Sprintf("容器 %s 内存溢出被杀 (OOMKilled)", c.Name),
				Message: fmt.Sprintf("Container '%s' in Pod '%s' was killed due to Out Of Memory. "+
					"Current memory limit: %s. The container has restarted %d times.",
					c.Name, pod.Name, memLimit, c.RestartCount),
				MessageZh: fmt.Sprintf("Pod '%s' 中的容器 '%s' 因内存不足被杀死。"+
					"当前内存限制: %s。已重启 %d 次。",
					pod.Name, c.Name, memLimit, c.RestartCount),
				Suggestion: fmt.Sprintf("Increase memory limit: kubectl set resources deployment/%s -n %s --limits=memory=512Mi "+
					"(adjust value based on actual usage)", pod.OwnerName, pod.Namespace),
				SuggestionZh: fmt.Sprintf("增加内存限制: kubectl set resources deployment/%s -n %s --limits=memory=512Mi "+
					"(根据实际使用量调整)", pod.OwnerName, pod.Namespace),
				Resource: ResourceRef{
					Kind:      "Pod",
					Name:      pod.Name,
					Namespace: pod.Namespace,
				},
				Details: map[string]interface{}{
					"container":    c.Name,
					"mem_limit":    c.MemLimit,
					"exit_code":    c.ExitCode,
					"restart_count": c.RestartCount,
					"image":        c.Image,
					"owner":        pod.OwnerKind + "/" + pod.OwnerName,
				},
			})
		}
	}
	return findings
}

// checkPending detects pods stuck in Pending state.
func (a *PodAnalyzer) checkPending(pod collector.PodInfo) []Finding {
	if pod.Phase != "Pending" {
		return nil
	}

	// Determine likely cause from conditions
	cause := "Unknown"
	causeZh := "未知"
	suggestion := "Check events: kubectl describe pod %s -n %s"
	suggestionZh := "查看事件: kubectl describe pod %s -n %s"

	for _, cond := range pod.Conditions {
		if contains(cond, "Insufficient cpu") || contains(cond, "Insufficient memory") {
			cause = "Insufficient resources on available nodes"
			causeZh = "可用节点资源不足"
			suggestion = "Scale up the cluster or reduce resource requests"
			suggestionZh = "扩容集群或降低资源请求"
		} else if contains(cond, "no nodes available") {
			cause = "No schedulable nodes available"
			causeZh = "没有可调度的节点"
			suggestion = "Check node status: kubectl get nodes"
			suggestionZh = "检查节点状态: kubectl get nodes"
		} else if contains(cond, "persistentvolumeclaim") || contains(cond, "pvc") {
			cause = "PersistentVolumeClaim not bound"
			causeZh = "PVC 未绑定"
			suggestion = "Check PVC status: kubectl get pvc -n %s"
			suggestionZh = "检查 PVC 状态: kubectl get pvc -n %s"
		}
	}

	return []Finding{{
		ID:       "pod-pending",
		Severity: SeverityWarning,
		Title:    fmt.Sprintf("Pod %s stuck in Pending", pod.Name),
		TitleZh:  fmt.Sprintf("Pod %s 处于 Pending 状态", pod.Name),
		Message: fmt.Sprintf("Pod '%s' in namespace '%s' has been Pending. Likely cause: %s.",
			pod.Name, pod.Namespace, cause),
		MessageZh: fmt.Sprintf("命名空间 '%s' 中的 Pod '%s' 处于 Pending 状态。可能原因: %s。",
			pod.Namespace, pod.Name, causeZh),
		Suggestion:   fmt.Sprintf(suggestion, pod.Name, pod.Namespace),
		SuggestionZh: fmt.Sprintf(suggestionZh, pod.Name, pod.Namespace),
		Resource: ResourceRef{
			Kind:      "Pod",
			Name:      pod.Name,
			Namespace: pod.Namespace,
		},
		Details: map[string]interface{}{
			"cause":      cause,
			"conditions": pod.Conditions,
			"node_name":  pod.NodeName,
		},
	}}
}

// checkImagePull detects containers failing to pull images.
func (a *PodAnalyzer) checkImagePull(pod collector.PodInfo) []Finding {
	var findings []Finding

	for _, c := range pod.Containers {
		if c.StateReason == "ImagePullBackOff" || c.StateReason == "ErrImagePull" {
			findings = append(findings, Finding{
				ID:       "pod-imagepull",
				Severity: SeverityWarning,
				Title:    fmt.Sprintf("Container %s ImagePullBackOff", c.Name),
				TitleZh:  fmt.Sprintf("容器 %s 镜像拉取失败", c.Name),
				Message: fmt.Sprintf("Container '%s' in Pod '%s' cannot pull image '%s'. "+
					"This could be due to: incorrect image name/tag, missing registry credentials, "+
					"or network issues.",
					c.Name, pod.Name, c.Image),
				MessageZh: fmt.Sprintf("Pod '%s' 中的容器 '%s' 无法拉取镜像 '%s'。"+
					"可能原因: 镜像名称/标签错误、缺少仓库认证凭据、或网络问题。",
					pod.Name, c.Name, c.Image),
				Suggestion:   fmt.Sprintf("Verify image exists: docker pull %s\nCheck secrets: kubectl get secrets -n %s", c.Image, pod.Namespace),
				SuggestionZh: fmt.Sprintf("验证镜像是否存在: docker pull %s\n检查密钥: kubectl get secrets -n %s", c.Image, pod.Namespace),
				Resource: ResourceRef{
					Kind:      "Pod",
					Name:      pod.Name,
					Namespace: pod.Namespace,
				},
				Details: map[string]interface{}{
					"container":    c.Name,
					"image":        c.Image,
					"state_reason": c.StateReason,
					"message":      c.StateMessage,
				},
			})
		}
	}
	return findings
}

// checkFrequentRestarts detects containers with high restart counts.
func (a *PodAnalyzer) checkFrequentRestarts(pod collector.PodInfo) []Finding {
	var findings []Finding
	const restartThreshold int32 = 5

	for _, c := range pod.Containers {
		// Skip if already reported as CrashLoop or OOM
		if c.StateReason == "CrashLoopBackOff" || c.StateReason == "OOMKilled" || c.ExitCode == 137 {
			continue
		}

		if c.RestartCount >= restartThreshold {
			findings = append(findings, Finding{
				ID:       "pod-frequent-restarts",
				Severity: SeverityWarning,
				Title:    fmt.Sprintf("Container %s restarted %d times", c.Name, c.RestartCount),
				TitleZh:  fmt.Sprintf("容器 %s 已重启 %d 次", c.Name, c.RestartCount),
				Message: fmt.Sprintf("Container '%s' in Pod '%s' has restarted %d times (threshold: %d). "+
					"This indicates instability even if it's currently running.",
					c.Name, pod.Name, c.RestartCount, restartThreshold),
				MessageZh: fmt.Sprintf("Pod '%s' 中的容器 '%s' 已重启 %d 次（阈值: %d）。"+
					"即使当前正在运行，这也表明服务不稳定。",
					pod.Name, c.Name, c.RestartCount, restartThreshold),
				Suggestion:   fmt.Sprintf("Review logs: kubectl logs %s -n %s -c %s --previous", pod.Name, pod.Namespace, c.Name),
				SuggestionZh: fmt.Sprintf("查看日志: kubectl logs %s -n %s -c %s --previous", pod.Name, pod.Namespace, c.Name),
				Resource: ResourceRef{
					Kind:      "Pod",
					Name:      pod.Name,
					Namespace: pod.Namespace,
				},
				Details: map[string]interface{}{
					"container":     c.Name,
					"restart_count": c.RestartCount,
					"exit_code":     c.ExitCode,
					"state":         c.State,
					"image":         c.Image,
				},
			})
		}
	}
	return findings
}

// contains checks if a string contains a substring (case-insensitive).
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		len(s) > 0 && len(substr) > 0 && containsLower(s, substr))
}

func containsLower(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if equalFoldSlice(s[i:i+len(substr)], substr) {
			return true
		}
	}
	return false
}

func equalFoldSlice(a, b string) bool {
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 32
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 32
		}
		if ca != cb {
			return false
		}
	}
	return true
}
