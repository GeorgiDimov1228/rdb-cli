package rdb

import (
	"strings"
	"testing"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"
)

func TestNewModule(t *testing.T) {
	apiClient := &api.Client{}
	module := NewModule(apiClient)
	
	if module.Name != "rdb" {
		t.Errorf("Expected name 'rdb', got '%s'", module.Name)
	}
	
	if module.APIClient != apiClient {
		t.Error("Expected APIClient to be set")
	}
	
	if module.FormDefinitions == nil {
		t.Error("Expected FormDefinitions to be initialized")
	}
	
	if module.CommonFormDefinitions == nil {
		t.Error("Expected CommonFormDefinitions to be initialized")
	}
	
	if module.HostFormDefinitions == nil {
		t.Error("Expected HostFormDefinitions to be initialized")
	}
	
	if module.SellFormDefinitions == nil {
		t.Error("Expected SellFormDefinitions to be initialized")
	}
}

func TestGetFormDefinition(t *testing.T) {
	module := &Module{
		FormDefinitions: make(map[string]*parser.FormDefinition),
	}
	
	// Test with existing form
	testForm := &parser.FormDefinition{}
	module.FormDefinitions["test_form"] = testForm
	
	result, err := module.GetFormDefinition("test_form")
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	if result != testForm {
		t.Error("Expected to get the same form definition")
	}
	
	// Test with non-existing form
	result, err = module.GetFormDefinition("nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent form")
	}
	if result != nil {
		t.Error("Expected nil result for non-existent form")
	}
	
	expectedError := "form definition not found: nonexistent"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestGetResourceNameFromForm(t *testing.T) {
	module := &Module{}
	
	tests := []struct {
		input    string
		expected string
	}{
		{"host_vms", "vm"},
		{"user_companies", "company"},
		{"client_services", "client_service"},
		{"raw_data", "data"},
		{"host_vm_images", "vm_image"},
		{"policies", "policy"},
		{"vm_groups", "vm_group"},
		{"ssh_keys", "ssh_key"},
		{"simple", "simple"},
		{"matches", "match"},
		{"boxes", "box"},
		{"processes", "process"},
		{"classes", "class"},  // Should handle -es endings
		{"wolves", "wolf"},
		{"knives", "knife"},
	}
	
	for _, test := range tests {
		result := module.GetResourceNameFromForm(test.input)
		if result != test.expected {
			t.Errorf("GetResourceNameFromForm(%s) = %s, expected %s", test.input, result, test.expected)
		}
	}
}

func TestGetResourceNames(t *testing.T) {
	module := &Module{
		FormDefinitions: make(map[string]*parser.FormDefinition),
	}
	
	// Test with empty definitions
	names := module.GetResourceNames()
	if len(names) != 0 {
		t.Errorf("Expected empty slice, got %d items", len(names))
	}
	
	// Test with some definitions
	module.FormDefinitions["form1"] = &parser.FormDefinition{}
	module.FormDefinitions["form2"] = &parser.FormDefinition{}
	module.FormDefinitions["form3"] = &parser.FormDefinition{}
	
	names = module.GetResourceNames()
	if len(names) != 3 {
		t.Errorf("Expected 3 items, got %d", len(names))
	}
	
	// Check that all names are present (order doesn't matter)
	nameMap := make(map[string]bool)
	for _, name := range names {
		nameMap[name] = true
	}
	
	expectedNames := []string{"form1", "form2", "form3"}
	for _, expected := range expectedNames {
		if !nameMap[expected] {
			t.Errorf("Expected to find '%s' in result", expected)
		}
	}
}

func TestGetAPIEndpoint(t *testing.T) {
	module := &Module{
		FormDefinitions: make(map[string]*parser.FormDefinition),
	}
	
	// Test with existing form that has API base
	testForm := &parser.FormDefinition{}
	testForm.URLs.Base = "/api/test_resource"
	module.FormDefinitions["test_form"] = testForm
	
	result := module.GetAPIEndpoint("test_form")
	if result != "/api/test_resource" {
		t.Errorf("Expected '/api/test_resource', got '%s'", result)
	}
	
	// Test with non-existing form (should use fallback)
	result = module.GetAPIEndpoint("nonexistent")
	if result != "/api/nonexistent" {
		t.Errorf("Expected '/api/nonexistent', got '%s'", result)
	}
}

