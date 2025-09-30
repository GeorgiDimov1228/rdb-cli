package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/config"
	"rdb-cli/pkg/mcp/executor"
	"rdb-cli/pkg/mcp/protocol"
	"rdb-cli/pkg/mcp/resources"
	"rdb-cli/pkg/mcp/tools"
)

// MCPServer implements an optimized MCP server with lazy loading
type MCPServer struct {
	config    *config.Config
	apiClient *api.Client

	// Component dependencies
	resourceLoader *resources.Loader
	executor       *executor.Executor

	// Communication
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
}

// NewMCPServer creates an optimized MCP server
func NewMCPServer(cfg *config.Config) (*MCPServer, error) {
	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	apiClient.Config = cfg

	// Initialize resource loader
	loader := resources.NewLoader(cfg)
	if err := loader.LoadMetadata(); err != nil {
		return nil, fmt.Errorf("failed to load metadata: %w", err)
	}

	// Initialize executor
	exec := executor.NewExecutor(apiClient)

	server := &MCPServer{
		config:         cfg,
		apiClient:      apiClient,
		resourceLoader: loader,
		executor:       exec,
		stdin:          os.Stdin,
		stdout:         os.Stdout,
		stderr:         os.Stderr,
	}

	return server, nil
}

// Run starts the improved MCP server
func (s *MCPServer) Run() error {
	scanner := bufio.NewScanner(s.stdin)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var msg protocol.Message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			s.sendError(nil, -32700, "Parse error", err.Error())
			continue
		}

		s.handleMessage(&msg)
	}

	return scanner.Err()
}

// handleMessage processes messages
func (s *MCPServer) handleMessage(msg *protocol.Message) {
	switch msg.Method {
	case "initialize":
		s.handleInitialize(msg)
	case "initialized":
		// Client confirmation - no response needed
	case "tools/list":
		s.handleToolsList(msg)
	case "tools/call":
		s.handleToolCall(msg)
	case "resources/list":
		s.handleResourcesList(msg)
	case "resources/read":
		s.handleResourceRead(msg)
	default:
		s.sendError(msg.ID, -32601, "Method not found", msg.Method)
	}
}

// handleInitialize responds to the initialize request
func (s *MCPServer) handleInitialize(msg *protocol.Message) {
	response := protocol.Message{
		Jsonrpc: "2.0",
		ID:      msg.ID,
		Result: map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]interface{}{
				"tools":     map[string]interface{}{},
				"resources": map[string]interface{}{},
			},
			"serverInfo": map[string]interface{}{
				"name":    "rdb-cli-mcp-improved",
				"version": "2.0.0",
			},
		},
	}

	s.sendMessage(&response)
}

