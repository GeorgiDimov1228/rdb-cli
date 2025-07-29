package rdb

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"
)

// TestModule_ComprehensiveScenarios covers all module functionality with edge cases
func TestModule_ComprehensiveScenarios(t *testing.T) {
	t.Run("Module Construction", func(t *testing.T) {
		testModuleConstruction(t)
	})
	
	t.Run("Form Loading", func(t *testing.T) {
		testFormLoading(t)
	})
	
	t.Run("Resource Name Mapping", func(t *testing.T) {
		testResourceNameMapping(t)
	})
	
	t.Run("API Endpoint Generation", func(t *testing.T) {
		testAPIEndpointGeneration(t)
	})
	
	t.Run("Resource Type Detection", func(t *testing.T) {
		testResourceTypeDetection(t)
	})
	
	t.Run("Form Retrieval", func(t *testing.T) {
		testFormRetrieval(t)
	})
	
	t.Run("Edge Cases", func(t *testing.T) {
		testEdgeCases(t)
	})
	
	t.Run("Error Conditions", func(t *testing.T) {
		testErrorConditions(t)
	})
}

func testModuleConstruction(t *testing.T) {
	t.Run("NewModule_Success", func(t *testing.T) {
		apiClient := &api.Client{}
		module := NewModule(apiClient)
		
		if module.Name != "rdb" {
			t.Errorf("Expected name 'rdb', got '%s'", module.Name)
		}
		
		if module.APIClient != apiClient {
			t.Error("Expected APIClient to be set")
		}
		
		// Check all form definition maps are initialized
		if module.CommonFormDefinitions == nil {
			t.Error("CommonFormDefinitions should be initialized")
		}
		
		if module.HostFormDefinitions == nil {
			t.Error("HostFormDefinitions should be initialized")
		}
		
		if module.SellFormDefinitions == nil {
			t.Error("SellFormDefinitions should be initialized")
		}
		
		if module.FormDefinitions == nil {
			t.Error("FormDefinitions should be initialized")
		}
		
		// Should start empty
		if len(module.CommonFormDefinitions) != 0 {
			t.Error("CommonFormDefinitions should start empty")
		}
		
		if len(module.HostFormDefinitions) != 0 {
			t.Error("HostFormDefinitions should start empty")
		}
		
		if len(module.SellFormDefinitions) != 0 {
			t.Error("SellFormDefinitions should start empty")
		}
		
		if len(module.FormDefinitions) != 0 {
			t.Error("FormDefinitions should start empty")
		}
	})
	
	t.Run("NewModule_NilAPIClient", func(t *testing.T) {
		module := NewModule(nil)
		
		if module.APIClient != nil {
			t.Error("Expected APIClient to be nil")
		}
		
		// Other fields should still be initialized
		if module.Name != "rdb" {
			t.Error("Name should still be set")
		}
	})
}

