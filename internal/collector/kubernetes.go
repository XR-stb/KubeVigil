package collector

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

// KubernetesCollector collects data from a Kubernetes cluster.
type KubernetesCollector struct {
	client            kubernetes.Interface
	namespaces        []string
	excludeNamespaces map[string]bool
}

// NewKubernetesCollector creates a new collector with the given kubeconfig.
// If kubeconfig is empty, it tries in-cluster config, then default ~/.kube/config.
func NewKubernetesCollector(kubeconfig string, namespaces []string, excludeNs []string) (*KubernetesCollector, error) {
	config, err := buildConfig(kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("failed to build kubernetes config: %w", err)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes client: %w", err)
	}

	excludeMap := make(map[string]bool)
	for _, ns := range excludeNs {
		excludeMap[ns] = true
	}

	return &KubernetesCollector{
		client:            clientset,
		namespaces:        namespaces,
		excludeNamespaces: excludeMap,
	}, nil
}

// buildConfig tries multiple strategies to get a K8s config.
func buildConfig(kubeconfig string) (*rest.Config, error) {
	// 1. If explicit path provided, use it
	if kubeconfig != "" {
		return clientcmd.BuildConfigFromFlags("", kubeconfig)
	}

	// 2. Try in-cluster config (when running inside K8s)
	if config, err := rest.InClusterConfig(); err == nil {
		return config, nil
	}

	// 3. Fall back to default kubeconfig
	if home := homedir.HomeDir(); home != "" {
		return clientcmd.BuildConfigFromFlags("", filepath.Join(home, ".kube", "config"))
	}

	return nil, fmt.Errorf("no kubeconfig found: set KUBECONFIG or pass --kubeconfig")
}

// Collect gathers a full cluster snapshot.
func (c *KubernetesCollector) Collect(ctx context.Context) (*ClusterSnapshot, error) {
	snapshot := &ClusterSnapshot{
		Timestamp: time.Now(),
	}

	// Determine which namespaces to scan
	targetNamespaces, err := c.resolveNamespaces(ctx)
	if err != nil {
		return nil, fmt.Errorf("resolve namespaces: %w", err)
	}

	// Collect nodes (cluster-wide)
	nodes, err := c.collectNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("collect nodes: %w", err)
	}
	snapshot.Nodes = nodes

	// Collect resources from each namespace
	for _, ns := range targetNamespaces {
		pods, err := c.collectPods(ctx, ns)
		if err != nil {
			continue // Log and skip failed namespaces
		}
		snapshot.Pods = append(snapshot.Pods, pods...)

		events, err := c.collectEvents(ctx, ns)
		if err != nil {
			continue
		}
		snapshot.Events = append(snapshot.Events, events...)

		services, err := c.collectServices(ctx, ns)
		if err != nil {
			continue
		}
		snapshot.Services = append(snapshot.Services, services...)
	}

	return snapshot, nil
}

// resolveNamespaces determines which namespaces to scan.
func (c *KubernetesCollector) resolveNamespaces(ctx context.Context) ([]string, error) {
	// If specific namespaces are configured, use those
	if len(c.namespaces) > 0 {
		return c.namespaces, nil
	}

	// Otherwise, list all namespaces and exclude the configured ones
	nsList, err := c.client.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []string
	for _, ns := range nsList.Items {
		if !c.excludeNamespaces[ns.Name] {
			result = append(result, ns.Name)
		}
	}
	return result, nil
}

// collectNodes gathers information about all cluster nodes.
func (c *KubernetesCollector) collectNodes(ctx context.Context) ([]NodeInfo, error) {
	nodeList, err := c.client.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var nodes []NodeInfo
	for _, node := range nodeList.Items {
		info := NodeInfo{
			Name:           node.Name,
			Ready:          isNodeReady(&node),
			Conditions:     getNodeConditions(&node),
			CPUCapacity:    node.Status.Capacity.Cpu().MilliValue(),
			MemoryCapacity: node.Status.Capacity.Memory().Value(),
			CPUAllocatable: node.Status.Allocatable.Cpu().MilliValue(),
			MemAllocatable: node.Status.Allocatable.Memory().Value(),
			Labels:         node.Labels,
		}
		nodes = append(nodes, info)
	}
	return nodes, nil
}

// collectPods gathers information about all pods in a namespace.
func (c *KubernetesCollector) collectPods(ctx context.Context, namespace string) ([]PodInfo, error) {
	podList, err := c.client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var pods []PodInfo
	for _, pod := range podList.Items {
		info := PodInfo{
			Name:         pod.Name,
			Namespace:    pod.Namespace,
			Phase:        string(pod.Status.Phase),
			Ready:        isPodReady(&pod),
			RestartCount: getTotalRestartCount(&pod),
			NodeName:     pod.Spec.NodeName,
			Containers:   getContainerInfos(&pod),
			Conditions:   getPodConditions(&pod),
			CreatedAt:    pod.CreationTimestamp.Time,
		}

		// Get owner reference
		if len(pod.OwnerReferences) > 0 {
			info.OwnerKind = pod.OwnerReferences[0].Kind
			info.OwnerName = pod.OwnerReferences[0].Name
		}

		pods = append(pods, info)
	}
	return pods, nil
}

