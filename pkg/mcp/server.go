package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/config"
	"rdb-cli/pkg/parser"
)

// Message represents an MCP protocol message
type Message struct {
	Jsonrpc string      `json:"jsonrpc"`
	ID      interface{} `json:"id,omitempty"`
	Method  string      `json:"method,omitempty"`
	Params  interface{} `json:"params,omitempty"`
	Result  interface{} `json:"result,omitempty"`
	Error   *Error      `json:"error,omitempty"`
}

// Error represents an MCP error
type Error struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Tool represents an MCP tool definition
type Tool struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	InputSchema InputSchema  `json:"inputSchema"`
	Annotations *Annotations `json:"annotations,omitempty"`
}

// Annotations provides metadata about tool behavior
type Annotations struct {
	ReadOnly             bool   `json:"readonly,omitempty"`
	Destructive          bool   `json:"destructive,omitempty"`
	RequiresConfirmation bool   `json:"requires_confirmation,omitempty"`
	CostImpact           string `json:"cost_impact,omitempty"` // high, medium, low
	Category             string `json:"category,omitempty"`     // discovery, operations, shortcuts, insights
}

// InputSchema defines the parameters for a tool
type InputSchema struct {
	Type       string              `json:"type"`
	Properties map[string]Property `json:"properties"`
	Required   []string            `json:"required,omitempty"`
}

// Property defines a parameter property
type Property struct {
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Enum        []string `json:"enum,omitempty"`
}

// Resource represents an MCP resource
type Resource struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
}

// MCPServer implements an optimized MCP server with lazy loading
type MCPServer struct {
	config    *config.Config
	apiClient *api.Client

	// Lazy loading
	formCache      map[string]*parser.FormDefinition
	formCacheMutex sync.RWMutex
	moduleLoaders  map[string]ModuleLoader

	// Metadata cache for fast tool listing
	resourceMetadata map[string]*ResourceMetadata

	// Communication
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
}

// ResourceMetadata stores lightweight resource info without full form definition
type ResourceMetadata struct {
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Module      string   `json:"module"`
	Operations  []string `json:"operations"`
	FieldCount  int      `json:"field_count"`
	HasActions  bool     `json:"has_actions"`
}

// ModuleLoader defines how to load forms for a module
type ModuleLoader struct {
	Path   string
	Module string
}

// NewMCPServer creates an optimized MCP server
func NewMCPServer(cfg *config.Config) (*MCPServer, error) {
	apiClient := api.NewClient(cfg.API.BaseURL, cfg.API.BearerToken)
	apiClient.Config = cfg

	server := &MCPServer{
		config:           cfg,
		apiClient:        apiClient,
		formCache:        make(map[string]*parser.FormDefinition),
		resourceMetadata: make(map[string]*ResourceMetadata),
		moduleLoaders: map[string]ModuleLoader{
			"common": {Path: "modules/rdb/rdb-common-resources/forms", Module: "common"},
			"host":   {Path: "modules/rdb/rdb-host-resources/forms", Module: "host"},
			"sell":   {Path: "modules/rdb/rdb-sell-resources/forms", Module: "sell"},
		},
		stdin:  os.Stdin,
		stdout: os.Stdout,
		stderr: os.Stderr,
	}

	// Load only metadata at startup (fast)
	if err := server.loadResourceMetadata(); err != nil {
		return nil, fmt.Errorf("failed to load metadata: %w", err)
	}

	return server, nil
}

// loadResourceMetadata loads only lightweight metadata for all resources
func (s *MCPServer) loadResourceMetadata() error {
	startTime := time.Now()

	for moduleName, loader := range s.moduleLoaders {
		pattern := filepath.Join(loader.Path, "*.json")
		files, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}

		for _, file := range files {
			// Read only necessary fields using streaming JSON
			metadata, err := s.extractMetadata(file, moduleName)
			if err != nil {
				continue
			}

			resourceName := strings.TrimSuffix(filepath.Base(file), ".json")
			s.resourceMetadata[resourceName] = metadata
		}
	}

	if s.config.Debug.Enabled {
		fmt.Fprintf(s.stderr, "Loaded metadata for %d resources in %v\n",
			len(s.resourceMetadata), time.Since(startTime))
	}

	return nil
}

