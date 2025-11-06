package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

// K8sClient wraps the Kubernetes clientset
type K8sClient struct {
	clientset *kubernetes.Clientset
}

// NewK8sClient creates a new Kubernetes client
func NewK8sClient() (*K8sClient, error) {
	var config *rest.Config
	var err error

	// Try in-cluster config first
	config, err = rest.InClusterConfig()
	if err != nil {
		// Fall back to kubeconfig
		var kubeconfig string
		if home := homedir.HomeDir(); home != "" {
			kubeconfig = filepath.Join(home, ".kube", "config")
		}
		if envKubeconfig := os.Getenv("KUBECONFIG"); envKubeconfig != "" {
			kubeconfig = envKubeconfig
		}

		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			return nil, fmt.Errorf("failed to create kubernetes config: %w", err)
		}
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes clientset: %w", err)
	}

	return &K8sClient{clientset: clientset}, nil
}

// PodInfo represents simplified pod information
type PodInfo struct {
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	Status    string            `json:"status"`
	PodIP     string            `json:"podIP,omitempty"`
	NodeName  string            `json:"nodeName,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
}

// DeploymentInfo represents simplified deployment information
type DeploymentInfo struct {
	Name              string            `json:"name"`
	Namespace         string            `json:"namespace"`
	Replicas          int32             `json:"replicas"`
	AvailableReplicas int32             `json:"availableReplicas"`
	Labels            map[string]string `json:"labels,omitempty"`
}

// ServiceInfo represents simplified service information
type ServiceInfo struct {
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	Type      string            `json:"type"`
	ClusterIP string            `json:"clusterIP,omitempty"`
	Ports     []string          `json:"ports,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
}

// NodeInfo represents simplified node information
type NodeInfo struct {
	Name   string            `json:"name"`
	Status string            `json:"status"`
	Labels map[string]string `json:"labels,omitempty"`
}

// NamespaceInfo represents simplified namespace information
type NamespaceInfo struct {
	Name   string            `json:"name"`
	Status string            `json:"status"`
	Labels map[string]string `json:"labels,omitempty"`
}

func (k *K8sClient) getPods(ctx context.Context, namespace string) ([]PodInfo, error) {
	if namespace == "" {
		namespace = "default"
	}

	pods, err := k.clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list pods: %w", err)
	}

	var podInfos []PodInfo
	for _, pod := range pods.Items {
		podInfos = append(podInfos, PodInfo{
			Name:      pod.Name,
			Namespace: pod.Namespace,
			Status:    string(pod.Status.Phase),
			PodIP:     pod.Status.PodIP,
			NodeName:  pod.Spec.NodeName,
			Labels:    pod.Labels,
		})
	}

	return podInfos, nil
}

func (k *K8sClient) getDeployments(ctx context.Context, namespace string) ([]DeploymentInfo, error) {
	if namespace == "" {
		namespace = "default"
	}

	deployments, err := k.clientset.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list deployments: %w", err)
	}

	var deploymentInfos []DeploymentInfo
	for _, deploy := range deployments.Items {
		replicas := int32(0)
		if deploy.Spec.Replicas != nil {
			replicas = *deploy.Spec.Replicas
		}
		deploymentInfos = append(deploymentInfos, DeploymentInfo{
			Name:              deploy.Name,
			Namespace:         deploy.Namespace,
			Replicas:          replicas,
			AvailableReplicas: deploy.Status.AvailableReplicas,
			Labels:            deploy.Labels,
		})
	}

	return deploymentInfos, nil
}

func (k *K8sClient) getServices(ctx context.Context, namespace string) ([]ServiceInfo, error) {
	if namespace == "" {
		namespace = "default"
	}

	services, err := k.clientset.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list services: %w", err)
	}

	var serviceInfos []ServiceInfo
	for _, svc := range services.Items {
		var ports []string
		for _, port := range svc.Spec.Ports {
			ports = append(ports, fmt.Sprintf("%s:%d/%s", port.Name, port.Port, port.Protocol))
		}

		serviceInfos = append(serviceInfos, ServiceInfo{
			Name:      svc.Name,
			Namespace: svc.Namespace,
			Type:      string(svc.Spec.Type),
			ClusterIP: svc.Spec.ClusterIP,
			Ports:     ports,
			Labels:    svc.Labels,
		})
	}

	return serviceInfos, nil
}

func (k *K8sClient) getNodes(ctx context.Context) ([]NodeInfo, error) {
	nodes, err := k.clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list nodes: %w", err)
	}

	var nodeInfos []NodeInfo
	for _, node := range nodes.Items {
		status := "Unknown"
		for _, condition := range node.Status.Conditions {
			if condition.Type == corev1.NodeReady {
				if condition.Status == corev1.ConditionTrue {
					status = "Ready"
				} else {
					status = "NotReady"
				}
				break
			}
		}

		nodeInfos = append(nodeInfos, NodeInfo{
			Name:   node.Name,
			Status: status,
			Labels: node.Labels,
		})
	}

	return nodeInfos, nil
}

func (k *K8sClient) getNamespaces(ctx context.Context) ([]NamespaceInfo, error) {
	namespaces, err := k.clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list namespaces: %w", err)
	}

	var namespaceInfos []NamespaceInfo
	for _, ns := range namespaces.Items {
		namespaceInfos = append(namespaceInfos, NamespaceInfo{
			Name:   ns.Name,
			Status: string(ns.Status.Phase),
			Labels: ns.Labels,
		})
	}

	return namespaceInfos, nil
}

func (k *K8sClient) describePod(ctx context.Context, namespace, podName string) (*corev1.Pod, error) {
	if namespace == "" {
		namespace = "default"
	}

	pod, err := k.clientset.CoreV1().Pods(namespace).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get pod: %w", err)
	}

	return pod, nil
}

