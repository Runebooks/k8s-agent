# k8s-agent

A Kubernetes MCP (Model Context Protocol) agent that provides JSON responses for Kubernetes queries in natural language.

## Overview

The k8s-agent is an MCP server that enables large language models (LLMs) like Claude to interact with Kubernetes clusters through a standardized protocol. It exposes Kubernetes operations as tools that can be invoked by AI assistants to query and retrieve information about your cluster resources.

## Features

- **JSON Responses**: All responses are returned in well-structured JSON format
- **Natural Language Queries**: Works seamlessly with AI assistants that understand natural language
- **Multiple Tools**: Provides various tools for querying different Kubernetes resources:
  - `get-pods`: List pods in a namespace
  - `get-deployments`: List deployments in a namespace
  - `get-services`: List services in a namespace
  - `get-nodes`: List cluster nodes
  - `get-namespaces`: List all namespaces
  - `describe-pod`: Get detailed information about a specific pod

## Prerequisites

- Go 1.21 or later
- Access to a Kubernetes cluster
- Valid kubeconfig file (typically located at `~/.kube/config`)
- Alternatively, can run inside a Kubernetes cluster with appropriate RBAC permissions

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/Runebooks/k8s-agent.git
cd k8s-agent

# Build the binary
go build -o k8s-agent

# Optionally, install to your PATH
sudo mv k8s-agent /usr/local/bin/
```

### Using Go Install

```bash
go install github.com/Runebooks/k8s-agent@latest
```

## Configuration

The agent uses the following methods to authenticate with Kubernetes (in order of precedence):

1. **In-cluster configuration**: When running inside a Kubernetes pod
2. **Kubeconfig file**: 
   - Default location: `~/.kube/config`
   - Custom location: Set the `KUBECONFIG` environment variable

### Example kubeconfig setup

```bash
# Use default kubeconfig
./k8s-agent

# Use custom kubeconfig location
export KUBECONFIG=/path/to/your/kubeconfig
./k8s-agent
```

## Usage

### Running the MCP Server

The k8s-agent runs as an MCP server using stdio transport:

```bash
./k8s-agent
```

The server will log startup information to stderr and communicate via stdin/stdout using the MCP protocol.

### Integrating with AI Assistants

#### Claude Desktop

Add the following to your Claude Desktop configuration file:

**macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
**Windows**: `%APPDATA%\Claude\claude_desktop_config.json`
**Linux**: `~/.config/Claude/claude_desktop_config.json`

```json
{
  "mcpServers": {
    "k8s-agent": {
      "command": "/path/to/k8s-agent"
    }
  }
}
```

#### Other MCP Clients

The k8s-agent implements the standard MCP protocol and can be used with any MCP-compatible client.

## Available Tools

### get-pods

Get a list of pods in a Kubernetes namespace.

**Parameters:**
- `namespace` (optional): The Kubernetes namespace to query (defaults to 'default')

**Example queries:**
- "Show me all pods in the default namespace"
- "List pods in the kube-system namespace"
- "What pods are running?"

**JSON Response:**
```json
[
  {
    "name": "nginx-pod",
    "namespace": "default",
    "status": "Running",
    "podIP": "10.244.0.5",
    "nodeName": "node-1",
    "labels": {
      "app": "nginx"
    }
  }
]
```

### get-deployments

Get a list of deployments in a Kubernetes namespace.

**Parameters:**
- `namespace` (optional): The Kubernetes namespace to query (defaults to 'default')

**Example queries:**
- "Show me all deployments"
- "List deployments in the production namespace"

**JSON Response:**
```json
[
  {
    "name": "nginx-deployment",
    "namespace": "default",
    "replicas": 3,
    "availableReplicas": 3,
    "labels": {
      "app": "nginx"
    }
  }
]
```

### get-services

Get a list of services in a Kubernetes namespace.

**Parameters:**
- `namespace` (optional): The Kubernetes namespace to query (defaults to 'default')

**Example queries:**
- "Show me all services"
- "List services in the default namespace"

**JSON Response:**
```json
[
  {
    "name": "nginx-service",
    "namespace": "default",
    "type": "ClusterIP",
    "clusterIP": "10.96.0.1",
    "ports": [
      "http:80/TCP"
    ],
    "labels": {
      "app": "nginx"
    }
  }
]
```

### get-nodes

Get a list of nodes in the Kubernetes cluster.

**Example queries:**
- "Show me all nodes in the cluster"
- "List cluster nodes"
- "What nodes are available?"

**JSON Response:**
```json
[
  {
    "name": "node-1",
    "status": "Ready",
    "labels": {
      "kubernetes.io/hostname": "node-1"
    }
  }
]
```

### get-namespaces

Get a list of all namespaces in the Kubernetes cluster.

**Example queries:**
- "Show me all namespaces"
- "List namespaces in the cluster"

**JSON Response:**
```json
[
  {
    "name": "default",
    "status": "Active",
    "labels": {}
  }
]
```

### describe-pod

Get detailed information about a specific pod.

**Parameters:**
- `namespace` (optional): The Kubernetes namespace of the pod (defaults to 'default')
- `name` (required): The name of the pod to describe

**Example queries:**
- "Describe the nginx-pod in the default namespace"
- "Show me details about the api-server pod in kube-system"

**JSON Response:**
Returns the complete pod specification and status in JSON format.

## Development

### Project Structure

```
k8s-agent/
├── main.go           # Main MCP server implementation
├── go.mod            # Go module dependencies
├── go.sum            # Go module checksums
├── README.md         # This file
└── LICENSE           # Apache 2.0 license
```

### Building from Source

```bash
# Clone and build
git clone https://github.com/Runebooks/k8s-agent.git
cd k8s-agent
go mod download
go build -o k8s-agent

# Run tests (if available)
go test ./...
```

### Dependencies

- [mark3labs/mcp-go](https://github.com/mark3labs/mcp-go): Go implementation of the Model Context Protocol
- [kubernetes/client-go](https://github.com/kubernetes/client-go): Official Kubernetes client library for Go

## Security Considerations

- The k8s-agent requires read access to your Kubernetes cluster
- Ensure your kubeconfig file has appropriate permissions (e.g., `chmod 600 ~/.kube/config`)
- When running in-cluster, ensure the service account has the necessary RBAC permissions
- Consider using namespace-scoped service accounts to limit access

### Example RBAC Configuration

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: k8s-agent
  namespace: default
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: k8s-agent-reader
rules:
- apiGroups: [""]
  resources: ["pods", "services", "nodes", "namespaces"]
  verbs: ["get", "list"]
- apiGroups: ["apps"]
  resources: ["deployments"]
  verbs: ["get", "list"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: k8s-agent-reader-binding
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: k8s-agent-reader
subjects:
- kind: ServiceAccount
  name: k8s-agent
  namespace: default
```

## Troubleshooting

### Connection Issues

If you encounter connection errors:

1. Verify your kubeconfig is valid:
   ```bash
   kubectl cluster-info
   ```

2. Check your kubeconfig path:
   ```bash
   echo $KUBECONFIG
   ```

3. Test cluster connectivity:
   ```bash
   kubectl get nodes
   ```

### Permission Issues

If you get permission errors:

1. Check your current context and user:
   ```bash
   kubectl config current-context
   kubectl auth can-i get pods --all-namespaces
   ```

2. Ensure your service account (if running in-cluster) has the necessary RBAC permissions

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.

## About MCP

The Model Context Protocol (MCP) is a standardized framework for connecting AI assistants with external tools and data sources. Learn more at [modelcontextprotocol.io](https://modelcontextprotocol.io/).
