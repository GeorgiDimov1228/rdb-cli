package mcp

import (
	"bytes"
	"encoding/json"
	"testing"

	"rdb-cli/pkg/config"
	"rdb-cli/pkg/mcp/protocol"
	"rdb-cli/pkg/mcp/resources"
	"rdb-cli/pkg/mcp/tools"
)

// mockStdout captures output
type mockWriter struct {
	*bytes.Buffer
}

func newMockWriter() *mockWriter {
	return &mockWriter{Buffer: &bytes.Buffer{}}
}

func TestNewMCPServer(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.radibase.com",
			BearerToken: "test-token",
		},
		Debug: config.DebugConfig{
			Enabled: false,
		},
	}

	server, err := NewMCPServer(cfg)
	if err != nil {
		t.Fatalf("Failed to create MCP server: %v", err)
	}

	if server == nil {
		t.Fatal("Server should not be nil")
	}

	if server.config != cfg {
		t.Error("Server config doesn't match provided config")
	}

	if server.apiClient == nil {
		t.Error("API client should be initialized")
	}

	if server.resourceLoader == nil {
		t.Error("Resource loader should be initialized")
	}

	if server.executor == nil {
		t.Error("Executor should be initialized")
	}
}

func TestHandleInitialize(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.radibase.com",
			BearerToken: "test-token",
		},
	}

	server, _ := NewMCPServer(cfg)
	stdout := newMockWriter()
	server.stdout = stdout

	msg := &protocol.Message{
		Jsonrpc: "2.0",
		ID:      1,
		Method:  "initialize",
		Params:  nil,
	}

	server.handleInitialize(msg)

	// Parse the response
	var response protocol.Message
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if response.Jsonrpc != "2.0" {
		t.Errorf("Expected jsonrpc 2.0, got %s", response.Jsonrpc)
	}

	// ID could be int or float64 depending on JSON unmarshaling
	if id, ok := response.ID.(float64); ok {
		if id != 1 {
			t.Errorf("Expected ID 1, got %v", id)
		}
	} else if id, ok := response.ID.(int); ok {
		if id != 1 {
			t.Errorf("Expected ID 1, got %v", id)
		}
	} else {
		t.Errorf("ID has unexpected type: %T", response.ID)
	}

	result, ok := response.Result.(map[string]interface{})
	if !ok {
		t.Fatal("Result should be a map")
	}

	if result["protocolVersion"] != "2024-11-05" {
		t.Errorf("Unexpected protocol version: %v", result["protocolVersion"])
	}

	serverInfo, ok := result["serverInfo"].(map[string]interface{})
	if !ok {
		t.Fatal("serverInfo should be present")
	}

	if serverInfo["name"] != "rdb-cli-mcp-improved" {
		t.Errorf("Unexpected server name: %v", serverInfo["name"])
	}
}

func TestHandleSmartToolsList(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.radibase.com",
			BearerToken: "test-token",
		},
	}

	server, _ := NewMCPServer(cfg)
	stdout := newMockWriter()
	server.stdout = stdout

	msg := &protocol.Message{
		Jsonrpc: "2.0",
		ID:      2,
		Method:  "tools/list",
	}

	server.handleToolsList(msg)

	// Parse the response
	var response protocol.Message
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	result, ok := response.Result.(map[string]interface{})
	if !ok {
		t.Fatal("Result should be a map")
	}

	tools, ok := result["tools"].([]interface{})
	if !ok {
		t.Fatal("Tools should be present")
	}

	// We should have 10 tools now
	if len(tools) != 10 {
		t.Errorf("Expected 10 tools, got %d", len(tools))
	}

	// Check that tools have annotations
	firstTool := tools[0].(map[string]interface{})
	if firstTool["name"] != "search_resources" {
		t.Errorf("First tool should be search_resources, got %v", firstTool["name"])
	}

	if firstTool["annotations"] == nil {
		t.Error("Tool should have annotations")
	}
}

func TestToolCategories(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.radibase.com",
			BearerToken: "test-token",
		},
	}

	server, _ := NewMCPServer(cfg)
	stdout := newMockWriter()
	server.stdout = stdout

	msg := &protocol.Message{
		Jsonrpc: "2.0",
		ID:      3,
		Method:  "tools/list",
	}

	server.handleToolsList(msg)

	// Parse the response
	var response struct {
		Result struct {
			Tools []protocol.Tool `json:"tools"`
		} `json:"result"`
	}

	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Check categories
	categories := make(map[string]int)
	for _, tool := range response.Result.Tools {
		if tool.Annotations != nil {
			categories[tool.Annotations.Category]++
		}
	}

	expectedCategories := map[string]int{
		"discovery":  3,
		"operations": 3,
		"shortcuts":  2,
		"insights":   2,
	}

	for cat, count := range expectedCategories {
		if categories[cat] != count {
			t.Errorf("Expected %d tools in category %s, got %d", count, cat, categories[cat])
		}
	}
}