// handleToolsList provides categorized tools
func (s *MCPServer) handleToolsList(msg *protocol.Message) {
	toolsList := []protocol.Tool{
		// Discovery Tools
		{
			Name:        "search_resources",
			Description: "Search for RDB resources by name, type, or module",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.Property{
					"query": {
						Type:        "string",
						Description: "Search query (e.g., 'vm', 'database', 'network')",
					},
					"module": {
						Type:        "string",
						Description: "Filter by module (common, host, sell)",
						Enum:        []string{"common", "host", "sell", "all"},
					},
					"operation": {
						Type:        "string",
						Description: "Filter by available operation",
						Enum:        []string{"create", "update", "delete", "list", "view"},
					},
				},
			},
			Annotations: &protocol.Annotations{
				ReadOnly: true,
				Category: "discovery",
			},
		},

		{
			Name:        "get_resource_schema",
			Description: "Get the schema/fields for a resource type",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.Property{
					"resource": {
						Type:        "string",
						Description: "Resource name to get schema for",
					},
					"operation": {
						Type:        "string",
						Description: "Operation type (create, update, view)",
						Enum:        []string{"create", "update", "view"},
					},
				},
				Required: []string{"resource"},
			},
			Annotations: &protocol.Annotations{
				ReadOnly: true,
				Category: "discovery",
			},
		},

		{
			Name:        "explain_resource",
			Description: "Get natural language explanation of what a resource does and how to use it",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.Property{
					"resource": {
						Type:        "string",
						Description: "Resource name to explain",
					},
					"detail_level": {
						Type:        "string",
						Description: "Level of detail",
						Enum:        []string{"basic", "detailed", "examples"},
					},
				},
				Required: []string{"resource"},
			},
			Annotations: &protocol.Annotations{
				ReadOnly: true,
				Category: "discovery",
			},
		},

		// Operations Tools
		{
			Name:        "resource_operation",
			Description: "Perform any operation on any RDB resource",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.Property{
					"resource": {
						Type:        "string",
						Description: "Resource name (e.g., 'client_vms', 'databases')",
					},
					"operation": {
						Type:        "string",
						Description: "Operation to perform",
						Enum:        []string{"list", "create", "view", "update", "delete"},
					},
					"id": {
						Type:        "string",
						Description: "Resource ID (required for view, update, delete)",
					},
					"filters": {
						Type:        "object",
						Description: "Filters for list operation",
					},
					"data": {
						Type:        "object",
						Description: "Data for create/update operations",
					},
				},
				Required: []string{"resource", "operation"},
			},
			Annotations: &protocol.Annotations{
				Category: "operations",
			},
		},

		{
			Name:        "batch_operation",
			Description: "Perform operations on multiple resources at once",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.Property{
					"operations": {
						Type:        "array",
						Description: "Array of operations to perform",
					},
				},
				Required: []string{"operations"},
			},
			Annotations: &protocol.Annotations{
				Category:   "operations",
				CostImpact: "medium",
			},
		},

		{
			Name:        "validate_operation",
			Description: "Validate an operation before executing (dry-run)",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.Property{
					"resource": {
						Type:        "string",
						Description: "Resource name",
					},
					"operation": {
						Type:        "string",
						Description: "Operation to validate",
						Enum:        []string{"create", "update", "delete"},
					},
					"data": {
						Type:        "object",
						Description: "Data to validate",
					},
				},
				Required: []string{"resource", "operation"},
			},
			Annotations: &protocol.Annotations{
				ReadOnly: true,
				Category: "operations",
			},
		},

		// Shortcuts Tools
		{
			Name:        "vm_operations",
			Description: "Quick access to VM operations (list, create, start, stop, delete)",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.Property{
					"action": {
						Type: "string",
						Enum: []string{"list", "create", "start", "stop", "restart", "delete"},
					},
					"id": {
						Type:        "string",
						Description: "VM ID for actions",
					},
					"hostname": {
						Type:        "string",
						Description: "Hostname for create or filter",
					},
					"filters": {
						Type:        "object",
						Description: "Additional filters",
					},
				},
				Required: []string{"action"},
			},
			Annotations: &protocol.Annotations{
				Category:   "shortcuts",
				CostImpact: "high",
			},
		},

		// Insights Tools
		{
			Name:        "resource_relationships",
			Description: "Discover dependencies and relationships between resources",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.Property{
					"resource": {
						Type:        "string",
						Description: "Resource name or ID",
					},
					"id": {
						Type:        "string",
						Description: "Resource ID to analyze",
					},
					"direction": {
						Type:        "string",
						Description: "Relationship direction",
						Enum:        []string{"depends_on", "required_by", "both"},
					},
				},
				Required: []string{"resource"},
			},
			Annotations: &protocol.Annotations{
				ReadOnly: true,
				Category: "insights",
			},
		},

		{
			Name:        "resource_health",
			Description: "Check health status and operational metrics of resources",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.Property{
					"resource": {
						Type:        "string",
						Description: "Resource type",
					},
					"id": {
						Type:        "string",
						Description: "Resource ID (optional for all resources)",
					},
					"metrics": {
						Type:        "array",
						Description: "Specific metrics to check",
					},
				},
				Required: []string{"resource"},
			},
			Annotations: &protocol.Annotations{
				ReadOnly: true,
				Category: "insights",
			},
		},

		{
			Name:        "workflow_automation",
			Description: "Execute predefined multi-step workflows",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.Property{
					"workflow": {
						Type:        "string",
						Description: "Workflow name",
						Enum:        []string{"deploy_stack", "cleanup_resources", "backup_all", "migrate_vm"},
					},
					"parameters": {
						Type:        "object",
						Description: "Workflow-specific parameters",
					},
					"dry_run": {
						Type:        "boolean",
						Description: "Preview without executing",
					},
				},
				Required: []string{"workflow"},
			},
			Annotations: &protocol.Annotations{
				Category:             "shortcuts",
				RequiresConfirmation: true,
				CostImpact:           "high",
			},
		},
	}

	response := protocol.Message{
		Jsonrpc: "2.0",
		ID:      msg.ID,
		Result: map[string]interface{}{
			"tools": toolsList,
		},
	}

	s.sendMessage(&response)
}