// collectEvents gathers warning events from a namespace.
func (c *KubernetesCollector) collectEvents(ctx context.Context, namespace string) ([]EventInfo, error) {
	// Only get events from the last hour to avoid noise
	eventList, err := c.client.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	cutoff := time.Now().Add(-1 * time.Hour)
	var events []EventInfo
	for _, event := range eventList.Items {
		lastSeen := event.LastTimestamp.Time
		if event.Series != nil {
			lastSeen = event.Series.LastObservedTime.Time
		}
		if lastSeen.Before(cutoff) {
			continue
		}

		info := EventInfo{
			Type:      event.Type,
			Reason:    event.Reason,
			Message:   event.Message,
			Object:    fmt.Sprintf("%s/%s", event.InvolvedObject.Kind, event.InvolvedObject.Name),
			Namespace: event.Namespace,
			Count:     event.Count,
			LastSeen:  lastSeen,
		}
		if !event.FirstTimestamp.IsZero() {
			info.FirstSeen = event.FirstTimestamp.Time
		}

		events = append(events, info)
	}
	return events, nil
}

// collectServices gathers service information from a namespace.
func (c *KubernetesCollector) collectServices(ctx context.Context, namespace string) ([]ServiceInfo, error) {
	svcList, err := c.client.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var services []ServiceInfo
	for _, svc := range svcList.Items {
		info := ServiceInfo{
			Name:      svc.Name,
			Namespace: svc.Namespace,
			Type:      string(svc.Spec.Type),
			ClusterIP: svc.Spec.ClusterIP,
			Selector:  svc.Spec.Selector,
		}

		for _, port := range svc.Spec.Ports {
			info.Ports = append(info.Ports, fmt.Sprintf("%d/%s", port.Port, port.Protocol))
		}

		// Check endpoint count
		endpoints, err := c.client.CoreV1().Endpoints(namespace).Get(ctx, svc.Name, metav1.GetOptions{})
		if err == nil {
			count := 0
			for _, subset := range endpoints.Subsets {
				count += len(subset.Addresses)
			}
			info.EndpointCount = count
		}

		services = append(services, info)
	}
	return services, nil
}

// --- Helper functions ---

func isNodeReady(node *corev1.Node) bool {
	for _, cond := range node.Status.Conditions {
		if cond.Type == corev1.NodeReady {
			return cond.Status == corev1.ConditionTrue
		}
	}
	return false
}

func getNodeConditions(node *corev1.Node) []string {
	var conditions []string
	for _, cond := range node.Status.Conditions {
		if cond.Type == corev1.NodeReady && cond.Status != corev1.ConditionTrue {
			conditions = append(conditions, "NotReady")
		}
		if cond.Type == corev1.NodeMemoryPressure && cond.Status == corev1.ConditionTrue {
			conditions = append(conditions, "MemoryPressure")
		}
		if cond.Type == corev1.NodeDiskPressure && cond.Status == corev1.ConditionTrue {
			conditions = append(conditions, "DiskPressure")
		}
		if cond.Type == corev1.NodePIDPressure && cond.Status == corev1.ConditionTrue {
			conditions = append(conditions, "PIDPressure")
		}
	}
	return conditions
}

func isPodReady(pod *corev1.Pod) bool {
	for _, cond := range pod.Status.Conditions {
		if cond.Type == corev1.PodReady {
			return cond.Status == corev1.ConditionTrue
		}
	}
	return false
}

func getTotalRestartCount(pod *corev1.Pod) int32 {
	var total int32
	for _, cs := range pod.Status.ContainerStatuses {
		total += cs.RestartCount
	}
	return total
}

func getPodConditions(pod *corev1.Pod) []string {
	var conditions []string
	for _, cond := range pod.Status.Conditions {
		if cond.Status != corev1.ConditionTrue && cond.Message != "" {
			conditions = append(conditions, fmt.Sprintf("%s: %s", cond.Type, cond.Message))
		}
	}
	return conditions
}

func getContainerInfos(pod *corev1.Pod) []ContainerInfo {
	var containers []ContainerInfo

	// Build a map of container specs for resource info
	specMap := make(map[string]corev1.Container)
	for _, c := range pod.Spec.Containers {
		specMap[c.Name] = c
	}

	for _, cs := range pod.Status.ContainerStatuses {
		info := ContainerInfo{
			Name:         cs.Name,
			Image:        cs.Image,
			Ready:        cs.Ready,
			RestartCount: cs.RestartCount,
		}

		// State
		if cs.State.Running != nil {
			info.State = "Running"
		} else if cs.State.Waiting != nil {
			info.State = "Waiting"
			info.StateReason = cs.State.Waiting.Reason
			info.StateMessage = cs.State.Waiting.Message
		} else if cs.State.Terminated != nil {
			info.State = "Terminated"
			info.StateReason = cs.State.Terminated.Reason
			info.StateMessage = cs.State.Terminated.Message
			info.ExitCode = cs.State.Terminated.ExitCode
		}

		// Check last termination state for OOMKilled etc.
		if cs.LastTerminationState.Terminated != nil {
			if info.StateReason == "" || info.StateReason == "CrashLoopBackOff" {
				info.StateReason = cs.LastTerminationState.Terminated.Reason
				info.ExitCode = cs.LastTerminationState.Terminated.ExitCode
			}
		}

		// Resource requests/limits from spec
		if spec, ok := specMap[cs.Name]; ok {
			info.CPURequest = spec.Resources.Requests.Cpu().MilliValue()
			info.CPULimit = spec.Resources.Limits.Cpu().MilliValue()
			info.MemRequest = spec.Resources.Requests.Memory().Value()
			info.MemLimit = spec.Resources.Limits.Memory().Value()

			// Security context
			if spec.SecurityContext != nil {
				if spec.SecurityContext.Privileged != nil {
					info.Privileged = *spec.SecurityContext.Privileged
				}
				if spec.SecurityContext.RunAsUser != nil && *spec.SecurityContext.RunAsUser == 0 {
					info.RunAsRoot = true
				}
				if spec.SecurityContext.RunAsNonRoot != nil && !*spec.SecurityContext.RunAsNonRoot {
					info.RunAsRoot = true
				}
			}
		}

		containers = append(containers, info)
	}
	return containers
}
