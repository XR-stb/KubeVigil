// Package collector handles data collection from Kubernetes clusters and Prometheus.
package collector

import "time"

// ClusterSnapshot represents a point-in-time snapshot of the cluster state.
type ClusterSnapshot struct {
	Timestamp  time.Time     `json:"timestamp"`
	Nodes      []NodeInfo    `json:"nodes"`
	Pods       []PodInfo     `json:"pods"`
	Events     []EventInfo   `json:"events"`
	Services   []ServiceInfo `json:"services"`
}

// NodeInfo holds information about a Kubernetes node.
type NodeInfo struct {
	Name            string            `json:"name"`
	Ready           bool              `json:"ready"`
	Conditions      []string          `json:"conditions"` // NotReady, MemoryPressure, DiskPressure, PIDPressure
	CPUCapacity     int64             `json:"cpu_capacity_millicores"`
	MemoryCapacity  int64             `json:"memory_capacity_bytes"`
	CPUAllocatable  int64             `json:"cpu_allocatable_millicores"`
	MemAllocatable  int64             `json:"mem_allocatable_bytes"`
	PodCount        int               `json:"pod_count"`
	Labels          map[string]string `json:"labels"`
}

// PodInfo holds information about a Kubernetes pod.
type PodInfo struct {
	Name            string          `json:"name"`
	Namespace       string          `json:"namespace"`
	Phase           string          `json:"phase"` // Running, Pending, Failed, Succeeded, Unknown
	Ready           bool            `json:"ready"`
	RestartCount    int32           `json:"restart_count"`
	NodeName        string          `json:"node_name"`
	Containers      []ContainerInfo `json:"containers"`
	Conditions      []string        `json:"conditions"`
	OwnerKind       string          `json:"owner_kind"`      // Deployment, StatefulSet, DaemonSet, Job
	OwnerName       string          `json:"owner_name"`
	CreatedAt       time.Time       `json:"created_at"`
}

// ContainerInfo holds information about a container within a pod.
type ContainerInfo struct {
	Name            string `json:"name"`
	Image           string `json:"image"`
	Ready           bool   `json:"ready"`
	RestartCount    int32  `json:"restart_count"`
	State           string `json:"state"`           // Running, Waiting, Terminated
	StateReason     string `json:"state_reason"`    // CrashLoopBackOff, ImagePullBackOff, OOMKilled, etc.
	StateMessage    string `json:"state_message"`
	ExitCode        int32  `json:"exit_code"`
	CPURequest      int64  `json:"cpu_request_millicores"`
	CPULimit        int64  `json:"cpu_limit_millicores"`
	MemRequest      int64  `json:"mem_request_bytes"`
	MemLimit        int64  `json:"mem_limit_bytes"`
	Privileged      bool   `json:"privileged"`
	RunAsRoot       bool   `json:"run_as_root"`
}

// EventInfo holds a Kubernetes event.
type EventInfo struct {
	Type      string    `json:"type"`      // Normal, Warning
	Reason    string    `json:"reason"`
	Message   string    `json:"message"`
	Object    string    `json:"object"`    // e.g., "Pod/nginx-xxx"
	Namespace string    `json:"namespace"`
	Count     int32     `json:"count"`
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
}

// ServiceInfo holds information about a Kubernetes service.
type ServiceInfo struct {
	Name           string   `json:"name"`
	Namespace      string   `json:"namespace"`
	Type           string   `json:"type"` // ClusterIP, NodePort, LoadBalancer
	ClusterIP      string   `json:"cluster_ip"`
	Ports          []string `json:"ports"`
	Selector       map[string]string `json:"selector"`
	EndpointCount  int      `json:"endpoint_count"`
}