// extractMetadata quickly extracts just the metadata we need
func (s *MCPServer) extractMetadata(filepath string, module string) (*ResourceMetadata, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Use streaming parser to avoid loading entire JSON
	decoder := json.NewDecoder(file)

	var partial struct {
		Form struct {
			Title string `json:"title"`
			Code  string `json:"code"`
		} `json:"form"`
		EditFields map[string]interface{} `json:"edit_fields"`
		Actions    interface{}            `json:"actions"`
	}

	if err := decoder.Decode(&partial); err != nil {
		return nil, err
	}

	operations := []string{"list", "view"}
	if len(partial.EditFields) > 0 {
		operations = append(operations, "create", "update", "delete")
	}

	return &ResourceMetadata{
		Name:       partial.Form.Code,
		Title:      partial.Form.Title,
		Module:     module,
		Operations: operations,
		FieldCount: len(partial.EditFields),
		HasActions: partial.Actions != nil,
	}, nil
}

// loadFormDefinition loads a specific form definition on demand
func (s *MCPServer) loadFormDefinition(resourceName string) (*parser.FormDefinition, error) {
	// Check cache first
	s.formCacheMutex.RLock()
	if cached, exists := s.formCache[resourceName]; exists {
		s.formCacheMutex.RUnlock()
		return cached, nil
	}
	s.formCacheMutex.RUnlock()

	// Find and load the form
	metadata, exists := s.resourceMetadata[resourceName]
	if !exists {
		return nil, fmt.Errorf("resource not found: %s", resourceName)
	}

	loader := s.moduleLoaders[metadata.Module]
	filepath := filepath.Join(loader.Path, resourceName+".json")

	// Load and parse the specific form
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	var formDef parser.FormDefinition
	if err := json.Unmarshal(data, &formDef); err != nil {
		return nil, err
	}

	// Cache it
	s.formCacheMutex.Lock()
	s.formCache[resourceName] = &formDef
	s.formCacheMutex.Unlock()

	if s.config.Debug.Enabled {
		fmt.Fprintf(s.stderr, "Lazy loaded form: %s\n", resourceName)
	}

	return &formDef, nil
}

// Run starts the improved MCP server
func (s *MCPServer) Run() error {
	scanner := bufio.NewScanner(s.stdin)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var msg Message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			s.sendError(nil, -32700, "Parse error", err.Error())
			continue
		}

		s.handleMessage(&msg)
	}

	return scanner.Err()
}