func TestValidateResourceExists(t *testing.T) {
	module := &Module{
		FormDefinitions: make(map[string]*parser.FormDefinition),
	}
	
	// Add some test resources
	module.FormDefinitions["vm"] = &parser.FormDefinition{}
	module.FormDefinitions["ssh_key"] = &parser.FormDefinition{}
	
	// Test with existing resource
	err := module.ValidateResourceExists("vm")
	if err != nil {
		t.Errorf("Expected no error for existing resource, got: %v", err)
	}
	
	// Test with non-existing resource
	err = module.ValidateResourceExists("nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent resource")
	}
	
	// Check that error message contains available resources
	errorMsg := err.Error()
	if !strings.Contains(errorMsg, "nonexistent") {
		t.Error("Error message should contain the invalid resource name")
	}
	if !strings.Contains(errorMsg, "Available resources:") {
		t.Error("Error message should contain 'Available resources:'")
	}
	if !strings.Contains(errorMsg, "vm") {
		t.Error("Error message should contain available resource 'vm'")
	}
	if !strings.Contains(errorMsg, "ssh_key") {
		t.Error("Error message should contain available resource 'ssh_key'")
	}
}


func TestGetFormNameFromResource_Prioritization(t *testing.T) {
	module := &Module{
		FormDefinitions: make(map[string]*parser.FormDefinition),
	}
	
	// Add test forms that would map to the same resource name
	module.FormDefinitions["ssh_keys"] = &parser.FormDefinition{}
	module.FormDefinitions["user_ssh_keys"] = &parser.FormDefinition{}
	module.FormDefinitions["org_ssh_keys"] = &parser.FormDefinition{}
	module.FormDefinitions["export_ssh_keys"] = &parser.FormDefinition{}
	
	module.FormDefinitions["vpcs"] = &parser.FormDefinition{}
	module.FormDefinitions["user_vpcs"] = &parser.FormDefinition{}
	module.FormDefinitions["raw_vpcs"] = &parser.FormDefinition{}
	
	module.FormDefinitions["client_vms"] = &parser.FormDefinition{}
	module.FormDefinitions["user_client_vms"] = &parser.FormDefinition{}
	
	tests := []struct {
		resourceName string
		expectedForm string
		description  string
	}{
		{
			resourceName: "ssh_key",
			expectedForm: "ssh_keys",
			description:  "should prioritize main form over user relationship form",
		},
		{
			resourceName: "vpc",
			expectedForm: "vpcs",
			description:  "should prioritize main form over user/raw relationship forms",
		},
		{
			resourceName: "client_vm",
			expectedForm: "client_vms",
			description:  "should prioritize client form over user client form",
		},
	}
	
	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			result := module.GetFormNameFromResource(test.resourceName)
			if result != test.expectedForm {
				t.Errorf("GetFormNameFromResource(%s) = %s, expected %s", 
					test.resourceName, result, test.expectedForm)
			}
		})
	}
}

func TestGetFormNameFromResource_FallbackBehavior(t *testing.T) {
	module := &Module{
		FormDefinitions: make(map[string]*parser.FormDefinition),
	}
	
	// Test with only user forms available (should still work as fallback)
	module.FormDefinitions["user_databases"] = &parser.FormDefinition{}
	module.FormDefinitions["user_networks"] = &parser.FormDefinition{}
	
	tests := []struct {
		resourceName string
		expectedForm string
		description  string
	}{
		{
			resourceName: "database",
			expectedForm: "user_databases",
			description:  "should fallback to user form when main form not available",
		},
		{
			resourceName: "network",
			expectedForm: "user_networks",
			description:  "should fallback to user form when main form not available",
		},
		{
			resourceName: "nonexistent",
			expectedForm: "nonexistent",
			description:  "should return resource name when no forms match",
		},
	}
	
	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			result := module.GetFormNameFromResource(test.resourceName)
			if result != test.expectedForm {
				t.Errorf("GetFormNameFromResource(%s) = %s, expected %s", 
					test.resourceName, result, test.expectedForm)
			}
		})
	}
}

func TestLoadFormDefinitions(t *testing.T) {
	module := &Module{
		Name:                   "rdb",
		CommonFormDefinitions:  make(map[string]*parser.FormDefinition),
		HostFormDefinitions:    make(map[string]*parser.FormDefinition),
		SellFormDefinitions:    make(map[string]*parser.FormDefinition),
		FormDefinitions:        make(map[string]*parser.FormDefinition),
	}
	
	// Test with non-existent path
	err := module.LoadFormDefinitions()
	if err == nil {
		t.Error("Expected error for non-existent forms path")
	}
	
	// Note: Testing with real forms directory would require setting up test fixtures
	// For now, we're just testing the error case
}