// mockSearchTest helper
type mockSearchTest struct {
	metadata map[string]*resources.ResourceMetadata
}

func (m *mockSearchTest) search(args interface{}) (string, error) {
	results := []map[string]interface{}{}
	output, _ := json.MarshalIndent(results, "", "  ")
	return string(output), nil
}

func TestExecuteSearchResources(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.radibase.com",
			BearerToken: "test-token",
		},
	}

	server, _ := NewMCPServer(cfg)

	// Test that server has metadata loaded (even if empty due to missing form files in test)
	metadata := server.resourceLoader.GetAllMetadata()
	if metadata == nil {
		t.Error("Metadata should not be nil")
	}
}

func TestExecuteExplainResource(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.radibase.com",
			BearerToken: "test-token",
		},
	}

	server, _ := NewMCPServer(cfg)

	// Test will fail on nonexistent resource (expected behavior)
	args := map[string]interface{}{
		"resource":     "nonexistent_resource",
		"detail_level": "basic",
	}

	// Using the actual tools package
	metadata := server.resourceLoader.GetAllMetadata()
	_, err := tools.ExplainResource(server.resourceLoader, metadata, args)

	// We expect an error for nonexistent resource
	if err == nil {
		t.Error("Expected error for nonexistent resource")
	}
}

func TestExecuteValidateOperation(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.radibase.com",
			BearerToken: "test-token",
		},
	}

	server, _ := NewMCPServer(cfg)

	// Note: This will fail to load the form definition in test,
	// but we can still test the error handling
	args := map[string]interface{}{
		"resource":  "nonexistent_resource",
		"operation": "create",
		"data":      map[string]interface{}{"name": "test"},
	}

	_, err := tools.ValidateOperation(server.resourceLoader, args)
	// We expect an error because we can't load the form in test
	if err == nil {
		t.Error("Expected error when form cannot be loaded")
	}
}

func TestExecuteWorkflowAutomation(t *testing.T) {
	testCases := []struct {
		name     string
		workflow string
		dryRun   bool
		wantErr  bool
	}{
		{
			name:     "deploy_stack dry run",
			workflow: "deploy_stack",
			dryRun:   true,
			wantErr:  false,
		},
		{
			name:     "cleanup_resources",
			workflow: "cleanup_resources",
			dryRun:   true,
			wantErr:  false,
		},
		{
			name:     "unknown workflow",
			workflow: "unknown",
			dryRun:   true,
			wantErr:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			args := map[string]interface{}{
				"workflow": tc.workflow,
				"dry_run":  tc.dryRun,
			}

			result, err := tools.WorkflowAutomation(args)

			if tc.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}

				var workflow map[string]interface{}
				if err := json.Unmarshal([]byte(result), &workflow); err != nil {
					t.Fatalf("Failed to parse workflow result: %v", err)
				}

				if workflow["workflow"] != tc.workflow {
					t.Errorf("Expected workflow %s, got %v", tc.workflow, workflow["workflow"])
				}

				if workflow["steps"] == nil {
					t.Error("Workflow should have steps")
				}
			}
		})
	}
}

func TestAnnotationsSafety(t *testing.T) {
	cfg := &config.Config{
		API: config.APIConfig{
			BaseURL:     "https://test.radibase.com",
			BearerToken: "test-token",
		},
	}

	server, _ := NewMCPServer(cfg)
	stdout := newMockWriter()
	server.stdout = stdout

	msg := &protocol.Message{
		Jsonrpc: "2.0",
		ID:      4,
		Method:  "tools/list",
	}

	server.handleToolsList(msg)

	var response struct {
		Result struct {
			Tools []protocol.Tool `json:"tools"`
		} `json:"result"`
	}

	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Check that read-only tools are marked correctly
	for _, tool := range response.Result.Tools {
		switch tool.Name {
		case "search_resources", "get_resource_schema", "explain_resource",
		     "validate_operation", "resource_relationships", "resource_health":
			if tool.Annotations == nil || !tool.Annotations.ReadOnly {
				t.Errorf("Tool %s should be marked as read-only", tool.Name)
			}
		case "workflow_automation":
			if tool.Annotations == nil || !tool.Annotations.RequiresConfirmation {
				t.Errorf("Tool %s should require confirmation", tool.Name)
			}
		}
	}
}