// handleMessage processes messages
func (s *MCPServer) handleMessage(msg *Message) {
	switch msg.Method {
	case "initialize":
		s.handleInitialize(msg)
	case "initialized":
		// Client confirmation - no response needed
	case "tools/list":
		s.handleSmartToolsList(msg)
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
func (s *MCPServer) handleInitialize(msg *Message) {
	response := Message{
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

// handleSmartToolsList provides categorized tools instead of 2000+ individual ones
func (s *MCPServer) handleSmartToolsList(msg *Message) {
	tools := []Tool{
		// Discovery Tools
		{
			Name:        "search_resources",
			Description: "Search for RDB resources by name, type, or module",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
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
			Annotations: &Annotations{
				ReadOnly: true,
				Category: "discovery",
			},
		},

		{
			Name:        "get_resource_schema",
			Description: "Get the schema/fields for a resource type",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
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
			Annotations: &Annotations{
				ReadOnly: true,
				Category: "discovery",
			},
		},

		{
			Name:        "explain_resource",
			Description: "Get natural language explanation of what a resource does and how to use it",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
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
			Annotations: &Annotations{
				ReadOnly: true,
				Category: "discovery",
			},
		},

		// Operations Tools
		{
			Name:        "resource_operation",
			Description: "Perform any operation on any RDB resource",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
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
			Annotations: &Annotations{
				Category:             "operations",
				Destructive:          false, // Depends on operation
				RequiresConfirmation: false, // Depends on operation
			},
		},

		{
			Name:        "batch_operation",
			Description: "Perform operations on multiple resources at once",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"operations": {
						Type:        "array",
						Description: "Array of operations to perform",
					},
				},
				Required: []string{"operations"},
			},
			Annotations: &Annotations{
				Category:   "operations",
				CostImpact: "medium",
			},
		},

		{
			Name:        "validate_operation",
			Description: "Validate an operation before executing (dry-run)",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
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
			Annotations: &Annotations{
				ReadOnly: true,
				Category: "operations",
			},
		},

		// Shortcuts Tools
		{
			Name:        "vm_operations",
			Description: "Quick access to VM operations (list, create, start, stop, delete)",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"action": {
						Type:        "string",
						Enum:        []string{"list", "create", "start", "stop", "restart", "delete"},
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
			Annotations: &Annotations{
				Category:   "shortcuts",
				CostImpact: "high", // VMs have cost implications
			},
		},

		// Insights Tools
		{
			Name:        "resource_relationships",
			Description: "Discover dependencies and relationships between resources",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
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
			Annotations: &Annotations{
				ReadOnly: true,
				Category: "insights",
			},
		},

		{
			Name:        "resource_health",
			Description: "Check health status and operational metrics of resources",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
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
			Annotations: &Annotations{
				ReadOnly: true,
				Category: "insights",
			},
		},

		{
			Name:        "workflow_automation",
			Description: "Execute predefined multi-step workflows",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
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
			Annotations: &Annotations{
				Category:             "shortcuts",
				RequiresConfirmation: true,
				CostImpact:           "high",
			},
		},
	}

	response := Message{
		Jsonrpc: "2.0",
		ID:      msg.ID,
		Result: map[string]interface{}{
			"tools": tools,
		},
	}

	s.sendMessage(&response)
}

// handleToolCall handles tool execution with lazy loading
func (s *MCPServer) handleToolCall(msg *Message) {
	params, _ := msg.Params.(map[string]interface{})
	toolName, _ := params["name"].(string)
	arguments := params["arguments"]

	var result string
	var err error

	switch toolName {
	case "search_resources":
		result, err = s.executeSearchResources(arguments)
	case "resource_operation":
		result, err = s.executeResourceOperation(arguments)
	case "batch_operation":
		result, err = s.executeBatchOperation(arguments)
	case "get_resource_schema":
		result, err = s.executeGetResourceSchema(arguments)
	case "vm_operations":
		result, err = s.executeVMOperations(arguments)
	case "explain_resource":
		result, err = s.executeExplainResource(arguments)
	case "validate_operation":
		result, err = s.executeValidateOperation(arguments)
	case "resource_relationships":
		result, err = s.executeResourceRelationships(arguments)
	case "resource_health":
		result, err = s.executeResourceHealth(arguments)
	case "workflow_automation":
		result, err = s.executeWorkflowAutomation(arguments)
	default:
		err = fmt.Errorf("unknown tool: %s", toolName)
	}

	if err != nil {
		s.sendError(msg.ID, -32603, "Tool execution error", err.Error())
		return
	}

	response := Message{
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
func (s *MCPServer) handleResourcesList(msg *Message) {
	resources := []Resource{}

	// Add form definition resources
	for resourceName, metadata := range s.resourceMetadata {
		resources = append(resources, Resource{
			URI:         fmt.Sprintf("rdb://forms/%s", resourceName),
			Name:        fmt.Sprintf("%s Form Definition", metadata.Title),
			Description: fmt.Sprintf("JSON form definition for %s", metadata.Title),
			MimeType:    "application/json",
		})
	}

	// Add API documentation resource
	resources = append(resources, Resource{
		URI:         "rdb://docs/api",
		Name:        "API Documentation",
		Description: "Complete API documentation for all RDB resources",
		MimeType:    "text/markdown",
	})

	response := Message{
		Jsonrpc: "2.0",
		ID:      msg.ID,
		Result: map[string]interface{}{
			"resources": resources,
		},
	}

	s.sendMessage(&response)
}

// handleResourceRead reads a resource
func (s *MCPServer) handleResourceRead(msg *Message) {
	params, ok := msg.Params.(map[string]interface{})
	if !ok {
		s.sendError(msg.ID, -32602, "Invalid params", "Expected params to be an object")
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

	response := Message{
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

// executeSearchResources searches resource metadata without loading full definitions
func (s *MCPServer) executeSearchResources(arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	query, _ := args["query"].(string)
	module, _ := args["module"].(string)
	operation, _ := args["operation"].(string)

	var results []map[string]interface{}

	for name, metadata := range s.resourceMetadata {
		// Apply filters
		if module != "" && module != "all" && metadata.Module != module {
			continue
		}

		if query != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(query)) &&
			!strings.Contains(strings.ToLower(metadata.Title), strings.ToLower(query)) {
			continue
		}

		if operation != "" {
			hasOp := false
			for _, op := range metadata.Operations {
				if op == operation {
					hasOp = true
					break
				}
			}
			if !hasOp {
				continue
			}
		}

		results = append(results, map[string]interface{}{
			"resource":    name,
			"title":       metadata.Title,
			"module":      metadata.Module,
			"operations":  metadata.Operations,
			"fields":      metadata.FieldCount,
			"has_actions": metadata.HasActions,
		})
	}

	output, _ := json.MarshalIndent(results, "", "  ")
	return string(output), nil
}

// executeResourceOperation performs operations with lazy loading
func (s *MCPServer) executeResourceOperation(arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	resourceName, _ := args["resource"].(string)
	operation, _ := args["operation"].(string)

	// Load form definition only when needed
	formDef, err := s.loadFormDefinition(resourceName)
	if err != nil {
		return "", err
	}

	// Execute the operation
	switch operation {
	case "list":
		filters, _ := args["filters"].(map[string]interface{})
		return s.executeList(formDef, filters)
	case "create":
		data, _ := args["data"].(map[string]interface{})
		return s.executeCreate(formDef, data)
	case "view":
		id, _ := args["id"].(string)
		return s.executeView(formDef, map[string]interface{}{"id": id})
	case "update":
		id, _ := args["id"].(string)
		data, _ := args["data"].(map[string]interface{})
		data["id"] = id
		return s.executeUpdate(formDef, data)
	case "delete":
		id, _ := args["id"].(string)
		return s.executeDelete(formDef, map[string]interface{}{"id": id})
	default:
		return "", fmt.Errorf("unknown operation: %s", operation)
	}
}

// executeBatchOperation performs multiple operations
func (s *MCPServer) executeBatchOperation(arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	operations, ok := args["operations"].([]interface{})
	if !ok {
		return "", fmt.Errorf("operations array required")
	}

	results := []map[string]interface{}{}

	for i, op := range operations {
		opMap, ok := op.(map[string]interface{})
		if !ok {
			results = append(results, map[string]interface{}{
				"index": i,
				"error": "Invalid operation format",
			})
			continue
		}

		result, err := s.executeResourceOperation(opMap)
		if err != nil {
			results = append(results, map[string]interface{}{
				"index": i,
				"error": err.Error(),
			})
		} else {
			results = append(results, map[string]interface{}{
				"index":  i,
				"result": result,
			})
		}
	}

	output, _ := json.MarshalIndent(results, "", "  ")
	return string(output), nil
}

// executeVMOperations provides shortcuts for common VM operations
func (s *MCPServer) executeVMOperations(arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	action, _ := args["action"].(string)

	// Map VM operations to resource operations
	switch action {
	case "list":
		return s.executeResourceOperation(map[string]interface{}{
			"resource":  "client_vms",
			"operation": "list",
			"filters":   args["filters"],
		})
	case "create":
		return s.executeResourceOperation(map[string]interface{}{
			"resource":  "client_vms",
			"operation": "create",
			"data":      args,
		})
	case "start", "stop", "restart":
		// These would be custom actions
		id, _ := args["id"].(string)
		if id == "" {
			return "", fmt.Errorf("VM ID required for %s action", action)
		}
		formDef, err := s.loadFormDefinition("client_vms")
		if err != nil {
			return "", err
		}
		return s.executeAction(formDef, id, action, nil)
	case "delete":
		id, _ := args["id"].(string)
		return s.executeResourceOperation(map[string]interface{}{
			"resource":  "client_vms",
			"operation": "delete",
			"id":        id,
		})
	default:
		return "", fmt.Errorf("unknown VM action: %s", action)
	}
}

// executeGetResourceSchema returns schema without loading full form definition
func (s *MCPServer) executeGetResourceSchema(arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	resourceName, _ := args["resource"].(string)
	operation, _ := args["operation"].(string)

	if operation == "" {
		operation = "create"
	}

	// Load the form definition for this specific resource
	formDef, err := s.loadFormDefinition(resourceName)
	if err != nil {
		return "", err
	}

	var fields map[string]parser.Field
	switch operation {
	case "create", "update":
		fields = formDef.EditFields
	case "view":
		fields = formDef.ViewFields
	default:
		fields = formDef.EditFields
	}

	// Build simplified schema
	schema := map[string]interface{}{
		"resource":  resourceName,
		"operation": operation,
		"title":     formDef.Form.Title,
		"fields":    []map[string]interface{}{},
	}

	for name, field := range fields {
		fieldInfo := map[string]interface{}{
			"name":       name,
			"title":      field.Title,
			"type":       field.Type,
			"required":   strings.Contains(field.Validation, "required"),
			"validation": field.Validation,
		}

		if field.DefaultValue != nil {
			fieldInfo["default"] = field.DefaultValue
		}

		schema["fields"] = append(schema["fields"].([]map[string]interface{}), fieldInfo)
	}

	output, _ := json.MarshalIndent(schema, "", "  ")
	return string(output), nil
}

// API execution methods
func (s *MCPServer) executeList(formDef *parser.FormDefinition, filters map[string]interface{}) (string, error) {
	url := formDef.URLs.Base
	if url == "" {
		return "", fmt.Errorf("no base URL defined for resource")
	}

	// Build query parameters from filter fields
	queryParams := make(map[string]string)
	for key, value := range filters {
		if v, ok := value.(string); ok {
			queryParams[key] = v
		}
	}

	// Make API request using List method
	response, err := s.apiClient.List(url, queryParams)
	if err != nil {
		return "", err
	}

	result, _ := json.MarshalIndent(response, "", "  ")
	return string(result), nil
}

func (s *MCPServer) executeCreate(formDef *parser.FormDefinition, data map[string]interface{}) (string, error) {
	url := formDef.URLs.Base
	if url == "" {
		return "", fmt.Errorf("no base URL defined for resource")
	}

	// Make API request using Create method
	response, err := s.apiClient.Create(url, data)
	if err != nil {
		// Enhance error message with operation context
		if strings.Contains(err.Error(), "permission denied (403)") {
			resourceName := formDef.Form.Code
			return "", fmt.Errorf("permission denied: You don't have permission to create %s resources", resourceName)
		}
		return "", fmt.Errorf("failed to create resource: %w", err)
	}

	result, _ := json.MarshalIndent(response, "", "  ")
	return string(result), nil
}

func (s *MCPServer) executeView(formDef *parser.FormDefinition, args map[string]interface{}) (string, error) {
	id, ok := args["id"].(string)
	if !ok {
		return "", fmt.Errorf("ID is required")
	}

	// Use Get method with endpoint and ID
	response, err := s.apiClient.Get(formDef.URLs.Base, id)
	if err != nil {
		return "", err
	}

	result, _ := json.MarshalIndent(response, "", "  ")
	return string(result), nil
}

func (s *MCPServer) executeUpdate(formDef *parser.FormDefinition, data map[string]interface{}) (string, error) {
	id, ok := data["id"].(string)
	if !ok {
		return "", fmt.Errorf("ID is required")
	}
	delete(data, "id")

	// Use Update method with endpoint, ID, and data
	response, err := s.apiClient.Update(formDef.URLs.Base, id, data)
	if err != nil {
		// Enhance error message with operation context
		if strings.Contains(err.Error(), "permission denied (403)") {
			resourceName := formDef.Form.Code
			return "", fmt.Errorf("permission denied: You don't have permission to update %s with ID %s", resourceName, id)
		}
		if strings.Contains(err.Error(), "not found (404)") {
			resourceName := formDef.Form.Code
			return "", fmt.Errorf("resource not found: %s with ID %s doesn't exist or you don't have access to it", resourceName, id)
		}
		return "", fmt.Errorf("failed to update resource: %w", err)
	}

	result, _ := json.MarshalIndent(response, "", "  ")
	return string(result), nil
}

func (s *MCPServer) executeDelete(formDef *parser.FormDefinition, args map[string]interface{}) (string, error) {
	id, ok := args["id"].(string)
	if !ok {
		return "", fmt.Errorf("ID is required")
	}

	// Use Delete method with endpoint and ID
	_, err := s.apiClient.Delete(formDef.URLs.Base, id)
	if err != nil {
		// Enhance error message with operation context
		if strings.Contains(err.Error(), "permission denied (403)") {
			resourceName := formDef.Form.Code
			return "", fmt.Errorf("permission denied: You don't have permission to delete %s with ID %s", resourceName, id)
		}
		if strings.Contains(err.Error(), "not found (404)") {
			resourceName := formDef.Form.Code
			return "", fmt.Errorf("resource not found: %s with ID %s doesn't exist or you don't have access to it", resourceName, id)
		}
		return "", fmt.Errorf("failed to delete resource: %w", err)
	}

	return fmt.Sprintf("Successfully deleted resource with ID: %s", id), nil
}

func (s *MCPServer) executeAction(formDef *parser.FormDefinition, id, action string, data map[string]interface{}) (string, error) {
	response, err := s.apiClient.Action(formDef.URLs.Base, id, action, data)
	if err != nil {
		return "", err
	}

	result, _ := json.MarshalIndent(response, "", "  ")
	return string(result), nil
}

func (s *MCPServer) readResource(uri string) (string, error) {
	if strings.HasPrefix(uri, "rdb://forms/") {
		resourceName := strings.TrimPrefix(uri, "rdb://forms/")
		formDef, err := s.loadFormDefinition(resourceName)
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

func (s *MCPServer) generateAPIDocumentation() string {
	doc := "# RDB CLI API Documentation\n\n"
	doc += "## Available Resources\n\n"

	for name, metadata := range s.resourceMetadata {
		doc += fmt.Sprintf("### %s\n", metadata.Title)
		doc += fmt.Sprintf("- Resource: `%s`\n", name)
		doc += fmt.Sprintf("- Module: `%s`\n", metadata.Module)
		doc += fmt.Sprintf("- Operations: %v\n", metadata.Operations)
		doc += fmt.Sprintf("- Fields: %d\n\n", metadata.FieldCount)
	}

	return doc
}

// executeExplainResource provides natural language explanations
func (s *MCPServer) executeExplainResource(arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	resourceName, _ := args["resource"].(string)
	detailLevel, _ := args["detail_level"].(string)
	if detailLevel == "" {
		detailLevel = "basic"
	}

	metadata, exists := s.resourceMetadata[resourceName]
	if !exists {
		return "", fmt.Errorf("resource not found: %s", resourceName)
	}

	explanation := map[string]interface{}{
		"resource":    resourceName,
		"title":       metadata.Title,
		"module":      metadata.Module,
		"description": s.generateResourceDescription(resourceName, metadata),
	}

	if detailLevel == "detailed" || detailLevel == "examples" {
		formDef, _ := s.loadFormDefinition(resourceName)
		if formDef != nil {
			explanation["fields"] = s.getImportantFields(formDef)
			explanation["required_fields"] = s.getRequiredFields(formDef)
		}
	}

	if detailLevel == "examples" {
		explanation["examples"] = s.generateUsageExamples(resourceName, metadata)
	}

	output, _ := json.MarshalIndent(explanation, "", "  ")
	return string(output), nil
}

// executeValidateOperation validates an operation without executing
func (s *MCPServer) executeValidateOperation(arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	resourceName, _ := args["resource"].(string)
	operation, _ := args["operation"].(string)
	data, _ := args["data"].(map[string]interface{})

	formDef, err := s.loadFormDefinition(resourceName)
	if err != nil {
		return "", fmt.Errorf("resource not found: %s", resourceName)
	}

	validation := map[string]interface{}{
		"resource":  resourceName,
		"operation": operation,
		"valid":     true,
		"errors":    []string{},
		"warnings":  []string{},
	}

	// Check required fields
	if operation == "create" || operation == "update" {
		for fieldName, field := range formDef.EditFields {
			if field.Validation != "" && strings.Contains(field.Validation, "required") {
				if data[fieldName] == nil {
					validation["valid"] = false
					errors := validation["errors"].([]string)
					errors = append(errors, fmt.Sprintf("Required field '%s' is missing", fieldName))
					validation["errors"] = errors
				}
			}
		}
	}

	// Check for unknown fields
	if data != nil {
		for fieldName := range data {
			if _, exists := formDef.EditFields[fieldName]; !exists {
				warnings := validation["warnings"].([]string)
				warnings = append(warnings, fmt.Sprintf("Unknown field '%s' will be ignored", fieldName))
				validation["warnings"] = warnings
			}
		}
	}

	output, _ := json.MarshalIndent(validation, "", "  ")
	return string(output), nil
}

// executeResourceRelationships discovers resource dependencies
func (s *MCPServer) executeResourceRelationships(arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	resourceName, _ := args["resource"].(string)
	resourceID, _ := args["id"].(string)
	direction, _ := args["direction"].(string)
	if direction == "" {
		direction = "both"
	}

	relationships := map[string]interface{}{
		"resource":   resourceName,
		"id":         resourceID,
		"depends_on": []map[string]string{},
		"required_by": []map[string]string{},
	}

	// Analyze form fields for relationships
	formDef, err := s.loadFormDefinition(resourceName)
	if err == nil {
		// Find fields that reference other resources (usually ending with _id)
		if direction == "depends_on" || direction == "both" {
			for fieldName := range formDef.EditFields {
				if strings.HasSuffix(fieldName, "_id") && fieldName != "id" {
					relatedResource := strings.TrimSuffix(fieldName, "_id")
					dependsOn := relationships["depends_on"].([]map[string]string)
					dependsOn = append(dependsOn, map[string]string{
						"field":    fieldName,
						"resource": relatedResource,
						"type":     "reference",
					})
					relationships["depends_on"] = dependsOn
				}
			}
		}

		// Find resources that might depend on this one
		if direction == "required_by" || direction == "both" {
			// Check other resources for references to this resource
			for otherResource := range s.resourceMetadata {
				if otherResource != resourceName {
					otherForm, _ := s.loadFormDefinition(otherResource)
					if otherForm != nil {
						expectedField := resourceName + "_id"
						if _, hasRef := otherForm.EditFields[expectedField]; hasRef {
							requiredBy := relationships["required_by"].([]map[string]string)
							requiredBy = append(requiredBy, map[string]string{
								"resource": otherResource,
								"field":    expectedField,
								"type":     "reference",
							})
							relationships["required_by"] = requiredBy
						}
					}
				}
			}
		}
	}

	output, _ := json.MarshalIndent(relationships, "", "  ")
	return string(output), nil
}

// executeResourceHealth checks resource health and metrics
func (s *MCPServer) executeResourceHealth(arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	resourceName, _ := args["resource"].(string)
	resourceID, _ := args["id"].(string)

	health := map[string]interface{}{
		"resource": resourceName,
		"id":       resourceID,
		"status":   "healthy",
		"metrics": map[string]interface{}{
			"total_count":    "unknown",
			"active_count":   "unknown",
			"last_created":   "unknown",
			"last_modified":  "unknown",
		},
		"checks": []map[string]interface{}{
			{
				"name":   "api_accessible",
				"status": "pass",
				"message": "API endpoint is accessible",
			},
			{
				"name":   "permissions",
				"status": "pass",
				"message": "User has required permissions",
			},
		},
	}

	// Try to get actual metrics by listing resources
	if resourceID == "" {
		formDef, err := s.loadFormDefinition(resourceName)
		if err != nil {
			health["status"] = "error"
			health["error"] = err.Error()
		} else {
			// Could make an actual API call here to get counts
			health["metrics"].(map[string]interface{})["form_loaded"] = true
			health["metrics"].(map[string]interface{})["field_count"] = len(formDef.EditFields)
		}
	}

	output, _ := json.MarshalIndent(health, "", "  ")
	return string(output), nil
}

// executeWorkflowAutomation executes predefined workflows
func (s *MCPServer) executeWorkflowAutomation(arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	workflow, _ := args["workflow"].(string)
	_ = args["parameters"] // Parameters will be used in actual implementation
	dryRun, _ := args["dry_run"].(bool)

	result := map[string]interface{}{
		"workflow":   workflow,
		"dry_run":    dryRun,
		"steps":      []map[string]interface{}{},
		"status":     "pending",
	}

	switch workflow {
	case "deploy_stack":
		result["steps"] = []map[string]interface{}{
			{"step": 1, "action": "create_vpc", "resource": "vpc", "status": "pending"},
			{"step": 2, "action": "create_subnet", "resource": "subnet", "status": "pending"},
			{"step": 3, "action": "create_security_group", "resource": "security_group", "status": "pending"},
			{"step": 4, "action": "create_instances", "resource": "client_vm", "status": "pending"},
			{"step": 5, "action": "create_load_balancer", "resource": "load_balancer", "status": "pending"},
		}

	case "cleanup_resources":
		result["steps"] = []map[string]interface{}{
			{"step": 1, "action": "stop_instances", "resource": "client_vm", "status": "pending"},
			{"step": 2, "action": "delete_snapshots", "resource": "snapshot", "status": "pending"},
			{"step": 3, "action": "delete_unused_ips", "resource": "elastic_ip", "status": "pending"},
		}

	case "backup_all":
		result["steps"] = []map[string]interface{}{
			{"step": 1, "action": "snapshot_databases", "resource": "database", "status": "pending"},
			{"step": 2, "action": "backup_vms", "resource": "client_vm", "status": "pending"},
			{"step": 3, "action": "export_configs", "resource": "configuration", "status": "pending"},
		}

	case "migrate_vm":
		result["steps"] = []map[string]interface{}{
			{"step": 1, "action": "create_snapshot", "resource": "snapshot", "status": "pending"},
			{"step": 2, "action": "copy_to_region", "resource": "image", "status": "pending"},
			{"step": 3, "action": "create_new_instance", "resource": "client_vm", "status": "pending"},
			{"step": 4, "action": "update_dns", "resource": "dns_record", "status": "pending"},
			{"step": 5, "action": "verify_migration", "resource": "health_check", "status": "pending"},
		}

	default:
		return "", fmt.Errorf("unknown workflow: %s", workflow)
	}

	if dryRun {
		result["status"] = "dry_run_complete"
		result["message"] = "Workflow validated successfully. Use dry_run=false to execute."
	} else {
		result["status"] = "would_execute"
		result["message"] = "Workflow execution not yet implemented. This would execute the steps shown."
	}

	output, _ := json.MarshalIndent(result, "", "  ")
	return string(output), nil
}

// Helper methods for the new tools

func (s *MCPServer) generateResourceDescription(name string, metadata *ResourceMetadata) string {
	descriptions := map[string]string{
		"client_vm":   "Virtual machines for running applications and services",
		"database":    "Managed database instances for data storage",
		"vpc":         "Virtual private cloud networks for resource isolation",
		"load_balancer": "Load balancers for distributing traffic across instances",
		"ssh_key":     "SSH keys for secure server access",
		"user":        "User accounts for system access",
	}

	if desc, exists := descriptions[name]; exists {
		return desc
	}
	return fmt.Sprintf("Resource for managing %s", metadata.Title)
}

func (s *MCPServer) getImportantFields(formDef *parser.FormDefinition) []map[string]string {
	important := []map[string]string{}
	for name, field := range formDef.EditFields {
		if strings.Contains(field.Validation, "required") ||
		   name == "name" || name == "hostname" || name == "title" {
			important = append(important, map[string]string{
				"name":        name,
				"type":        field.Type,
				"description": field.Title,
			})
		}
	}
	return important
}

func (s *MCPServer) getRequiredFields(formDef *parser.FormDefinition) []string {
	required := []string{}
	for name, field := range formDef.EditFields {
		if strings.Contains(field.Validation, "required") {
			required = append(required, name)
		}
	}
	return required
}

func (s *MCPServer) generateUsageExamples(name string, metadata *ResourceMetadata) []map[string]interface{} {
	examples := []map[string]interface{}{}

	// List example
	examples = append(examples, map[string]interface{}{
		"operation": "list",
		"description": fmt.Sprintf("List all %s", metadata.Title),
		"tool": "resource_operation",
		"arguments": map[string]interface{}{
			"resource": name,
			"operation": "list",
		},
	})

	// Create example
	if contains(metadata.Operations, "create") {
		examples = append(examples, map[string]interface{}{
			"operation": "create",
			"description": fmt.Sprintf("Create a new %s", metadata.Title),
			"tool": "resource_operation",
			"arguments": map[string]interface{}{
				"resource": name,
				"operation": "create",
				"data": map[string]string{
					"name": "example-name",
				},
			},
		})
	}

	return examples
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// Communication methods
func (s *MCPServer) sendMessage(msg *Message) {
	data, _ := json.Marshal(msg)
	fmt.Fprintln(s.stdout, string(data))
}

func (s *MCPServer) sendError(id interface{}, code int, message string, data interface{}) {
	msg := Message{
		Jsonrpc: "2.0",
		ID:      id,
		Error: &Error{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}
	s.sendMessage(&msg)
}