func testFormLoading(t *testing.T) {
	// Create a temporary directory structure for testing
	setupTestForms := func(t *testing.T) string {
		tempDir := t.TempDir()
		
		// Create form directories
		commonDir := filepath.Join(tempDir, "modules/rdb/rdb-common-resources/forms")
		hostDir := filepath.Join(tempDir, "modules/rdb/rdb-host-resources/forms")
		sellDir := filepath.Join(tempDir, "modules/rdb/rdb-sell-resources/forms")
		
		os.MkdirAll(commonDir, 0755)
		os.MkdirAll(hostDir, 0755)
		os.MkdirAll(sellDir, 0755)
		
		// Create test form files
		commonForm := `{
			"form": {
				"code": "users",
				"title": "Users"
			},
			"item": {
				"code": "user", 
				"title": "User"
			},
			"edit_fields": {
				"name": {
					"code": "name",
					"title": "Name",
					"type": "text",
					"validation": "required"
				}
			}
		}`
		
		hostForm := `{
			"form": {
				"code": "vms",
				"title": "Virtual Machines"
			},
			"item": {
				"code": "vm",
				"title": "VM"
			},
			"edit_fields": {
				"hostname": {
					"code": "hostname",
					"title": "Host Name",
					"type": "text",
					"validation": "required"
				}
			}
		}`
		
		sellForm := `{
			"form": {
				"code": "products",
				"title": "Products"
			},
			"item": {
				"code": "product",
				"title": "Product"
			},
			"edit_fields": {
				"price": {
					"code": "price",
					"title": "Price",
					"type": "number"
				}
			}
		}`
		
		// Write form files
		os.WriteFile(filepath.Join(commonDir, "users.json"), []byte(commonForm), 0644)
		os.WriteFile(filepath.Join(hostDir, "vms.json"), []byte(hostForm), 0644)
		os.WriteFile(filepath.Join(sellDir, "products.json"), []byte(sellForm), 0644)
		
		// Change working directory to tempDir so the module can find the forms
		oldDir, _ := os.Getwd()
		os.Chdir(tempDir)
		
		t.Cleanup(func() {
			os.Chdir(oldDir)
		})
		
		return tempDir
	}
	
	t.Run("LoadFormDefinitions_Success", func(t *testing.T) {
		setupTestForms(t)
		
		module := NewModule(&api.Client{})
		
		err := module.LoadFormDefinitions()
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		// Check forms were loaded
		if len(module.CommonFormDefinitions) == 0 {
			t.Error("Expected common forms to be loaded")
		}
		
		if len(module.HostFormDefinitions) == 0 {
			t.Error("Expected host forms to be loaded")
		}
		
		if len(module.SellFormDefinitions) == 0 {
			t.Error("Expected sell forms to be loaded")
		}
		
		// Check combined forms
		totalExpected := len(module.CommonFormDefinitions) + len(module.HostFormDefinitions) + len(module.SellFormDefinitions)
		if len(module.FormDefinitions) != totalExpected {
			t.Errorf("Expected %d total forms, got %d", totalExpected, len(module.FormDefinitions))
		}
		
		// Check specific forms exist
		if _, exists := module.CommonFormDefinitions["users"]; !exists {
			t.Error("Users form should be loaded in common forms")
		}
		
		if _, exists := module.HostFormDefinitions["vms"]; !exists {
			t.Error("VMs form should be loaded in host forms")
		}
		
		if _, exists := module.SellFormDefinitions["products"]; !exists {
			t.Error("Products form should be loaded in sell forms")
		}
		
		// Check forms are accessible via combined map
		if _, exists := module.FormDefinitions["users"]; !exists {
			t.Error("Users form should be accessible via combined map")
		}
		
		if _, exists := module.FormDefinitions["vms"]; !exists {
			t.Error("VMs form should be accessible via combined map")
		}
		
		if _, exists := module.FormDefinitions["products"]; !exists {
			t.Error("Products form should be accessible via combined map")
		}
	})
	
	t.Run("LoadFormDefinitions_NonexistentDirectories", func(t *testing.T) {
		module := NewModule(&api.Client{})
		
		// This should handle missing directories gracefully
		err := module.LoadFormDefinitions()
		if err == nil {
			t.Error("Expected error for non-existent directories")
		}
	})
	
	t.Run("LoadFormDefinitions_PartialFailure", func(t *testing.T) {
		tempDir := t.TempDir()
		
		// Create only common forms directory
		commonDir := filepath.Join(tempDir, "modules/rdb/rdb-common-resources/forms")
		os.MkdirAll(commonDir, 0755)
		
		commonForm := `{"form": {"code": "users", "title": "Users"}}`
		os.WriteFile(filepath.Join(commonDir, "users.json"), []byte(commonForm), 0644)
		
		oldDir, _ := os.Getwd()
		os.Chdir(tempDir)
		defer os.Chdir(oldDir)
		
		module := NewModule(&api.Client{})
		
		err := module.LoadFormDefinitions()
		// Should fail because host and sell directories don't exist
		if err == nil {
			t.Error("Expected error when some directories are missing")
		}
	})
}

func testResourceNameMapping(t *testing.T) {
	module := &Module{}
	
	testCases := []struct {
		input    string
		expected string
		desc     string
	}{
		// Prefix removal
		{"host_vms", "vm", "Remove host_ prefix and pluralize"},
		{"common_users", "user", "Remove common_ prefix and pluralize"},
		{"user_companies", "company", "Remove user_ prefix and handle -ies ending"},
		{"raw_data", "data", "Remove raw_ prefix"},
		{"client_services", "client_service", "Keep client_ prefix and pluralize"},
		
		// Pluralization rules
		{"policies", "policy", "Handle -ies to -y"},
		{"processes", "process", "Handle -sses to -ss"},
		{"matches", "match", "Handle -ches to -ch"},
		{"boxes", "box", "Handle -xes to -x"},
		{"knives", "knife", "Handle -ives to -ife"},
		{"wolves", "wolf", "Handle -ves to -f"},
		{"classes", "class", "Handle -es ending"},
		
		// Edge cases
		{"simple", "simple", "No pluralization needed"},
		{"vm_groups", "vm_group", "Compound words"},
		{"ssh_keys", "ssh_key", "Underscore separated"},
		
		// Empty and special cases
		{"", "", "Empty string"},
		{"s", "", "Single character"},
		{"as", "a", "Two characters"},
		{"test_s", "test_", "Edge case with single s"},
	}
	
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			result := module.GetResourceNameFromForm(tc.input)
			if result != tc.expected {
				t.Errorf("GetResourceNameFromForm(%s) = '%s', expected '%s'", tc.input, result, tc.expected)
			}
		})
	}
}