func main() {
	// Create Kubernetes client
	k8sClient, err := NewK8sClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create Kubernetes client: %v\n", err)
		fmt.Fprintf(os.Stderr, "Note: Make sure you have a valid kubeconfig or are running in a Kubernetes cluster\n")
		// Continue anyway to allow MCP server to start
	}

	// Create MCP server
	s := server.NewMCPServer(
		"k8s-agent",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	// Add get-pods tool
	getPodsToolSchema := mcp.NewTool(
		"get-pods",
		mcp.WithDescription("Get a list of pods in a Kubernetes namespace. Returns JSON with pod details including name, status, IP, and node."),
		mcp.WithString("namespace",
			mcp.Description("The Kubernetes namespace to query (defaults to 'default' if not specified)"),
		),
	)

	s.AddTool(getPodsToolSchema, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if k8sClient == nil {
			return mcp.NewToolResultError("Kubernetes client not initialized"), nil
		}

		namespace := req.GetString("namespace", "default")

		pods, err := k8sClient.getPods(ctx, namespace)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error getting pods: %v", err)), nil
		}

		jsonData, err := json.MarshalIndent(pods, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error marshaling JSON: %v", err)), nil
		}

		return mcp.NewToolResultText(string(jsonData)), nil
	})

	// Add get-deployments tool
	getDeploymentsToolSchema := mcp.NewTool(
		"get-deployments",
		mcp.WithDescription("Get a list of deployments in a Kubernetes namespace. Returns JSON with deployment details including replica counts."),
		mcp.WithString("namespace",
			mcp.Description("The Kubernetes namespace to query (defaults to 'default' if not specified)"),
		),
	)

	s.AddTool(getDeploymentsToolSchema, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if k8sClient == nil {
			return mcp.NewToolResultError("Kubernetes client not initialized"), nil
		}

		namespace := req.GetString("namespace", "default")

		deployments, err := k8sClient.getDeployments(ctx, namespace)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error getting deployments: %v", err)), nil
		}

		jsonData, err := json.MarshalIndent(deployments, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error marshaling JSON: %v", err)), nil
		}

		return mcp.NewToolResultText(string(jsonData)), nil
	})

	// Add get-services tool
	getServicesToolSchema := mcp.NewTool(
		"get-services",
		mcp.WithDescription("Get a list of services in a Kubernetes namespace. Returns JSON with service details including type, cluster IP, and ports."),
		mcp.WithString("namespace",
			mcp.Description("The Kubernetes namespace to query (defaults to 'default' if not specified)"),
		),
	)

	s.AddTool(getServicesToolSchema, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if k8sClient == nil {
			return mcp.NewToolResultError("Kubernetes client not initialized"), nil
		}

		namespace := req.GetString("namespace", "default")

		services, err := k8sClient.getServices(ctx, namespace)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error getting services: %v", err)), nil
		}

		jsonData, err := json.MarshalIndent(services, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error marshaling JSON: %v", err)), nil
		}

		return mcp.NewToolResultText(string(jsonData)), nil
	})

	// Add get-nodes tool
	getNodesToolSchema := mcp.NewTool(
		"get-nodes",
		mcp.WithDescription("Get a list of nodes in the Kubernetes cluster. Returns JSON with node details including name, status, and labels."),
	)

	s.AddTool(getNodesToolSchema, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if k8sClient == nil {
			return mcp.NewToolResultError("Kubernetes client not initialized"), nil
		}

		nodes, err := k8sClient.getNodes(ctx)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error getting nodes: %v", err)), nil
		}

		jsonData, err := json.MarshalIndent(nodes, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error marshaling JSON: %v", err)), nil
		}

		return mcp.NewToolResultText(string(jsonData)), nil
	})

	// Add get-namespaces tool
	getNamespacesToolSchema := mcp.NewTool(
		"get-namespaces",
		mcp.WithDescription("Get a list of all namespaces in the Kubernetes cluster. Returns JSON with namespace details."),
	)

	s.AddTool(getNamespacesToolSchema, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if k8sClient == nil {
			return mcp.NewToolResultError("Kubernetes client not initialized"), nil
		}

		namespaces, err := k8sClient.getNamespaces(ctx)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error getting namespaces: %v", err)), nil
		}

		jsonData, err := json.MarshalIndent(namespaces, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error marshaling JSON: %v", err)), nil
		}

		return mcp.NewToolResultText(string(jsonData)), nil
	})

	// Add describe-pod tool
	describePodToolSchema := mcp.NewTool(
		"describe-pod",
		mcp.WithDescription("Get detailed information about a specific pod in JSON format. Returns complete pod specification and status."),
		mcp.WithString("namespace",
			mcp.Description("The Kubernetes namespace of the pod (defaults to 'default' if not specified)"),
		),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("The name of the pod to describe"),
		),
	)

	s.AddTool(describePodToolSchema, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if k8sClient == nil {
			return mcp.NewToolResultError("Kubernetes client not initialized"), nil
		}

		namespace := req.GetString("namespace", "default")
		podName, err := req.RequireString("name")
		if err != nil {
			return mcp.NewToolResultError("Pod name is required"), nil
		}

		pod, err := k8sClient.describePod(ctx, namespace, podName)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error describing pod: %v", err)), nil
		}

		jsonData, err := json.MarshalIndent(pod, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error marshaling JSON: %v", err)), nil
		}

		return mcp.NewToolResultText(string(jsonData)), nil
	})

	// Start the MCP server using stdio transport
	fmt.Fprintln(os.Stderr, "Starting k8s-agent MCP server...")
	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
