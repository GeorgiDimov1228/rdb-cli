package iac

import (
	"fmt"
	"testing"
	"rdb-cli/pkg/parser"
)

// MockModule implements ModuleInterface for testing
type MockModule struct {
	formDefinitions map[string]*parser.FormDefinition
}

func (m *MockModule) GetFormDefinition(resourceType string) (*parser.FormDefinition, error) {
	if fd, exists := m.formDefinitions[resourceType]; exists {
		return fd, nil
	}
	return nil, fmt.Errorf("unknown resource type: %s", resourceType)
}

func TestYAMLParser_ParseYAML(t *testing.T) {
	yamlData := []byte(`
resources:
  my-vpc:
    type: vpc
    fields:
      name: test-vpc
      active: true
  my-vm:
    type: client_vm
    fields:
      hostname: test-vm
      memory: 4096
`)

	module := &MockModule{
		formDefinitions: make(map[string]*parser.FormDefinition),
	}
	parser := NewYAMLParser(nil, module)

	config, err := parser.ParseYAML(yamlData)
	if err != nil {
		t.Fatalf("ParseYAML failed: %v", err)
	}

	if len(config.Resources) != 2 {
		t.Errorf("Expected 2 resources, got %d", len(config.Resources))
	}

	vpc, exists := config.Resources["my-vpc"]
	if !exists {
		t.Fatal("Expected my-vpc resource")
	}
	if vpc.Type != "vpc" {
		t.Errorf("Expected type vpc, got %s", vpc.Type)
	}

	vm, exists := config.Resources["my-vm"]
	if !exists {
		t.Fatal("Expected my-vm resource")
	}
	if vm.Type != "client_vm" {
		t.Errorf("Expected type client_vm, got %s", vm.Type)
	}
}

func TestYAMLParser_ResolveFieldsToData(t *testing.T) {
	module := &MockModule{
		formDefinitions: map[string]*parser.FormDefinition{
			"vpc": {
				EditFields: map[string]parser.Field{
					"name": {
						Code: "name",
						Type: "text",
					},
					"active": {
						Code: "active",
						Type: "checkbox",
					},
				},
			},
		},
	}

	parser := NewYAMLParser(nil, module)

	spec := ResourceSpec{
		Type: "vpc",
		Fields: map[string]interface{}{
			"name":   "test-vpc",
			"active": true,
		},
	}

	data, err := parser.ResolveFieldsToData(spec)
	if err != nil {
		t.Fatalf("ResolveFieldsToData failed: %v", err)
	}

	if data["name"] != "test-vpc" {
		t.Errorf("Expected name to be test-vpc, got %v", data["name"])
	}

	if data["active"] != true {
		t.Errorf("Expected active to be true, got %v", data["active"])
	}
}

func TestYAMLParser_ResolveBooleanValue(t *testing.T) {
	parser := &YAMLParser{}

	tests := []struct {
		input    interface{}
		expected bool
		wantErr  bool
	}{
		{true, true, false},
		{false, false, false},
		{"true", true, false},
		{"false", false, false},
		{"yes", true, false},
		{"no", false, false},
		{"1", true, false},
		{"0", false, false},
		{"on", true, false},
		{"off", false, false},
		{1, true, false},
		{0, false, false},
		{"invalid", false, true},
	}

	for _, tt := range tests {
		result, err := parser.resolveBooleanValue(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("Expected error for input %v, got none", tt.input)
			}
		} else {
			if err != nil {
				t.Errorf("Unexpected error for input %v: %v", tt.input, err)
			}
			if result != tt.expected {
				t.Errorf("Expected %v for input %v, got %v", tt.expected, tt.input, result)
			}
		}
	}
}

func TestYAMLParser_ResolveNumberValue(t *testing.T) {
	parser := &YAMLParser{}

	tests := []struct {
		input    interface{}
		expected interface{}
		wantErr  bool
	}{
		{42, 42, false},
		{3.14, 3, false},
		{"123", 123, false},
		{"invalid", nil, true},
	}

	for _, tt := range tests {
		result, err := parser.resolveNumberValue(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("Expected error for input %v, got none", tt.input)
			}
		} else {
			if err != nil {
				t.Errorf("Unexpected error for input %v: %v", tt.input, err)
			}
			if result != tt.expected {
				t.Errorf("Expected %v for input %v, got %v", tt.expected, tt.input, result)
			}
		}
	}
}

func TestYAMLParser_GetFieldProcessingOrder(t *testing.T) {
	formDef := &parser.FormDefinition{
		EditFields: map[string]parser.Field{
			"region": {
				Code:          "region",
				Type:          "select",
				DependentCode: "datacenter",
			},
			"datacenter": {
				Code: "datacenter",
				Type: "dependentselect",
			},
			"name": {
				Code: "name",
				Type: "text",
			},
		},
	}

	fields := map[string]interface{}{
		"region":     "us-east",
		"datacenter": "dc1",
		"name":       "test",
	}

	parser := &YAMLParser{}
	order := parser.getFieldProcessingOrder(formDef, fields)

	// Region should come before datacenter since datacenter depends on it
	regionIdx := -1
	datacenterIdx := -1
	for i, field := range order {
		if field == "region" {
			regionIdx = i
		}
		if field == "datacenter" {
			datacenterIdx = i
		}
	}

	if regionIdx == -1 || datacenterIdx == -1 {
		t.Fatal("Expected both region and datacenter in order")
	}

	if regionIdx > datacenterIdx {
		t.Error("Expected region to be processed before datacenter")
	}
}

func TestYAMLParser_InvalidYAML(t *testing.T) {
	invalidYAML := []byte(`
this is not valid yaml: [
`)

	parser := NewYAMLParser(nil, nil)
	_, err := parser.ParseYAML(invalidYAML)
	if err == nil {
		t.Error("Expected error parsing invalid YAML")
	}
}