func testAPIEndpointGeneration(t *testing.T) {
	module := &Module{}
	
	testCases := []struct {
		formName string
		expected string
		desc     string
	}{
		{"users", "/api/users", "Simple form"},
		{"host_vms", "/api/host_vms", "Form with prefix"},
		{"client_databases", "/api/client_databases", "Client form"},
		{"vm_images", "/api/vm_images", "Compound name"},
		{"", "/api/", "Empty form name"},
	}
	
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			result := module.GetAPIEndpoint(tc.formName)
			if result != tc.expected {
				t.Errorf("GetAPIEndpoint(%s) = '%s', expected '%s'", tc.formName, result, tc.expected)
			}
		})
	}
}

func testResourceTypeDetection(t *testing.T) {
	module := &Module{
		CommonFormDefinitions: map[string]*parser.FormDefinition{
			"users":      {},
			"roles":      {},
			"companies":  {},
		},
		HostFormDefinitions: map[string]*parser.FormDefinition{
			"vms":        {},
			"databases":  {},
			"networks":   {},
		},
	}
	
	t.Run("GetResourceType_CommonResources", func(t *testing.T) {
		// Test common resources
		if result := module.GetResourceType("user"); result != ResourceTypeCommon {
			t.Errorf("Expected ResourceTypeCommon for user, got %s", result)
		}
		
		if result := module.GetResourceType("role"); result != ResourceTypeCommon {
			t.Errorf("Expected ResourceTypeCommon for role, got %s", result)
		}
		
		if result := module.GetResourceType("company"); result != ResourceTypeCommon {
			t.Errorf("Expected ResourceTypeCommon for company, got %s", result)
		}
	})
	
	t.Run("GetResourceType_HostResources", func(t *testing.T) {
		// Test host resources
		if result := module.GetResourceType("vm"); result != ResourceTypeHost {
			t.Errorf("Expected ResourceTypeHost for vm, got %s", result)
		}
		
		if result := module.GetResourceType("database"); result != ResourceTypeHost {
			t.Errorf("Expected ResourceTypeHost for database, got %s", result)
		}
		
		if result := module.GetResourceType("network"); result != ResourceTypeHost {
			t.Errorf("Expected ResourceTypeHost for network, got %s", result)
		}
	})
	
	t.Run("GetResourceType_UnknownResource", func(t *testing.T) {
		// Unknown resources default to host
		if result := module.GetResourceType("unknown"); result != ResourceTypeHost {
			t.Errorf("Expected ResourceTypeHost for unknown resource, got %s", result)
		}
	})
	
	t.Run("GetResourceType_EmptyString", func(t *testing.T) {
		if result := module.GetResourceType(""); result != ResourceTypeHost {
			t.Errorf("Expected ResourceTypeHost for empty string, got %s", result)
		}
	})
}

func testFormRetrieval(t *testing.T) {
	// Create test form definitions
	userForm := &parser.FormDefinition{
		Form: parser.FormInfo{Code: "users", Title: "Users"},
		Item: parser.ItemInfo{Code: "user", Title: "User"},
	}
	
	vmForm := &parser.FormDefinition{
		Form: parser.FormInfo{Code: "vms", Title: "VMs"},
		Item: parser.ItemInfo{Code: "vm", Title: "VM"},
	}
	
	module := &Module{
		CommonFormDefinitions: map[string]*parser.FormDefinition{
			"users": userForm,
		},
		HostFormDefinitions: map[string]*parser.FormDefinition{
			"vms": vmForm,
		},
		FormDefinitions: map[string]*parser.FormDefinition{
			"users": userForm,
			"vms":   vmForm,
		},
	}
	
	t.Run("GetFormDefinition_Success", func(t *testing.T) {
		// Test existing form
		formDef, err := module.GetFormDefinition("users")
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		
		if formDef != userForm {
			t.Error("Expected correct form definition")
		}
	})
	
	t.Run("GetFormDefinition_NotFound", func(t *testing.T) {
		// Test non-existent form
		_, err := module.GetFormDefinition("nonexistent")
		if err == nil {
			t.Error("Expected error for non-existent form")
		}
		
		expectedError := "form definition not found: nonexistent"
		if !strings.Contains(err.Error(), expectedError) {
			t.Errorf("Expected error message to contain '%s', got '%s'", expectedError, err.Error())
		}
	})
	
	t.Run("GetFormDefinitionByType_Common", func(t *testing.T) {
		formDef, err := module.GetFormDefinitionByType("users", ResourceTypeCommon)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		
		if formDef != userForm {
			t.Error("Expected correct common form definition")
		}
	})
	
	t.Run("GetFormDefinitionByType_Host", func(t *testing.T) {
		formDef, err := module.GetFormDefinitionByType("vms", ResourceTypeHost)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		
		if formDef != vmForm {
			t.Error("Expected correct host form definition")
		}
	})
	
	t.Run("GetFormDefinitionByType_NotFound", func(t *testing.T) {
		_, err := module.GetFormDefinitionByType("nonexistent", ResourceTypeCommon)
		if err == nil {
			t.Error("Expected error for non-existent form")
		}
		
		if !strings.Contains(err.Error(), "form definition not found: nonexistent in common resources") {
			t.Errorf("Expected specific error message, got '%s'", err.Error())
		}
	})
}

