package tools

import (
	"encoding/json"
	"strings"
	"testing"

	"rdb-cli/pkg/mcp/resources"
)

func TestSearchResources_EmptyMetadata(t *testing.T) {
	metadata := map[string]*resources.ResourceMetadata{}
	args := map[string]interface{}{
		"query": "test",
	}

	result, err := SearchResources(metadata, args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var results []map[string]interface{}
	if err := json.Unmarshal([]byte(result), &results); err != nil {
		t.Fatalf("Failed to parse results: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("Expected 0 results, got %d", len(results))
	}
}

func TestSearchResources_QueryMatch(t *testing.T) {
	metadata := map[string]*resources.ResourceMetadata{
		"client_vms": {
			Name:       "client_vms",
			Title:      "Virtual Machines",
			Module:     "host",
			Operations: []string{"list", "create"},
			FieldCount: 10,
			HasActions: true,
		},
		"databases": {
			Name:       "databases",
			Title:      "Databases",
			Module:     "host",
			Operations: []string{"list", "create"},
			FieldCount: 8,
			HasActions: false,
		},
	}

	args := map[string]interface{}{
		"query": "vm",
	}

	result, err := SearchResources(metadata, args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var results []map[string]interface{}
	if err := json.Unmarshal([]byte(result), &results); err != nil {
		t.Fatalf("Failed to parse results: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result for 'vm' query, got %d", len(results))
	}

	if len(results) > 0 && results[0]["resource"] != "client_vms" {
		t.Errorf("Expected client_vms, got %v", results[0]["resource"])
	}
}

func TestSearchResources_TitleMatch(t *testing.T) {
	metadata := map[string]*resources.ResourceMetadata{
		"client_vms": {
			Name:       "client_vms",
			Title:      "Virtual Machines",
			Module:     "host",
			Operations: []string{"list"},
		},
	}

	args := map[string]interface{}{
		"query": "virtual",
	}

	result, err := SearchResources(metadata, args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var results []map[string]interface{}
	if err := json.Unmarshal([]byte(result), &results); err != nil {
		t.Fatalf("Failed to parse results: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result for title match, got %d", len(results))
	}
}

func TestSearchResources_ModuleFilter(t *testing.T) {
	metadata := map[string]*resources.ResourceMetadata{
		"common_resource": {
			Name:   "common_resource",
			Title:  "Common Resource",
			Module: "common",
		},
		"host_resource": {
			Name:   "host_resource",
			Title:  "Host Resource",
			Module: "host",
		},
		"sell_resource": {
			Name:   "sell_resource",
			Title:  "Sell Resource",
			Module: "sell",
		},
	}

	args := map[string]interface{}{
		"module": "host",
	}

	result, err := SearchResources(metadata, args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var results []map[string]interface{}
	if err := json.Unmarshal([]byte(result), &results); err != nil {
		t.Fatalf("Failed to parse results: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result for module filter, got %d", len(results))
	}

	if len(results) > 0 && results[0]["module"] != "host" {
		t.Errorf("Expected host module, got %v", results[0]["module"])
	}
}

func TestSearchResources_OperationFilter(t *testing.T) {
	metadata := map[string]*resources.ResourceMetadata{
		"readonly": {
			Name:       "readonly",
			Title:      "Read Only",
			Module:     "common",
			Operations: []string{"list", "view"},
		},
		"fullcrud": {
			Name:       "fullcrud",
			Title:      "Full CRUD",
			Module:     "common",
			Operations: []string{"list", "view", "create", "update", "delete"},
		},
	}

	args := map[string]interface{}{
		"operation": "create",
	}

	result, err := SearchResources(metadata, args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var results []map[string]interface{}
	if err := json.Unmarshal([]byte(result), &results); err != nil {
		t.Fatalf("Failed to parse results: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result with create operation, got %d", len(results))
	}

	if len(results) > 0 && results[0]["resource"] != "fullcrud" {
		t.Errorf("Expected fullcrud, got %v", results[0]["resource"])
	}
}

func TestSearchResources_CombinedFilters(t *testing.T) {
	metadata := map[string]*resources.ResourceMetadata{
		"host_vms": {
			Name:       "host_vms",
			Title:      "VMs",
			Module:     "host",
			Operations: []string{"list", "create"},
		},
		"common_vms": {
			Name:       "common_vms",
			Title:      "VMs",
			Module:     "common",
			Operations: []string{"list"},
		},
	}

	args := map[string]interface{}{
		"query":     "vm",
		"module":    "host",
		"operation": "create",
	}

	result, err := SearchResources(metadata, args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var results []map[string]interface{}
	if err := json.Unmarshal([]byte(result), &results); err != nil {
		t.Fatalf("Failed to parse results: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result with combined filters, got %d", len(results))
	}

	if len(results) > 0 && results[0]["resource"] != "host_vms" {
		t.Errorf("Expected host_vms, got %v", results[0]["resource"])
	}
}

func TestSearchResources_CaseInsensitive(t *testing.T) {
	metadata := map[string]*resources.ResourceMetadata{
		"client_vms": {
			Name:   "client_vms",
			Title:  "Virtual Machines",
			Module: "host",
		},
	}

	tests := []string{"VM", "Vm", "vM", "VIRTUAL", "Virtual", "virtual"}

	for _, query := range tests {
		args := map[string]interface{}{
			"query": query,
		}

		result, err := SearchResources(metadata, args)

		if err != nil {
			t.Fatalf("Expected no error for query '%s', got: %v", query, err)
		}

		var results []map[string]interface{}
		if err := json.Unmarshal([]byte(result), &results); err != nil {
			t.Fatalf("Failed to parse results for query '%s': %v", query, err)
		}

		if len(results) != 1 {
			t.Errorf("Query '%s': expected 1 result, got %d", query, len(results))
		}
	}
}

func TestSearchResources_NoMatch(t *testing.T) {
	metadata := map[string]*resources.ResourceMetadata{
		"client_vms": {
			Name:   "client_vms",
			Title:  "Virtual Machines",
			Module: "host",
		},
	}

	args := map[string]interface{}{
		"query": "nonexistent",
	}

	result, err := SearchResources(metadata, args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var results []map[string]interface{}
	if err := json.Unmarshal([]byte(result), &results); err != nil {
		t.Fatalf("Failed to parse results: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("Expected 0 results for nonexistent query, got %d", len(results))
	}
}

func TestSearchResources_ResultFormat(t *testing.T) {
	metadata := map[string]*resources.ResourceMetadata{
		"test_resource": {
			Name:       "test_resource",
			Title:      "Test Resource",
			Module:     "test",
			Operations: []string{"list", "create"},
			FieldCount: 5,
			HasActions: true,
		},
	}

	args := map[string]interface{}{}

	result, err := SearchResources(metadata, args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var results []map[string]interface{}
	if err := json.Unmarshal([]byte(result), &results); err != nil {
		t.Fatalf("Failed to parse results: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}

	result0 := results[0]

	// Verify all expected fields are present
	expectedFields := []string{"resource", "title", "module", "operations", "fields", "has_actions"}
	for _, field := range expectedFields {
		if _, exists := result0[field]; !exists {
			t.Errorf("Missing field: %s", field)
		}
	}

	// Verify field values
	if result0["resource"] != "test_resource" {
		t.Errorf("Expected resource 'test_resource', got %v", result0["resource"])
	}

	if result0["title"] != "Test Resource" {
		t.Errorf("Expected title 'Test Resource', got %v", result0["title"])
	}

	if result0["module"] != "test" {
		t.Errorf("Expected module 'test', got %v", result0["module"])
	}

	// Check operations is an array
	if ops, ok := result0["operations"].([]interface{}); !ok {
		t.Error("operations should be an array")
	} else if len(ops) != 2 {
		t.Errorf("Expected 2 operations, got %d", len(ops))
	}

	// Check fields count
	if fields, ok := result0["fields"].(float64); !ok {
		t.Error("fields should be a number")
	} else if int(fields) != 5 {
		t.Errorf("Expected 5 fields, got %d", int(fields))
	}

	// Check has_actions
	if hasActions, ok := result0["has_actions"].(bool); !ok {
		t.Error("has_actions should be a boolean")
	} else if !hasActions {
		t.Error("Expected has_actions to be true")
	}
}

func TestSearchResources_ModuleAll(t *testing.T) {
	metadata := map[string]*resources.ResourceMetadata{
		"resource1": {Name: "resource1", Module: "common"},
		"resource2": {Name: "resource2", Module: "host"},
		"resource3": {Name: "resource3", Module: "sell"},
	}

	args := map[string]interface{}{
		"module": "all",
	}

	result, err := SearchResources(metadata, args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	var results []map[string]interface{}
	if err := json.Unmarshal([]byte(result), &results); err != nil {
		t.Fatalf("Failed to parse results: %v", err)
	}

	// "all" should return all resources
	if len(results) != 3 {
		t.Errorf("Expected 3 results for module=all, got %d", len(results))
	}
}

func TestSearchResources_JSONFormatting(t *testing.T) {
	metadata := map[string]*resources.ResourceMetadata{
		"test": {
			Name:   "test",
			Title:  "Test",
			Module: "test",
		},
	}

	args := map[string]interface{}{}

	result, err := SearchResources(metadata, args)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Check that result is valid JSON with indentation
	if !strings.Contains(result, "\n") {
		t.Error("Expected indented JSON output")
	}

	if !strings.Contains(result, "  ") {
		t.Error("Expected 2-space indentation")
	}
}