// handleToolCall handles tool execution with lazy loading
func (s *MCPServer) handleToolCall(msg *protocol.Message) {
	params, _ := msg.Params.(map[string]interface{})
	toolName, _ := params["name"].(string)
	arguments := params["arguments"]

	var result string
	var err error

	metadata := s.resourceLoader.GetAllMetadata()

	switch toolName {
	case "search_resources":
		result, err = tools.SearchResources(metadata, arguments)
	case "resource_operation":
		result, err = tools.ResourceOperation(s.resourceLoader, s.executor, arguments)
	case "batch_operation":
		result, err = tools.BatchOperation(s.resourceLoader, s.executor, arguments)
	case "get_resource_schema":
		result, err = tools.GetResourceSchema(s.resourceLoader, arguments)
	case "vm_operations":
		result, err = tools.VMOperations(s.resourceLoader, s.executor, arguments)
	case "explain_resource":
		result, err = tools.ExplainResource(s.resourceLoader, metadata, arguments)
	case "validate_operation":
		result, err = tools.ValidateOperation(s.resourceLoader, arguments)
	case "resource_relationships":
		result, err = tools.ResourceRelationships(s.resourceLoader, metadata, arguments)
	case "resource_health":
		result, err = tools.ResourceHealth(s.resourceLoader, arguments)
	case "workflow_automation":
		result, err = tools.WorkflowAutomation(arguments)
	default:
		err = fmt.Errorf("unknown tool: %s", toolName)
	}

	if err != nil {
		s.sendError(msg.ID, -32603, "Tool execution error", err.Error())
		return
	}

	response := protocol.Message{
		Jsonrpc: "2.0",
		ID:      msg.ID,
		Result: map[string]interface{}{
			"content": []map[string]interface{}{
				{
					"type": "text",
					"text": result,
				},
			},
		},
	}

	s.sendMessage(&response)
}

// handleResourcesList returns available resources
func (s *MCPServer) handleResourcesList(msg *protocol.Message) {
	resourcesList := []protocol.Resource{}
	metadata := s.resourceLoader.GetAllMetadata()

	// Add form definition resources
	for resourceName, meta := range metadata {
		resourcesList = append(resourcesList, protocol.Resource{
			URI:         fmt.Sprintf("rdb://forms/%s", resourceName),
			Name:        fmt.Sprintf("%s Form Definition", meta.Title),
			Description: fmt.Sprintf("JSON form definition for %s", meta.Title),
			MimeType:    "application/json",
		})
	}

	// Add API documentation resource
	resourcesList = append(resourcesList, protocol.Resource{
		URI:         "rdb://docs/api",
		Name:        "API Documentation",
		Description: "Complete API documentation for all RDB resources",
		MimeType:    "text/markdown",
	})

	response := protocol.Message{
		Jsonrpc: "2.0",
		ID:      msg.ID,
		Result: map[string]interface{}{
			"resources": resourcesList,
		},
	}

	s.sendMessage(&response)
}

// handleResourceRead reads a specific resource
func (s *MCPServer) handleResourceRead(msg *protocol.Message) {
	params, ok := msg.Params.(map[string]interface{})
	if !ok {
		s.sendError(msg.ID, -32602, "Invalid params", "Params must be an object")
		return
	}

	uri, ok := params["uri"].(string)
	if !ok {
		s.sendError(msg.ID, -32602, "Invalid params", "Resource URI is required")
		return
	}

	content, err := s.readResource(uri)
	if err != nil {
		s.sendError(msg.ID, -32603, "Resource read error", err.Error())
		return
	}

	response := protocol.Message{
		Jsonrpc: "2.0",
		ID:      msg.ID,
		Result: map[string]interface{}{
			"contents": []map[string]interface{}{
				{
					"uri":      uri,
					"mimeType": "application/json",
					"text":     content,
				},
			},
		},
	}

	s.sendMessage(&response)
}

// readResource reads resource content
func (s *MCPServer) readResource(uri string) (string, error) {
	if strings.HasPrefix(uri, "rdb://forms/") {
		resourceName := strings.TrimPrefix(uri, "rdb://forms/")
		formDef, err := s.resourceLoader.LoadForm(resourceName)
		if err != nil {
			return "", err
		}
		result, _ := json.MarshalIndent(formDef, "", "  ")
		return string(result), nil
	}

	if uri == "rdb://docs/api" {
		return s.generateAPIDocumentation(), nil
	}

	return "", fmt.Errorf("unknown resource URI: %s", uri)
}

// generateAPIDocumentation generates API documentation
func (s *MCPServer) generateAPIDocumentation() string {
	doc := "# RDB CLI API Documentation\n\n"
	doc += "## Available Resources\n\n"

	metadata := s.resourceLoader.GetAllMetadata()
	for name, meta := range metadata {
		doc += fmt.Sprintf("### %s\n", meta.Title)
		doc += fmt.Sprintf("- Resource: `%s`\n", name)
		doc += fmt.Sprintf("- Module: `%s`\n", meta.Module)
		doc += fmt.Sprintf("- Operations: %v\n", meta.Operations)
		doc += fmt.Sprintf("- Fields: %d\n\n", meta.FieldCount)
	}

	return doc
}

// Communication methods
func (s *MCPServer) sendMessage(msg *protocol.Message) {
	data, _ := json.Marshal(msg)
	fmt.Fprintln(s.stdout, string(data))
}

func (s *MCPServer) sendError(id interface{}, code int, message string, data interface{}) {
	msg := protocol.Message{
		Jsonrpc: "2.0",
		ID:      id,
		Error: &protocol.Error{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}
	s.sendMessage(&msg)
}