func testEdgeCases(t *testing.T) {
	t.Run("GetResourceNames_EmptyModule", func(t *testing.T) {
		module := &Module{
			FormDefinitions: make(map[string]*parser.FormDefinition),
		}
		
		names := module.GetResourceNames()
		if len(names) != 0 {
			t.Errorf("Expected empty slice, got %d items", len(names))
		}
	})
	
	t.Run("GetResourceNames_WithDuplicates", func(t *testing.T) {
		// This tests the deduplication logic
		module := &Module{
			FormDefinitions: map[string]*parser.FormDefinition{
				"vms":        {},
				"client_vms": {}, // Both map to "vm" or "client_vm"
				"host_vms":   {},
			},
		}
		
		names := module.GetResourceNames()
		
		// Should contain unique names only
		nameMap := make(map[string]bool)
		for _, name := range names {
			if nameMap[name] {
				t.Errorf("Duplicate resource name found: %s", name)
			}
			nameMap[name] = true
		}
	})
	
	t.Run("GetCommonResourceNames_Empty", func(t *testing.T) {
		module := &Module{
			CommonFormDefinitions: make(map[string]*parser.FormDefinition),
		}
		
		names := module.GetCommonResourceNames()
		if len(names) != 0 {
			t.Errorf("Expected empty slice, got %d items", len(names))
		}
	})
	
	t.Run("GetHostResourceNames_Empty", func(t *testing.T) {
		module := &Module{
			HostFormDefinitions: make(map[string]*parser.FormDefinition),
		}
		
		names := module.GetHostResourceNames()
		if len(names) != 0 {
			t.Errorf("Expected empty slice, got %d items", len(names))
		}
	})
	
	t.Run("GetFormNameFromResource_NotFound", func(t *testing.T) {
		module := &Module{
			FormDefinitions: map[string]*parser.FormDefinition{
				"users": {},
			},
		}
		
		result := module.GetFormNameFromResource("nonexistent")
		if result != "nonexistent" {
			t.Errorf("Expected fallback to input name, got '%s'", result)
		}
	})
	
	t.Run("GetFormNameFromResource_Found", func(t *testing.T) {
		module := &Module{
			FormDefinitions: map[string]*parser.FormDefinition{
				"users": {},
			},
		}
		
		result := module.GetFormNameFromResource("user")
		if result != "users" {
			t.Errorf("Expected 'users', got '%s'", result)
		}
	})
}

func testErrorConditions(t *testing.T) {
	t.Run("ResourceNameMapping_ErrorScenarios", func(t *testing.T) {
		module := &Module{
			CommonFormDefinitions: map[string]*parser.FormDefinition{
				"invalid-form": {}, // Form that doesn't map well
			},
			HostFormDefinitions: map[string]*parser.FormDefinition{},
			SellFormDefinitions: map[string]*parser.FormDefinition{},
			FormDefinitions: map[string]*parser.FormDefinition{
				"invalid-form": {},
			},
		}
		
		// Test error scenarios
		names := module.GetResourceNames()
		if len(names) == 0 {
			t.Error("Should handle invalid form names gracefully")
		}
		
		// Test error recovery
		resourceName := module.GetResourceNameFromForm("invalid-form")
		if resourceName == "" {
			t.Error("Should return some value even for invalid forms")
		}
	})
	
	t.Run("FormDefinition_NilHandling", func(t *testing.T) {
		module := &Module{
			FormDefinitions: map[string]*parser.FormDefinition{
				"nil-form": nil, // Nil form definition
			},
		}
		
		// This should return the nil form definition, which is valid behavior
		formDef, err := module.GetFormDefinition("nil-form")
		if err != nil {
			t.Errorf("Should be able to retrieve nil form definitions: %v", err)
		}
		if formDef != nil {
			t.Error("Expected nil form definition")
		}
	})
	
	t.Run("Resource_NameGeneration_Stress", func(t *testing.T) {
		module := &Module{}
		
		// Test with many forms to ensure no performance issues
		stressTestForms := make([]string, 1000)
		for i := 0; i < 1000; i++ {
			stressTestForms[i] = fmt.Sprintf("test_form_%d_items", i)
		}
		
		// This should complete without hanging
		for _, formName := range stressTestForms {
			result := module.GetResourceNameFromForm(formName)
			if result == "" {
				t.Errorf("Empty result for form %s", formName)
			}
		}
	})
}