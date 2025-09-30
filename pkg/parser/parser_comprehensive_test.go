package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestParser_ComprehensiveScenarios covers all parsing functionality with edge cases
func TestParser_ComprehensiveScenarios(t *testing.T) {
	t.Run("Form Loading", func(t *testing.T) {
		testFormLoading(t)
	})
	
	t.Run("JSON Parsing", func(t *testing.T) {
		testJSONParsing(t)
	})
	
	t.Run("Field Processing", func(t *testing.T) {
		testFieldProcessing(t)
	})
	
	t.Run("Action Processing", func(t *testing.T) {
		testActionProcessing(t)
	})
	
	t.Run("Form Inheritance", func(t *testing.T) {
		testFormInheritance(t)
	})
	
	t.Run("Validation Processing", func(t *testing.T) {
		testValidationProcessing(t)
	})
	
	t.Run("Edge Cases", func(t *testing.T) {
		testEdgeCases(t)
	})
	
	t.Run("Error Conditions", func(t *testing.T) {
		testErrorConditions(t)
	})
}

func testFormLoading(t *testing.T) {
	t.Run("LoadFormDefinition_ValidJSON", func(t *testing.T) {
		tempDir := t.TempDir()
		
		validJSON := `{
			"form": {
				"code": "test_users",
				"title": "Test Users",
				"description": "User management form"
			},
			"item": {
				"code": "test_user",
				"title": "Test User"
			},
			"edit_fields": {
				"name": {
					"code": "name",
					"title": "Full Name",
					"type": "text",
					"validation": "required"
				},
				"email": {
					"code": "email",
					"title": "Email Address",
					"type": "email",
					"validation": "required"
				},
				"age": {
					"code": "age",
					"title": "Age",
					"type": "number",
					"validation": "min:18,max:120"
				},
				"active": {
					"code": "active",
					"title": "Active Status",
					"type": "checkbox",
					"default_value": "1"
				}
			},
			"filter_fields": {
				"name": {
					"code": "name",
					"title": "Name",
					"type": "text"
				},
				"active": {
					"code": "active",
					"title": "Active",
					"type": "checkbox"
				}
			},
			"actions": {
				"activate": {
					"code": "activate",
					"title": "Activate User",
					"type": "api"
				},
				"deactivate": {
					"code": "deactivate",
					"title": "Deactivate User",
					"type": "confirm_api",
					"confirm_string": "DEACTIVATE"
				}
			}
		}`
		
		formPath := filepath.Join(tempDir, "test_users.json")
		err := os.WriteFile(formPath, []byte(validJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		formDef, err := LoadFormDefinition(formPath)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		// Verify form info
		if formDef.Form.Code != "test_users" {
			t.Errorf("Expected form code 'test_users', got '%s'", formDef.Form.Code)
		}
		
		if formDef.Form.Title != "Test Users" {
			t.Errorf("Expected form title 'Test Users', got '%s'", formDef.Form.Title)
		}
		
		// Verify item info
		if formDef.Item.Code != "test_user" {
			t.Errorf("Expected item code 'test_user', got '%s'", formDef.Item.Code)
		}
		
		// Verify fields were loaded
		if len(formDef.EditFields) != 4 {
			t.Errorf("Expected 4 edit fields, got %d", len(formDef.EditFields))
		}
		
		if len(formDef.FilterFields) != 2 {
			t.Errorf("Expected 2 filter fields, got %d", len(formDef.FilterFields))
		}
		
		// Verify specific fields
		nameField, exists := formDef.EditFields["name"]
		if !exists {
			t.Error("Name field should exist")
		} else {
			if nameField.Type != "text" {
				t.Errorf("Expected name field type 'text', got '%s'", nameField.Type)
			}
			if nameField.Validation != "required" {
				t.Errorf("Expected name field validation 'required', got '%s'", nameField.Validation)
			}
		}
		
		// Verify actions were loaded
		actions := formDef.GetActions()
		if len(actions) != 2 {
			t.Errorf("Expected 2 actions, got %d", len(actions))
		}
		
		activateAction, exists := actions["activate"]
		if !exists {
			t.Error("Activate action should exist")
		} else {
			if activateAction.Type != "api" {
				t.Errorf("Expected activate action type 'api', got '%s'", activateAction.Type)
			}
		}
	})
	
	t.Run("LoadAllFormDefinitions_ValidDirectory", func(t *testing.T) {
		tempDir := t.TempDir()
		
		// Create multiple form files
		forms := map[string]string{
			"users.json": `{
				"form": {"code": "users", "title": "Users"},
				"item": {"code": "user", "title": "User"},
				"edit_fields": {"name": {"code": "name", "title": "Name", "type": "text"}}
			}`,
			"roles.json": `{
				"form": {"code": "roles", "title": "Roles"},
				"item": {"code": "role", "title": "Role"},
				"edit_fields": {"name": {"code": "name", "title": "Role Name", "type": "text"}}
			}`,
			"companies.json": `{
				"form": {"code": "companies", "title": "Companies"},
				"item": {"code": "company", "title": "Company"},
				"edit_fields": {"name": {"code": "name", "title": "Company Name", "type": "text"}}
			}`,
		}
		
		for filename, content := range forms {
			err := os.WriteFile(filepath.Join(tempDir, filename), []byte(content), 0644)
			if err != nil {
				t.Fatalf("Failed to write test file %s: %v", filename, err)
			}
		}
		
		formDefs, err := LoadAllFormDefinitions(tempDir)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		if len(formDefs) != 3 {
			t.Errorf("Expected 3 form definitions, got %d", len(formDefs))
		}
		
		// Verify all forms were loaded
		expectedForms := []string{"users", "roles", "companies"}
		for _, formName := range expectedForms {
			if _, exists := formDefs[formName]; !exists {
				t.Errorf("Form '%s' should be loaded", formName)
			}
		}
	})
	
	t.Run("LoadFormDefinition_NonExistentFile", func(t *testing.T) {
		_, err := LoadFormDefinition("/nonexistent/path/file.json")
		if err == nil {
			t.Error("Expected error for non-existent file")
		}
	})
	
	t.Run("LoadAllFormDefinitions_NonExistentDirectory", func(t *testing.T) {
		_, err := LoadAllFormDefinitions("/nonexistent/directory")
		if err == nil {
			t.Error("Expected error for non-existent directory")
		}
	})
}

func testJSONParsing(t *testing.T) {
	t.Run("ParseJSON_MalformedJSON", func(t *testing.T) {
		tempDir := t.TempDir()
		
		malformedJSON := `{
			"form": {
				"code": "test",
				"title": "Test"
			},
			"invalid": json syntax here
		}`
		
		formPath := filepath.Join(tempDir, "malformed.json")
		err := os.WriteFile(formPath, []byte(malformedJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		_, err = LoadFormDefinition(formPath)
		if err == nil {
			t.Error("Expected error for malformed JSON")
		}
		
		if !strings.Contains(err.Error(), "failed to parse JSON") {
			t.Errorf("Expected JSON parse error, got: %v", err)
		}
	})
	
	t.Run("ParseJSON_EmptyFile", func(t *testing.T) {
		tempDir := t.TempDir()
		
		formPath := filepath.Join(tempDir, "empty.json")
		err := os.WriteFile(formPath, []byte(""), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		_, err = LoadFormDefinition(formPath)
		if err == nil {
			t.Error("Expected error for empty JSON file")
		}
	})
	
	t.Run("ParseJSON_MinimalValidForm", func(t *testing.T) {
		tempDir := t.TempDir()
		
		minimalJSON := `{
			"form": {
				"code": "minimal",
				"title": "Minimal Form"
			},
			"item": {
				"code": "minimal_item",
				"title": "Minimal Item"
			}
		}`
		
		formPath := filepath.Join(tempDir, "minimal.json")
		err := os.WriteFile(formPath, []byte(minimalJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		formDef, err := LoadFormDefinition(formPath)
		if err != nil {
			t.Fatalf("Expected no error for minimal valid form, got %v", err)
		}
		
		if formDef.Form.Code != "minimal" {
			t.Error("Minimal form should parse correctly")
		}
		
		// Should handle missing sections gracefully
		if formDef.EditFields == nil {
			t.Error("EditFields should be initialized even if empty")
		}
		
		if formDef.FilterFields == nil {
			t.Error("FilterFields should be initialized even if empty")
		}
	})
	
	t.Run("ParseJSON_UnicodeContent", func(t *testing.T) {
		tempDir := t.TempDir()
		
		unicodeJSON := `{
			"form": {
				"code": "unicode_test",
				"title": "Unicode测试表单🚀",
				"description": "Form with 中文 and émojis 🎉"
			},
			"item": {
				"code": "unicode_item",
				"title": "Unicode项目"
			},
			"edit_fields": {
				"名称": {
					"code": "name_cn",
					"title": "姓名",
					"type": "text"
				}
			}
		}`
		
		formPath := filepath.Join(tempDir, "unicode.json")
		err := os.WriteFile(formPath, []byte(unicodeJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		formDef, err := LoadFormDefinition(formPath)
		if err != nil {
			t.Fatalf("Expected no error for unicode content, got %v", err)
		}
		
		if formDef.Form.Title != "Unicode测试表单🚀" {
			t.Error("Unicode content should be preserved")
		}
	})
}

func testFieldProcessing(t *testing.T) {
	t.Run("Field_AllTypes", func(t *testing.T) {
		tempDir := t.TempDir()
		
		allFieldTypesJSON := `{
			"form": {"code": "all_types", "title": "All Field Types"},
			"item": {"code": "item", "title": "Item"},
			"edit_fields": {
				"text_field": {"code": "text_field", "title": "Text", "type": "text"},
				"textarea_field": {"code": "textarea_field", "title": "Textarea", "type": "textarea"},
				"email_field": {"code": "email_field", "title": "Email", "type": "email"},
				"url_field": {"code": "url_field", "title": "URL", "type": "url"},
				"number_field": {"code": "number_field", "title": "Number", "type": "number"},
				"checkbox_field": {"code": "checkbox_field", "title": "Checkbox", "type": "checkbox"},
				"select_field": {"code": "select_field", "title": "Select", "type": "select"},
				"dependentselect_field": {"code": "dependentselect_field", "title": "Dependent Select", "type": "dependentselect"},
				"unknown_field": {"code": "unknown_field", "title": "Unknown", "type": "unknown_type"}
			}
		}`
		
		formPath := filepath.Join(tempDir, "all_types.json")
		err := os.WriteFile(formPath, []byte(allFieldTypesJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		formDef, err := LoadFormDefinition(formPath)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		// Check all field types are handled
		expectedTypes := []string{"text", "textarea", "email", "url", "number", "checkbox", "select", "dependentselect", "unknown_type"}
		
		for _, expectedType := range expectedTypes {
			found := false
			for _, field := range formDef.EditFields {
				if field.Type == expectedType {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("Field type '%s' not found", expectedType)
			}
		}
	})
	
	t.Run("Field_ValidationRules", func(t *testing.T) {
		tempDir := t.TempDir()
		
		validationJSON := `{
			"form": {"code": "validation_test", "title": "Validation Test"},
			"item": {"code": "item", "title": "Item"},
			"edit_fields": {
				"required_field": {"code": "required_field", "title": "Required", "type": "text", "validation": "required"},
				"min_max_field": {"code": "min_max_field", "title": "Min Max", "type": "number", "validation": "min:1,max:100"},
				"complex_validation": {"code": "complex_validation", "title": "Complex", "type": "text", "validation": "required,min:3,max:50"},
				"no_validation": {"code": "no_validation", "title": "No Validation", "type": "text", "validation": ""},
				"regex_validation": {"code": "regex_validation", "title": "Regex", "type": "text", "validation": "pattern:^[a-zA-Z0-9]+$"}
			}
		}`
		
		formPath := filepath.Join(tempDir, "validation.json")
		err := os.WriteFile(formPath, []byte(validationJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		formDef, err := LoadFormDefinition(formPath)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		// Check validation rules are preserved
		requiredField := formDef.EditFields["required_field"]
		if requiredField.Validation != "required" {
			t.Errorf("Expected 'required' validation, got '%s'", requiredField.Validation)
		}
		
		minMaxField := formDef.EditFields["min_max_field"]
		if minMaxField.Validation != "min:1,max:100" {
			t.Errorf("Expected min/max validation, got '%s'", minMaxField.Validation)
		}
		
		complexField := formDef.EditFields["complex_validation"]
		if complexField.Validation != "required,min:3,max:50" {
			t.Errorf("Expected complex validation, got '%s'", complexField.Validation)
		}
	})
	
	t.Run("Field_DefaultValues", func(t *testing.T) {
		tempDir := t.TempDir()
		
		defaultValuesJSON := `{
			"form": {"code": "defaults", "title": "Default Values"},
			"item": {"code": "item", "title": "Item"},
			"edit_fields": {
				"text_default": {"code": "text_default", "title": "Text Default", "type": "text", "default_value": "default text"},
				"number_default": {"code": "number_default", "title": "Number Default", "type": "number", "default_value": "42"},
				"checkbox_default": {"code": "checkbox_default", "title": "Checkbox Default", "type": "checkbox", "default_value": "1"},
				"no_default": {"code": "no_default", "title": "No Default", "type": "text"}
			}
		}`
		
		formPath := filepath.Join(tempDir, "defaults.json")
		err := os.WriteFile(formPath, []byte(defaultValuesJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		formDef, err := LoadFormDefinition(formPath)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		// Check default values are preserved
		textDefault := formDef.EditFields["text_default"]
		if textDefault.DefaultValue != "default text" {
			t.Errorf("Expected 'default text', got '%s'", textDefault.DefaultValue)
		}
		
		numberDefault := formDef.EditFields["number_default"]
		if numberDefault.DefaultValue != "42" {
			t.Errorf("Expected '42', got '%s'", numberDefault.DefaultValue)
		}
		
		checkboxDefault := formDef.EditFields["checkbox_default"]
		if checkboxDefault.DefaultValue != "1" {
			t.Errorf("Expected '1', got '%s'", checkboxDefault.DefaultValue)
		}
	})
}

func testActionProcessing(t *testing.T) {
	t.Run("Actions_AllTypes", func(t *testing.T) {
		tempDir := t.TempDir()
		
		actionsJSON := `{
			"form": {"code": "actions_test", "title": "Actions Test"},
			"item": {"code": "item", "title": "Item"},
			"actions": {
				"simple_api": {
					"code": "simple_api",
					"title": "Simple API Action",
					"type": "api"
				},
				"confirm_api": {
					"code": "confirm_api",
					"title": "Confirm API Action",
					"type": "confirm_api",
					"confirm_string": "CONFIRM"
				},
				"form_action": {
					"code": "form_action",
					"title": "Form Action",
					"type": "form"
				},
				"custom_function": {
					"code": "custom_function",
					"title": "Custom Function",
					"type": "api",
					"api_function": "custom_endpoint"
				}
			}
		}`
		
		formPath := filepath.Join(tempDir, "actions.json")
		err := os.WriteFile(formPath, []byte(actionsJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		formDef, err := LoadFormDefinition(formPath)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		actions := formDef.GetActions()
		if len(actions) != 4 {
			t.Errorf("Expected 4 actions, got %d", len(actions))
		}
		
		// Check specific action properties
		confirmAction := actions["confirm_api"]
		if confirmAction.ConfirmString != "CONFIRM" {
			t.Errorf("Expected confirm string 'CONFIRM', got '%s'", confirmAction.ConfirmString)
		}
		
		customAction := actions["custom_function"]
		if customAction.APIFunction != "custom_endpoint" {
			t.Errorf("Expected API function 'custom_endpoint', got '%s'", customAction.APIFunction)
		}
	})
	
	t.Run("Actions_EmptyActions", func(t *testing.T) {
		tempDir := t.TempDir()
		
		noActionsJSON := `{
			"form": {"code": "no_actions", "title": "No Actions"},
			"item": {"code": "item", "title": "Item"}
		}`
		
		formPath := filepath.Join(tempDir, "no_actions.json")
		err := os.WriteFile(formPath, []byte(noActionsJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		formDef, err := LoadFormDefinition(formPath)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		actions := formDef.GetActions()
		if len(actions) != 0 {
			t.Errorf("Expected 0 actions for form without actions, got %d", len(actions))
		}
	})
}

func testFormInheritance(t *testing.T) {
	// Note: This tests the form structure that supports inheritance
	// The actual inheritance logic would be in a separate function
	
	t.Run("Form_InheritanceStructure", func(t *testing.T) {
		tempDir := t.TempDir()
		
		// Parent form
		parentJSON := `{
			"form": {"code": "parent_form", "title": "Parent Form"},
			"item": {"code": "parent_item", "title": "Parent Item"},
			"edit_fields": {
				"base_field": {"code": "base_field", "title": "Base Field", "type": "text"}
			}
		}`
		
		// Child form that could inherit from parent
		childJSON := `{
			"form": {"code": "child_form", "title": "Child Form"},
			"item": {"code": "child_item", "title": "Child Item"},
			"parent_form": "parent_form",
			"edit_fields": {
				"child_field": {"code": "child_field", "title": "Child Field", "type": "text"}
			}
		}`
		
		parentPath := filepath.Join(tempDir, "parent.json")
		err := os.WriteFile(parentPath, []byte(parentJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write parent file: %v", err)
		}
		
		childPath := filepath.Join(tempDir, "child.json")
		err = os.WriteFile(childPath, []byte(childJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write child file: %v", err)
		}
		
		// Load both forms
		parentDef, err := LoadFormDefinition(parentPath)
		if err != nil {
			t.Fatalf("Expected no error loading parent, got %v", err)
		}
		
		childDef, err := LoadFormDefinition(childPath)
		if err != nil {
			t.Fatalf("Expected no error loading child, got %v", err)
		}
		
		// Verify structure supports inheritance
		if parentDef.Form.Code != "parent_form" {
			t.Error("Parent form should load correctly")
		}
		
		if childDef.Form.Code != "child_form" {
			t.Error("Child form should load correctly")
		}
		
		// Check that parent reference is preserved in raw data
		// (The actual inheritance logic would process this)
		var childRaw map[string]interface{}
		childFile, _ := os.ReadFile(childPath)
		json.Unmarshal(childFile, &childRaw)
		
		if childRaw["parent_form"] != "parent_form" {
			t.Error("Parent reference should be preserved in raw form data")
		}
	})

	t.Run("AutomaticInheritance_ClientPrefix", func(t *testing.T) {
		// Create test forms with automatic inheritance
		parentForm := &FormDefinition{
			Form: FormInfo{Code: "vms", Title: "VMs"},
			Item: ItemInfo{Code: "vm", Title: "VM"},
			EditFields: map[string]Field{
				"hostname": {Code: "hostname", Title: "Hostname", Type: "text"},
				"active":   {Code: "active", Title: "Active", Type: "checkbox"},
			},
			Actions: map[string]interface{}{
				"start": map[string]interface{}{"code": "start", "title": "Start"},
				"stop":  map[string]interface{}{"code": "stop", "title": "Stop"},
			},
		}

		childForm := &FormDefinition{
			Form: FormInfo{Code: "client_vms", Title: "Client VMs"},
			Item: ItemInfo{Code: "client_vm", Title: "Client VM"},
			EditFields: map[string]Field{
				"hostname": {Code: "hostname", Title: "Hostname", CreateOnly: 1},
				"active":   Field{}, // null field - should be removed
			},
			Actions: map[string]interface{}{
				"start": nil, // Remove start action
			},
		}

		forms := map[string]*FormDefinition{
			"vms":        parentForm,
			"client_vms": childForm,
		}

		// Apply automatic inheritance
		result := applyFormInheritance(forms)

		// Verify inheritance was applied
		inherited := result["client_vms"]
		if inherited == nil {
			t.Fatal("Expected inherited form to exist")
		}

		// Check that hostname field was merged (child override)
		if hostnameField, exists := inherited.EditFields["hostname"]; exists {
			if hostnameField.CreateOnly != 1 {
				t.Error("Expected hostname field to have CreateOnly=1 from child")
			}
		} else {
			t.Error("Expected hostname field to exist in inherited form")
		}

		// Check that active field was removed (null in child)
		if _, exists := inherited.EditFields["active"]; exists {
			t.Error("Expected active field to be removed (was null in child)")
		}

		// Check that stop action exists (from parent, not removed in child)
		actions := inherited.GetActions()
		if _, exists := actions["stop"]; !exists {
			t.Error("Expected stop action to be inherited from parent")
		}

		// Check that start action was removed (null in child)
		if _, exists := actions["start"]; exists {
			t.Error("Expected start action to be removed (was null in child)")
		}
	})

	t.Run("AutomaticInheritance_UserPrefix", func(t *testing.T) {
		forms := map[string]*FormDefinition{
			"resources": {
				Form: FormInfo{Code: "resources"},
				EditFields: map[string]Field{
					"name": {Code: "name", Title: "Name"},
				},
			},
			"user_resources": {
				Form: FormInfo{Code: "user_resources"},
				EditFields: map[string]Field{},
			},
		}

		result := applyFormInheritance(forms)
		inherited := result["user_resources"]

		if _, exists := inherited.EditFields["name"]; !exists {
			t.Error("Expected user_* form to inherit from parent")
		}
	})

	t.Run("AutomaticInheritance_ExternalPrefix", func(t *testing.T) {
		forms := map[string]*FormDefinition{
			"vms": {
				Form: FormInfo{Code: "vms"},
				EditFields: map[string]Field{
					"hostname": {Code: "hostname", Title: "Hostname"},
				},
			},
			"external_vms": {
				Form: FormInfo{Code: "external_vms"},
				EditFields: map[string]Field{},
			},
		}

		result := applyFormInheritance(forms)
		inherited := result["external_vms"]

		if _, exists := inherited.EditFields["hostname"]; !exists {
			t.Error("Expected external_* form to inherit from parent")
		}
	})

	t.Run("AutomaticInheritance_NoParent", func(t *testing.T) {
		// Child form without parent should not crash
		forms := map[string]*FormDefinition{
			"client_orphan": {
				Form: FormInfo{Code: "client_orphan"},
				EditFields: map[string]Field{
					"field1": {Code: "field1"},
				},
			},
		}

		// Should not panic
		result := applyFormInheritance(forms)

		// Form should still exist unchanged
		if orphan := result["client_orphan"]; orphan == nil {
			t.Error("Expected orphan form to still exist")
		} else if len(orphan.EditFields) != 1 {
			t.Error("Expected orphan form to be unchanged")
		}
	})
}

func testValidationProcessing(t *testing.T) {
	t.Run("ValidationRules_Parsing", func(t *testing.T) {
		testCases := []struct {
			validation string
			expected   string
			desc       string
		}{
			{"required", "required", "Simple required validation"},
			{"min:5,max:50", "min:5,max:50", "Min/max validation"},
			{"required,min:1", "required,min:1", "Multiple validation rules"},
			{"pattern:^[a-z]+$", "pattern:^[a-z]+$", "Regex pattern validation"},
			{"", "", "Empty validation"},
			{"custom:value", "custom:value", "Custom validation rule"},
		}
		
		for _, tc := range testCases {
			t.Run(tc.desc, func(t *testing.T) {
				tempDir := t.TempDir()
				
				formJSON := fmt.Sprintf(`{
					"form": {"code": "validation_test", "title": "Validation Test"},
					"item": {"code": "item", "title": "Item"},
					"edit_fields": {
						"test_field": {
							"code": "test_field",
							"title": "Test Field",
							"type": "text",
							"validation": "%s"
						}
					}
				}`, tc.validation)
				
				formPath := filepath.Join(tempDir, "validation_test.json")
				err := os.WriteFile(formPath, []byte(formJSON), 0644)
				if err != nil {
					t.Fatalf("Failed to write test file: %v", err)
				}
				
				formDef, err := LoadFormDefinition(formPath)
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}
				
				testField := formDef.EditFields["test_field"]
				if testField.Validation != tc.expected {
					t.Errorf("Expected validation '%s', got '%s'", tc.expected, testField.Validation)
				}
			})
		}
	})
}

func testEdgeCases(t *testing.T) {
	t.Run("Large_FormDefinition", func(t *testing.T) {
		tempDir := t.TempDir()
		
		// Create a form with many fields
		editFields := make(map[string]interface{})
		for i := 0; i < 100; i++ {
			fieldName := fmt.Sprintf("field_%d", i)
			editFields[fieldName] = map[string]interface{}{
				"code":  fieldName,
				"title": fmt.Sprintf("Field %d", i),
				"type":  "text",
			}
		}
		
		largeForm := map[string]interface{}{
			"form": map[string]string{
				"code":  "large_form",
				"title": "Large Form",
			},
			"item": map[string]string{
				"code":  "large_item",
				"title": "Large Item",
			},
			"edit_fields": editFields,
		}
		
		jsonData, _ := json.Marshal(largeForm)
		formPath := filepath.Join(tempDir, "large.json")
		err := os.WriteFile(formPath, jsonData, 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		formDef, err := LoadFormDefinition(formPath)
		if err != nil {
			t.Fatalf("Expected no error for large form, got %v", err)
		}
		
		if len(formDef.EditFields) != 100 {
			t.Errorf("Expected 100 fields, got %d", len(formDef.EditFields))
		}
	})
	
	t.Run("Special_Characters_InFieldNames", func(t *testing.T) {
		tempDir := t.TempDir()
		
		specialJSON := `{
			"form": {"code": "special_chars", "title": "Special Characters"},
			"item": {"code": "item", "title": "Item"},
			"edit_fields": {
				"field-with-dashes": {"code": "field-with-dashes", "title": "Dashes", "type": "text"},
				"field_with_underscores": {"code": "field_with_underscores", "title": "Underscores", "type": "text"},
				"field.with.dots": {"code": "field.with.dots", "title": "Dots", "type": "text"},
				"field@with@symbols": {"code": "field@with@symbols", "title": "Symbols", "type": "text"}
			}
		}`
		
		formPath := filepath.Join(tempDir, "special.json")
		err := os.WriteFile(formPath, []byte(specialJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		formDef, err := LoadFormDefinition(formPath)
		if err != nil {
			t.Fatalf("Expected no error for special characters, got %v", err)
		}
		
		expectedFields := []string{"field-with-dashes", "field_with_underscores", "field.with.dots", "field@with@symbols"}
		for _, fieldName := range expectedFields {
			if _, exists := formDef.EditFields[fieldName]; !exists {
				t.Errorf("Field '%s' should exist", fieldName)
			}
		}
	})
	
	t.Run("Nested_JSON_Structures", func(t *testing.T) {
		tempDir := t.TempDir()
		
		nestedJSON := `{
			"form": {"code": "nested", "title": "Nested"},
			"item": {"code": "item", "title": "Item"},
			"edit_fields": {
				"nested_field": {
					"code": "nested_field",
					"title": "Nested Field",
					"type": "select",
					"options": {
						"option1": {"value": "1", "label": "Option 1"},
						"option2": {"value": "2", "label": "Option 2"}
					}
				}
			}
		}`
		
		formPath := filepath.Join(tempDir, "nested.json")
		err := os.WriteFile(formPath, []byte(nestedJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		formDef, err := LoadFormDefinition(formPath)
		if err != nil {
			t.Fatalf("Expected no error for nested JSON, got %v", err)
		}
		
		// Check that the field was parsed
		nestedField := formDef.EditFields["nested_field"]
		if nestedField.Type != "select" {
			t.Errorf("Expected select type, got '%s'", nestedField.Type)
		}
	})
}

func testErrorConditions(t *testing.T) {
	t.Run("File_PermissionDenied", func(t *testing.T) {
		// Create a file with no read permissions
		tempDir := t.TempDir()
		formPath := filepath.Join(tempDir, "no_read.json")
		
		validJSON := `{"form": {"code": "test", "title": "Test"}}`
		err := os.WriteFile(formPath, []byte(validJSON), 0000) // No permissions
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		// Try to restore some permissions for cleanup
		defer os.Chmod(formPath, 0644)
		
		_, err = LoadFormDefinition(formPath)
		if err == nil {
			t.Error("Expected error for permission denied")
		}
	})
	
	t.Run("Invalid_FormStructure", func(t *testing.T) {
		tempDir := t.TempDir()
		
		invalidStructures := []struct {
			name string
			json string
		}{
			{
				"missing_form_section",
				`{"item": {"code": "item", "title": "Item"}}`,
			},
			{
				"missing_item_section",
				`{"form": {"code": "form", "title": "Form"}}`,
			},
			{
				"invalid_field_structure",
				`{
					"form": {"code": "test", "title": "Test"},
					"item": {"code": "item", "title": "Item"},
					"edit_fields": "invalid_structure"
				}`,
			},
		}
		
		for _, test := range invalidStructures {
			t.Run(test.name, func(t *testing.T) {
				formPath := filepath.Join(tempDir, test.name+".json")
				err := os.WriteFile(formPath, []byte(test.json), 0644)
				if err != nil {
					t.Fatalf("Failed to write test file: %v", err)
				}
				
				// Should still load but may have missing sections
				formDef, err := LoadFormDefinition(formPath)
				if err != nil {
					// Some invalid structures might cause parse errors
					return
				}
				
				// Check that missing sections are handled gracefully
				if test.name == "missing_form_section" && formDef.Form.Code != "" {
					t.Error("Form section should be empty for missing form section")
				}
			})
		}
	})
	
	t.Run("Concurrent_FileLoading", func(t *testing.T) {
		tempDir := t.TempDir()
		
		// Create test file
		validJSON := `{"form": {"code": "concurrent", "title": "Concurrent"}, "item": {"code": "item", "title": "Item"}}`
		formPath := filepath.Join(tempDir, "concurrent.json")
		err := os.WriteFile(formPath, []byte(validJSON), 0644)
		if err != nil {
			t.Fatalf("Failed to write test file: %v", err)
		}
		
		// Try loading the same file concurrently
		errChan := make(chan error, 10)
		for i := 0; i < 10; i++ {
			go func() {
				_, err := LoadFormDefinition(formPath)
				errChan <- err
			}()
		}
		
		// Check all concurrent loads succeeded
		for i := 0; i < 10; i++ {
			if err := <-errChan; err != nil {
				t.Errorf("Concurrent load failed: %v", err)
			}
		}
	})
}