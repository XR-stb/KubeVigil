package analyzer

import (
	"context"
	"fmt"
	"strings"

	"github.com/XR-stb/kubevigil/internal/collector"
)

// NodeAnalyzer checks for node-level issues.
type NodeAnalyzer struct {
	snapshot *collector.ClusterSnapshot
}

func NewNodeAnalyzer(snapshot *collector.ClusterSnapshot) *NodeAnalyzer {
	return &NodeAnalyzer{snapshot: snapshot}
}

func (a *NodeAnalyzer) Name() string        { return "node" }
func (a *NodeAnalyzer) Description() string  { return "Checks for node issues: NotReady, pressure conditions" }

func (a *NodeAnalyzer) Analyze(ctx context.Context) ([]Finding, error) {
	var findings []Finding

	for _, node := range a.snapshot.Nodes {
		findings = append(findings, a.checkNotReady(node)...)
		findings = append(findings, a.checkPressure(node)...)
	}

	return findings, nil
}

// checkNotReady detects nodes that are not ready.
func (a *NodeAnalyzer) checkNotReady(node collector.NodeInfo) []Finding {
	if node.Ready {
		return nil
	}

	return []Finding{{
		ID:       "node-not-ready",
		Severity: SeverityCritical,
		Title:    fmt.Sprintf("Node %s is NotReady", node.Name),
		TitleZh:  fmt.Sprintf("节点 %s 不可用 (NotReady)", node.Name),
		Message: fmt.Sprintf("Node '%s' is in NotReady state. "+
			"Pods on this node may be disrupted. Conditions: %s",
			node.Name, strings.Join(node.Conditions, ", ")),
		MessageZh: fmt.Sprintf("节点 '%s' 处于 NotReady 状态。"+
			"该节点上的 Pod 可能受到影响。异常状态: %s",
			node.Name, strings.Join(node.Conditions, ", ")),
		Suggestion:   fmt.Sprintf("Check node: kubectl describe node %s\nCheck kubelet: ssh %s 'systemctl status kubelet'", node.Name, node.Name),
		SuggestionZh: fmt.Sprintf("检查节点: kubectl describe node %s\n检查 kubelet: ssh %s 'systemctl status kubelet'", node.Name, node.Name),
		Resource: ResourceRef{
			Kind: "Node",
			Name: node.Name,
		},
		Details: map[string]interface{}{
			"conditions": node.Conditions,
			"cpu_cap":    node.CPUCapacity,
			"mem_cap":    node.MemoryCapacity,
		},
	}}
}

// checkPressure detects nodes with resource pressure conditions.
func (a *NodeAnalyzer) checkPressure(node collector.NodeInfo) []Finding {
	var findings []Finding

	pressureMap := map[string]struct {
		title, titleZh, msg, msgZh, sug, sugZh string
	}{
		"MemoryPressure": {
			title:   "Node %s has MemoryPressure",
			titleZh: "节点 %s 内存压力过大",
			msg:     "Node '%s' is under memory pressure. This may cause pod evictions.",
			msgZh:   "节点 '%s' 正承受内存压力。这可能导致 Pod 被驱逐。",
			sug:     "Check memory usage: kubectl top node %s\nConsider adding more nodes or reducing workload",
			sugZh:   "检查内存使用: kubectl top node %s\n考虑增加节点或减少工作负载",
		},
		"DiskPressure": {
			title:   "Node %s has DiskPressure",
			titleZh: "节点 %s 磁盘压力过大",
			msg:     "Node '%s' is under disk pressure. This may cause pod evictions and prevent new pods from scheduling.",
			msgZh:   "节点 '%s' 正承受磁盘压力。这可能导致 Pod 被驱逐并阻止新 Pod 调度。",
			sug:     "Check disk usage on node: ssh %s 'df -h'\nClean up unused images: docker system prune",
			sugZh:   "检查磁盘使用: ssh %s 'df -h'\n清理无用镜像: docker system prune",
		},
		"PIDPressure": {
			title:   "Node %s has PIDPressure",
			titleZh: "节点 %s PID 压力过大",
			msg:     "Node '%s' is running out of process IDs. This is a critical condition.",
			msgZh:   "节点 '%s' 进程 ID 即将耗尽。这是一个严重的问题。",
			sug:     "Check running processes: ssh %s 'ps aux | wc -l'\nIdentify PID-heavy workloads",
			sugZh:   "检查运行进程: ssh %s 'ps aux | wc -l'\n找出占用大量 PID 的工作负载",
		},
	}

	for _, cond := range node.Conditions {
		if p, ok := pressureMap[cond]; ok {
			severity := SeverityWarning
			if cond == "PIDPressure" {
				severity = SeverityCritical
			}

			findings = append(findings, Finding{
				ID:           "node-" + strings.ToLower(cond),
				Severity:     severity,
				Title:        fmt.Sprintf(p.title, node.Name),
				TitleZh:      fmt.Sprintf(p.titleZh, node.Name),
				Message:      fmt.Sprintf(p.msg, node.Name),
				MessageZh:    fmt.Sprintf(p.msgZh, node.Name),
				Suggestion:   fmt.Sprintf(p.sug, node.Name),
				SuggestionZh: fmt.Sprintf(p.sugZh, node.Name),
				Resource: ResourceRef{
					Kind: "Node",
					Name: node.Name,
				},
				Details: map[string]interface{}{
					"condition": cond,
				},
			})
		}
	}

	return findings
}
