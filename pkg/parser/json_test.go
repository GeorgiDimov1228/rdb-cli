package parser

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Test helper to create a temporary JSON file
func createTestJSONFile(t *testing.T, content string) string {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "test.json")
	
	err := os.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	
	return filePath
}

// Test helper to create a test form definition JSON
func getTestFormDefinitionJSON() string {
	return `{
		"form": {
			"code": "users",
			"title": "Users",
			"title_bg": "primary"
		},
		"item": {
			"code": "user",
			"title": "User",
			"title_bg": "info"
		},
		"templates": {
			"form": "form_template",
			"item": "item_template",
			"item_edit": "edit_template",
			"item_view": "view_template"
		},
		"urls": {
			"base": "/api/users"
		},
		"model": {
			"model_name": "User",
			"user_model": "UserModel",
			"foreign_key": "user_id",
			"service": "UserService",
			"uuid": 1,
			"source_domain": 1,
			"export_id": "user_export",
			"export_fields": ["name", "email"]
		},
		"edit_fields": {
			"name": {
				"code": "name",
				"title": "Name",
				"type": "text",
				"validation": "required|min:3"
			},
			"email": {
				"code": "email",
				"title": "Email",
				"type": "email",
				"validation": "required"
			},
			"age": {
				"code": "age",
				"title": "Age",
				"type": "number",
				"validation": "min:18"
			}
		},
		"list_fields": {
			"name": {
				"code": "name",
				"title": "Name",
				"type": "text"
			}
		},
		"view_fields": {
			"name": {
				"code": "name",
				"title": "Name",
				"type": "text"
			}
		},
		"filter_fields": {
			"name": {
				"code": "name",
				"title": "Name",
				"type": "text"
			}
		},
		"actions": {
			"delete": {
				"code": "delete",
				"title": "Delete",
				"type": "danger",
				"api_function": "deleteUser",
				"confirm_string": "Are you sure?"
			}
		},
		"quick_fields": {
			"status": {
				"code": "status",
				"default_value": "active",
				"required": true
			}
		},
		"form_page": 1,
		"form_limit": 10,
		"order": "name"
	}`
}

func TestLoadFormDefinition_ValidFile(t *testing.T) {
	filePath := createTestJSONFile(t, getTestFormDefinitionJSON())
	
	formDef, err := LoadFormDefinition(filePath)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	
	if formDef == nil {
		t.Fatal("Expected form definition, got nil")
	}
	
	// Verify basic structure
	if formDef.Form.Code != "users" {
		t.Errorf("Expected form code 'users', got '%s'", formDef.Form.Code)
	}
	
	if formDef.Item.Code != "user" {
		t.Errorf("Expected item code 'user', got '%s'", formDef.Item.Code)
	}
	
	if formDef.URLs.Base != "/api/users" {
		t.Errorf("Expected URL base '/api/users', got '%s'", formDef.URLs.Base)
	}
	
	// Verify fields are loaded
	if len(formDef.EditFields) != 3 {
		t.Errorf("Expected 3 edit fields, got %d", len(formDef.EditFields))
	}
	
	nameField, exists := formDef.EditFields["name"]
	if !exists {
		t.Error("Expected 'name' field to exist")
	} else {
		if nameField.Type != "text" {
			t.Errorf("Expected name field type 'text', got '%s'", nameField.Type)
		}
		if nameField.Validation != "required|min:3" {
			t.Errorf("Expected name field validation 'required|min:3', got '%s'", nameField.Validation)
		}
	}
}

func TestLoadFormDefinition_FileNotFound(t *testing.T) {
	_, err := LoadFormDefinition("/nonexistent/file.json")
	
	if err == nil {
		t.Error("Expected error for nonexistent file")
	}
	
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Expected file not found error, got: %v", err)
	}
}

func TestLoadFormDefinition_InvalidJSON(t *testing.T) {
	filePath := createTestJSONFile(t, `{"invalid": json}`)
	
	_, err := LoadFormDefinition(filePath)
	
	if err == nil {
		t.Error("Expected error for invalid JSON")
	}
	
	if _, ok := err.(*json.SyntaxError); !ok {
		// Check if it's wrapped in our error format
		if !contains(err.Error(), "failed to parse JSON") {
			t.Errorf("Expected JSON parse error, got: %v", err)
		}
	}
}

func TestLoadAllFormDefinitions_ValidDirectory(t *testing.T) {
	tempDir := t.TempDir()
	
	// Create multiple JSON files
	file1 := filepath.Join(tempDir, "users.json")
	file2 := filepath.Join(tempDir, "products.json")
	file3 := filepath.Join(tempDir, "not_json.txt") // Should be ignored
	
	userJSON := getTestFormDefinitionJSON()
	productJSON := `{
		"form": {"code": "products", "title": "Products"},
		"item": {"code": "product", "title": "Product"},
		"urls": {"base": "/api/products"},
		"edit_fields": {}
	}`
	
	os.WriteFile(file1, []byte(userJSON), 0644)
	os.WriteFile(file2, []byte(productJSON), 0644)
	os.WriteFile(file3, []byte("not json"), 0644)
	
	forms, err := LoadAllFormDefinitions(tempDir)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	
	if len(forms) != 2 {
		t.Errorf("Expected 2 forms, got %d", len(forms))
	}
	
	userForm, exists := forms["users"]
	if !exists {
		t.Error("Expected 'users' form to exist")
	} else {
		if userForm.Form.Code != "users" {
			t.Errorf("Expected users form code 'users', got '%s'", userForm.Form.Code)
		}
	}
	
	productForm, exists := forms["products"]
	if !exists {
		t.Error("Expected 'products' form to exist")
	} else {
		if productForm.Form.Code != "products" {
			t.Errorf("Expected products form code 'products', got '%s'", productForm.Form.Code)
		}
	}
}

func TestLoadAllFormDefinitions_NonexistentDirectory(t *testing.T) {
	_, err := LoadAllFormDefinitions("/nonexistent/directory")
	
	if err == nil {
		t.Error("Expected error for nonexistent directory")
	}
	
	if !contains(err.Error(), "does not exist") {
		t.Errorf("Expected 'does not exist' error, got: %v", err)
	}
}

func TestLoadAllFormDefinitions_EmptyDirectory(t *testing.T) {
	tempDir := t.TempDir()
	
	forms, err := LoadAllFormDefinitions(tempDir)
	if err != nil {
		t.Fatalf("Expected no error for empty directory, got: %v", err)
	}
	
	if len(forms) != 0 {
		t.Errorf("Expected 0 forms in empty directory, got %d", len(forms))
	}
}

func TestFormDefinition_GetResourceName(t *testing.T) {
	// Test with item code present
	formDef := &FormDefinition{
		Form: FormInfo{Code: "users"},
		Item: ItemInfo{Code: "user"},
	}
	
	result := formDef.GetResourceName()
	if result != "user" {
		t.Errorf("Expected 'user', got '%s'", result)
	}
	
	// Test with empty item code (should fall back to form code)
	formDef.Item.Code = ""
	result = formDef.GetResourceName()
	if result != "users" {
		t.Errorf("Expected 'users', got '%s'", result)
	}
}

func TestFormDefinition_GetResourceNamePlural(t *testing.T) {
	formDef := &FormDefinition{
		Form: FormInfo{Code: "users"},
	}
	
	result := formDef.GetResourceNamePlural()
	if result != "users" {
		t.Errorf("Expected 'users', got '%s'", result)
	}
}

func TestFormDefinition_GetAPIBase(t *testing.T) {
	formDef := &FormDefinition{
		URLs: URLInfo{Base: "/api/users"},
	}
	
	result := formDef.GetAPIBase()
	if result != "/api/users" {
		t.Errorf("Expected '/api/users', got '%s'", result)
	}
}

func TestFormDefinition_GetRequiredFields(t *testing.T) {
	formDef := &FormDefinition{
		EditFields: map[string]Field{
			"name": {Code: "name", Validation: "required"},
			"email": {Code: "email", Validation: "required"},
			"age": {Code: "age", Validation: "min:18"},
			"phone": {Code: "phone", Validation: ""},
		},
	}
	
	required := formDef.GetRequiredFields()
	
	if len(required) != 2 {
		t.Errorf("Expected 2 required fields, got %d", len(required))
	}
	
	// Convert to map for easier checking
	requiredMap := make(map[string]bool)
	for _, field := range required {
		requiredMap[field] = true
	}
	
	if !requiredMap["name"] {
		t.Error("Expected 'name' to be required")
	}
	if !requiredMap["email"] {
		t.Error("Expected 'email' to be required")
	}
	if requiredMap["age"] {
		t.Error("Expected 'age' to not be required")
	}
}

func TestFormDefinition_GetFieldByCode(t *testing.T) {
	formDef := &FormDefinition{
		EditFields: map[string]Field{
			"name": {Code: "name", Type: "text", Title: "Name"},
		},
	}
	
	// Test existing field
	field, exists := formDef.GetFieldByCode("name")
	if !exists {
		t.Error("Expected field to exist")
	}
	if field.Code != "name" {
		t.Errorf("Expected field code 'name', got '%s'", field.Code)
	}
	if field.Type != "text" {
		t.Errorf("Expected field type 'text', got '%s'", field.Type)
	}
	
	// Test nonexistent field
	_, exists = formDef.GetFieldByCode("nonexistent")
	if exists {
		t.Error("Expected field to not exist")
	}
}

func TestFormDefinition_IsValidField(t *testing.T) {
	formDef := &FormDefinition{
		EditFields: map[string]Field{
			"name": {Code: "name"},
			"email": {Code: "email"},
		},
	}
	
	if !formDef.IsValidField("name") {
		t.Error("Expected 'name' to be valid field")
	}
	
	if !formDef.IsValidField("email") {
		t.Error("Expected 'email' to be valid field")
	}
	
	if formDef.IsValidField("nonexistent") {
		t.Error("Expected 'nonexistent' to be invalid field")
	}
}

func TestFormDefinition_GetActions_MapFormat(t *testing.T) {
	formDef := &FormDefinition{
		Actions: map[string]interface{}{
			"delete": map[string]interface{}{
				"code": "delete",
				"title": "Delete",
				"type": "danger",
				"api_function": "deleteUser",
				"confirm_string": "Are you sure?",
			},
			"edit": map[string]interface{}{
				"code": "edit",
				"title": "Edit",
				"type": "primary",
			},
		},
	}
	
	actions := formDef.GetActions()
	
	if len(actions) != 2 {
		t.Errorf("Expected 2 actions, got %d", len(actions))
	}
	
	deleteAction, exists := actions["delete"]
	if !exists {
		t.Error("Expected 'delete' action to exist")
	} else {
		if deleteAction.Code != "delete" {
			t.Errorf("Expected delete action code 'delete', got '%s'", deleteAction.Code)
		}
		if deleteAction.Title != "Delete" {
			t.Errorf("Expected delete action title 'Delete', got '%s'", deleteAction.Title)
		}
		if deleteAction.Type != "danger" {
			t.Errorf("Expected delete action type 'danger', got '%s'", deleteAction.Type)
		}
		if deleteAction.APIFunction != "deleteUser" {
			t.Errorf("Expected delete action API function 'deleteUser', got '%s'", deleteAction.APIFunction)
		}
		if deleteAction.ConfirmString != "Are you sure?" {
			t.Errorf("Expected delete action confirm string 'Are you sure?', got '%s'", deleteAction.ConfirmString)
		}
	}
}

func TestFormDefinition_GetActions_ArrayFormat(t *testing.T) {
	formDef := &FormDefinition{
		Actions: []interface{}{},
	}
	
	actions := formDef.GetActions()
	
	if len(actions) != 0 {
		t.Errorf("Expected 0 actions for empty array, got %d", len(actions))
	}
}

func TestFormDefinition_GetActions_WithActionFields(t *testing.T) {
	formDef := &FormDefinition{
		Actions: map[string]interface{}{
			"resize_vm": map[string]interface{}{
				"code":           "resize_vm",
				"title":          "Resize VM",
				"type":           "confirm_api",
				"api_function":   "start_resize_vm",
				"confirm_string": "resize",
				"action_fields": map[string]interface{}{
					"product_group_id": map[string]interface{}{
						"code":     "product_group_id",
						"title":    "Product Group",
						"title_bg": "Група артикули",
						"type":     "select",
					},
					"product_id": map[string]interface{}{
						"code":  "product_id",
						"title": "Product",
						"type":  "dependentselect",
					},
				},
			},
		},
	}

	actions := formDef.GetActions()

	if len(actions) != 1 {
		t.Errorf("Expected 1 action, got %d", len(actions))
	}

	resizeAction, exists := actions["resize_vm"]
	if !exists {
		t.Error("Expected 'resize_vm' action to exist")
	}

	if resizeAction.Code != "resize_vm" {
		t.Errorf("Expected resize_vm action code 'resize_vm', got '%s'", resizeAction.Code)
	}

	if resizeAction.Title != "Resize VM" {
		t.Errorf("Expected resize_vm action title 'Resize VM', got '%s'", resizeAction.Title)
	}

	if resizeAction.Type != "confirm_api" {
		t.Errorf("Expected resize_vm action type 'confirm_api', got '%s'", resizeAction.Type)
	}

	if resizeAction.APIFunction != "start_resize_vm" {
		t.Errorf("Expected resize_vm action api_function 'start_resize_vm', got '%s'", resizeAction.APIFunction)
	}

	if resizeAction.ConfirmString != "resize" {
		t.Errorf("Expected resize_vm action confirm_string 'resize', got '%s'", resizeAction.ConfirmString)
	}

	// Test ActionFields parsing
	if resizeAction.ActionFields == nil {
		t.Error("Expected ActionFields to be parsed, got nil")
	}

	if len(resizeAction.ActionFields) != 2 {
		t.Errorf("Expected 2 action fields, got %d", len(resizeAction.ActionFields))
	}

	productGroupField, exists := resizeAction.ActionFields["product_group_id"]
	if !exists {
		t.Error("Expected 'product_group_id' action field to exist")
	}

	if productGroupField.Code != "product_group_id" {
		t.Errorf("Expected product_group_id field code 'product_group_id', got '%s'", productGroupField.Code)
	}

	if productGroupField.Title != "Product Group" {
		t.Errorf("Expected product_group_id field title 'Product Group', got '%s'", productGroupField.Title)
	}

	if productGroupField.Type != "select" {
		t.Errorf("Expected product_group_id field type 'select', got '%s'", productGroupField.Type)
	}

	productField, exists := resizeAction.ActionFields["product_id"]
	if !exists {
		t.Error("Expected 'product_id' action field to exist")
	}

	if productField.Type != "dependentselect" {
		t.Errorf("Expected product_id field type 'dependentselect', got '%s'", productField.Type)
	}
}

func TestIsFieldNull(t *testing.T) {
	// Test null field (all empty values)
	nullField := Field{}
	if !isFieldNull(nullField) {
		t.Error("Expected empty Field to be considered null")
	}

	// Test non-null field with code
	fieldWithCode := Field{Code: "test"}
	if isFieldNull(fieldWithCode) {
		t.Error("Expected Field with code to not be null")
	}

	// Test non-null field with title
	fieldWithTitle := Field{Title: "Test Field"}
	if isFieldNull(fieldWithTitle) {
		t.Error("Expected Field with title to not be null")
	}

	// Test non-null field with type
	fieldWithType := Field{Type: "text"}
	if isFieldNull(fieldWithType) {
		t.Error("Expected Field with type to not be null")
	}

	// Test non-null field with validation
	fieldWithValidation := Field{Validation: "required"}
	if isFieldNull(fieldWithValidation) {
		t.Error("Expected Field with validation to not be null")
	}

	// Test non-null field with default value
	fieldWithDefault := Field{DefaultValue: "default"}
	if isFieldNull(fieldWithDefault) {
		t.Error("Expected Field with default value to not be null")
	}

	// Test non-null field with dependency
	fieldWithDependency := Field{DependentCode: "parent_field"}
	if isFieldNull(fieldWithDependency) {
		t.Error("Expected Field with dependency to not be null")
	}
}

func TestIsQuickFieldNull(t *testing.T) {
	// Test null quick field
	nullQuickField := QuickField{}
	if !isQuickFieldNull(nullQuickField) {
		t.Error("Expected empty QuickField to be considered null")
	}

	// Test non-null quick field with code
	quickFieldWithCode := QuickField{Code: "test"}
	if isQuickFieldNull(quickFieldWithCode) {
		t.Error("Expected QuickField with code to not be null")
	}

	// Test non-null quick field with default value
	quickFieldWithDefault := QuickField{DefaultValue: "default"}
	if isQuickFieldNull(quickFieldWithDefault) {
		t.Error("Expected QuickField with default value to not be null")
	}
}

func TestMergeFields(t *testing.T) {
	// Test basic field merging
	parentField := Field{
		Code:       "test_field",
		Title:      "Parent Title",
		Type:       "text",
		Validation: "required",
	}

	childField := Field{
		Title:      "Child Title", // Should override parent
		TitleBg:    "Child Title BG", // Should add to parent
		// Type and Validation should remain from parent
	}

	mergedField := mergeFields(parentField, childField)

	// Check that child values override parent values
	if mergedField.Title != "Child Title" {
		t.Errorf("Expected merged field title 'Child Title', got '%s'", mergedField.Title)
	}

	if mergedField.TitleBg != "Child Title BG" {
		t.Errorf("Expected merged field title_bg 'Child Title BG', got '%s'", mergedField.TitleBg)
	}

	// Check that parent values are preserved when child doesn't have them
	if mergedField.Code != "test_field" {
		t.Errorf("Expected merged field code 'test_field', got '%s'", mergedField.Code)
	}

	if mergedField.Type != "text" {
		t.Errorf("Expected merged field type 'text', got '%s'", mergedField.Type)
	}

	if mergedField.Validation != "required" {
		t.Errorf("Expected merged field validation 'required', got '%s'", mergedField.Validation)
	}

	// Test with dependency fields
	parentWithDeps := Field{
		Code:              "select_field",
		Type:              "select",
		DependentCode:     "dependent1",
		DependentFunction: "loadOptions",
	}

	childWithDeps := Field{
		DependentHelper:    "api_helper", // Add new dependency property
		DependentCode2:     "dependent2", // Add second level dependency
		DependentFunction2: "loadOptions2",
	}

	mergedWithDeps := mergeFields(parentWithDeps, childWithDeps)

	if mergedWithDeps.Code != "select_field" {
		t.Errorf("Expected merged field code 'select_field', got '%s'", mergedWithDeps.Code)
	}

	if mergedWithDeps.DependentCode != "dependent1" {
		t.Errorf("Expected merged field dependent_code 'dependent1', got '%s'", mergedWithDeps.DependentCode)
	}

	if mergedWithDeps.DependentHelper != "api_helper" {
		t.Errorf("Expected merged field dependent_helper 'api_helper', got '%s'", mergedWithDeps.DependentHelper)
	}

	if mergedWithDeps.DependentCode2 != "dependent2" {
		t.Errorf("Expected merged field dependent_code2 'dependent2', got '%s'", mergedWithDeps.DependentCode2)
	}
}

func TestMergeFormDefinitions(t *testing.T) {
	// Create parent form definition
	parentForm := &FormDefinition{
		Form: FormInfo{
			Code:  "parent_form",
			Title: "Parent Form",
		},
		Item: ItemInfo{
			Code:  "parent_item",
			Title: "Parent Item",
		},
		EditFields: map[string]Field{
			"parent_field": {
				Code:       "parent_field",
				Title:      "Parent Field",
				Type:       "text",
				Validation: "required",
			},
			"shared_field": {
				Code:  "shared_field",
				Title: "Parent Shared Field",
				Type:  "text",
			},
		},
		Actions: map[string]interface{}{
			"parent_action": map[string]interface{}{
				"code":  "parent_action",
				"title": "Parent Action",
				"type":  "api",
			},
		},
	}

	// Create child form definition
	childForm := &FormDefinition{
		Form: FormInfo{
			Code:  "child_form",
			Title: "Child Form",
		},
		EditFields: map[string]Field{
			"child_field": {
				Code:  "child_field",
				Title: "Child Field",
				Type:  "select",
			},
			"shared_field": {
				Title:   "Child Shared Field", // Override parent title
				TitleBg: "Child BG",           // Add new property
			},
		},
		Actions: map[string]interface{}{
			"child_action": map[string]interface{}{
				"code":  "child_action",
				"title": "Child Action",
				"type":  "confirm_api",
			},
		},
	}

	// Merge forms
	mergedForm := mergeFormDefinitions(parentForm, childForm)

	// Check that child form info overrides parent
	if mergedForm.Form.Code != "child_form" {
		t.Errorf("Expected merged form code 'child_form', got '%s'", mergedForm.Form.Code)
	}

	if mergedForm.Form.Title != "Child Form" {
		t.Errorf("Expected merged form title 'Child Form', got '%s'", mergedForm.Form.Title)
	}

	// Check that parent item is preserved (child doesn't override)
	if mergedForm.Item.Code != "parent_item" {
		t.Errorf("Expected merged item code 'parent_item', got '%s'", mergedForm.Item.Code)
	}

	// Check EditFields merging
	if len(mergedForm.EditFields) != 3 {
		t.Errorf("Expected 3 edit fields, got %d", len(mergedForm.EditFields))
	}

	// Parent field should be preserved
	parentField, exists := mergedForm.EditFields["parent_field"]
	if !exists {
		t.Error("Expected parent_field to exist in merged form")
	} else {
		if parentField.Title != "Parent Field" {
			t.Errorf("Expected parent field title 'Parent Field', got '%s'", parentField.Title)
		}
	}

	// Child field should be added
	childField, exists := mergedForm.EditFields["child_field"]
	if !exists {
		t.Error("Expected child_field to exist in merged form")
	} else {
		if childField.Type != "select" {
			t.Errorf("Expected child field type 'select', got '%s'", childField.Type)
		}
	}

	// Shared field should be merged (child overrides parent)
	sharedField, exists := mergedForm.EditFields["shared_field"]
	if !exists {
		t.Error("Expected shared_field to exist in merged form")
	} else {
		if sharedField.Title != "Child Shared Field" {
			t.Errorf("Expected shared field title 'Child Shared Field', got '%s'", sharedField.Title)
		}
		if sharedField.TitleBg != "Child BG" {
			t.Errorf("Expected shared field title_bg 'Child BG', got '%s'", sharedField.TitleBg)
		}
		// Parent type should be preserved
		if sharedField.Type != "text" {
			t.Errorf("Expected shared field type 'text', got '%s'", sharedField.Type)
		}
	}

	// Check Actions merging
	mergedActions := mergedForm.GetActions()
	if len(mergedActions) != 2 {
		t.Errorf("Expected 2 actions, got %d", len(mergedActions))
	}

	parentAction, exists := mergedActions["parent_action"]
	if !exists {
		t.Error("Expected parent_action to exist in merged form")
	} else {
		if parentAction.Title != "Parent Action" {
			t.Errorf("Expected parent action title 'Parent Action', got '%s'", parentAction.Title)
		}
	}

	childAction, exists := mergedActions["child_action"]
	if !exists {
		t.Error("Expected child_action to exist in merged form")
	} else {
		if childAction.Type != "confirm_api" {
			t.Errorf("Expected child action type 'confirm_api', got '%s'", childAction.Type)
		}
	}
}

func TestMergeFormDefinitions_WithNullFields(t *testing.T) {
	// Test the "removeNulls" behavior - when child field is null, it should be removed
	parentForm := &FormDefinition{
		EditFields: map[string]Field{
			"field_to_remove": {
				Code:  "field_to_remove",
				Title: "This Should Be Removed",
				Type:  "text",
			},
			"field_to_keep": {
				Code:  "field_to_keep",
				Title: "This Should Be Kept",
				Type:  "text",
			},
		},
	}

	childForm := &FormDefinition{
		EditFields: map[string]Field{
			"field_to_remove": {}, // Empty field should trigger removal
			"field_to_keep": {
				Title: "Updated Title", // Non-empty field should be merged
			},
		},
	}

	mergedForm := mergeFormDefinitions(parentForm, childForm)

	// field_to_remove should be deleted due to null child field
	if _, exists := mergedForm.EditFields["field_to_remove"]; exists {
		t.Error("Expected field_to_remove to be deleted from merged form")
	}

	// field_to_keep should be merged
	keptField, exists := mergedForm.EditFields["field_to_keep"]
	if !exists {
		t.Error("Expected field_to_keep to exist in merged form")
	} else {
		if keptField.Title != "Updated Title" {
			t.Errorf("Expected kept field title 'Updated Title', got '%s'", keptField.Title)
		}
		// Parent type should be preserved
		if keptField.Type != "text" {
			t.Errorf("Expected kept field type 'text', got '%s'", keptField.Type)
		}
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && 
		   (s == substr || 
			(len(s) > len(substr) && 
			 (s[:len(substr)] == substr || 
			  s[len(s)-len(substr):] == substr || 
			  indexOf(s, substr) >= 0)))
}

// Simple indexOf implementation
func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// Tests for helper functions

func TestCreateTestJSONFile(t *testing.T) {
	testCases := []struct {
		name    string
		content string
	}{
		{
			name:    "Valid JSON content",
			content: `{"key": "value", "number": 42}`,
		},
		{
			name:    "Empty JSON object",
			content: `{}`,
		},
		{
			name:    "Complex JSON with nested structures",
			content: `{"form": {"code": "test"}, "fields": {"name": {"type": "text"}}}`,
		},
		{
			name:    "JSON with special characters",
			content: `{"special": "hello \"world\" with \n newlines and \t tabs"}`,
		},
		{
			name:    "Large JSON content",
			content: `{"data": "` + string(make([]byte, 1000)) + `"}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create test file
			filePath := createTestJSONFile(t, tc.content)

			// Verify file was created
			if filePath == "" {
				t.Error("createTestJSONFile should return non-empty file path")
			}

			// Verify file exists
			if _, err := os.Stat(filePath); os.IsNotExist(err) {
				t.Error("createTestJSONFile should create a file that exists")
			}

			// Verify file has correct extension
			if filepath.Base(filePath) != "test.json" {
				t.Error("createTestJSONFile should create a file named 'test.json'")
			}

			// Verify file content matches input
			fileContent, err := os.ReadFile(filePath)
			if err != nil {
				t.Fatalf("Failed to read created file: %v", err)
			}

			if string(fileContent) != tc.content {
				t.Errorf("File content mismatch.\nExpected: %s\nGot: %s", tc.content, string(fileContent))
			}

			// Verify file permissions are correct (0644)
			fileInfo, err := os.Stat(filePath)
			if err != nil {
				t.Fatalf("Failed to get file info: %v", err)
			}

			expectedMode := os.FileMode(0644)
			if fileInfo.Mode().Perm() != expectedMode {
				t.Errorf("Expected file mode %v, got %v", expectedMode, fileInfo.Mode().Perm())
			}
		})
	}
}

func TestCreateTestJSONFile_EdgeCases(t *testing.T) {
	t.Run("Empty content", func(t *testing.T) {
		filePath := createTestJSONFile(t, "")
		
		content, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("Failed to read file: %v", err)
		}
		
		if len(content) != 0 {
			t.Error("File should be empty when created with empty content")
		}
	})

	t.Run("Content with only whitespace", func(t *testing.T) {
		whitespaceContent := "   \n\t  \r\n  "
		filePath := createTestJSONFile(t, whitespaceContent)
		
		content, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("Failed to read file: %v", err)
		}
		
		if string(content) != whitespaceContent {
			t.Error("File should preserve whitespace-only content")
		}
	})

	t.Run("Very long content", func(t *testing.T) {
		longContent := string(make([]byte, 100000)) // 100KB of null bytes
		filePath := createTestJSONFile(t, longContent)
		
		content, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("Failed to read file: %v", err)
		}
		
		if len(content) != len(longContent) {
			t.Error("File should handle very long content correctly")
		}
	})
}

func TestGetTestFormDefinitionJSON(t *testing.T) {
	// Get the JSON string
	jsonStr := getTestFormDefinitionJSON()

	t.Run("Returns non-empty string", func(t *testing.T) {
		if jsonStr == "" {
			t.Error("getTestFormDefinitionJSON should return non-empty string")
		}
	})

	t.Run("Returns valid JSON", func(t *testing.T) {
		var result map[string]interface{}
		err := json.Unmarshal([]byte(jsonStr), &result)
		if err != nil {
			t.Errorf("getTestFormDefinitionJSON should return valid JSON: %v", err)
		}
	})

	t.Run("Contains expected top-level keys", func(t *testing.T) {
		var result map[string]interface{}
		err := json.Unmarshal([]byte(jsonStr), &result)
		if err != nil {
			t.Fatalf("Failed to parse JSON: %v", err)
		}

		expectedKeys := []string{
			"form", "item", "templates", "urls", "model",
			"edit_fields", "list_fields", "view_fields",
			"filter_fields", "actions", "quick_fields",
			"form_page", "form_limit", "order",
		}

		for _, key := range expectedKeys {
			if _, exists := result[key]; !exists {
				t.Errorf("Expected key '%s' not found in JSON", key)
			}
		}
	})

	t.Run("Form structure is correct", func(t *testing.T) {
		var result map[string]interface{}
		err := json.Unmarshal([]byte(jsonStr), &result)
		if err != nil {
			t.Fatalf("Failed to parse JSON: %v", err)
		}

		form, exists := result["form"].(map[string]interface{})
		if !exists {
			t.Fatal("Form should be an object")
		}

		if form["code"] != "users" {
			t.Errorf("Expected form code 'users', got '%v'", form["code"])
		}

		if form["title"] != "Users" {
			t.Errorf("Expected form title 'Users', got '%v'", form["title"])
		}

		if form["title_bg"] != "primary" {
			t.Errorf("Expected form title_bg 'primary', got '%v'", form["title_bg"])
		}
	})

	t.Run("Item structure is correct", func(t *testing.T) {
		var result map[string]interface{}
		err := json.Unmarshal([]byte(jsonStr), &result)
		if err != nil {
			t.Fatalf("Failed to parse JSON: %v", err)
		}

		item, exists := result["item"].(map[string]interface{})
		if !exists {
			t.Fatal("Item should be an object")
		}

		if item["code"] != "user" {
			t.Errorf("Expected item code 'user', got '%v'", item["code"])
		}

		if item["title"] != "User" {
			t.Errorf("Expected item title 'User', got '%v'", item["title"])
		}
	})

	t.Run("Edit fields structure is correct", func(t *testing.T) {
		var result map[string]interface{}
		err := json.Unmarshal([]byte(jsonStr), &result)
		if err != nil {
			t.Fatalf("Failed to parse JSON: %v", err)
		}

		editFields, exists := result["edit_fields"].(map[string]interface{})
		if !exists {
			t.Fatal("Edit fields should be an object")
		}

		expectedFields := []string{"name", "email", "age"}
		for _, fieldName := range expectedFields {
			if _, fieldExists := editFields[fieldName]; !fieldExists {
				t.Errorf("Expected edit field '%s' not found", fieldName)
			}
		}

		// Test specific field structure
		nameField, exists := editFields["name"].(map[string]interface{})
		if !exists {
			t.Fatal("Name field should be an object")
		}

		if nameField["type"] != "text" {
			t.Errorf("Expected name field type 'text', got '%v'", nameField["type"])
		}

		if nameField["validation"] != "required|min:3" {
			t.Errorf("Expected name field validation 'required|min:3', got '%v'", nameField["validation"])
		}
	})

	t.Run("Actions structure is correct", func(t *testing.T) {
		var result map[string]interface{}
		err := json.Unmarshal([]byte(jsonStr), &result)
		if err != nil {
			t.Fatalf("Failed to parse JSON: %v", err)
		}

		actions, exists := result["actions"].(map[string]interface{})
		if !exists {
			t.Fatal("Actions should be an object")
		}

		deleteAction, exists := actions["delete"].(map[string]interface{})
		if !exists {
			t.Fatal("Delete action should exist")
		}

		if deleteAction["code"] != "delete" {
			t.Errorf("Expected delete action code 'delete', got '%v'", deleteAction["code"])
		}

		if deleteAction["api_function"] != "deleteUser" {
			t.Errorf("Expected delete action api_function 'deleteUser', got '%v'", deleteAction["api_function"])
		}
	})

	t.Run("Can be used to create form definition", func(t *testing.T) {
		// Test that the JSON can actually be loaded as a FormDefinition
		filePath := createTestJSONFile(t, jsonStr)
		
		formDef, err := LoadFormDefinition(filePath)
		if err != nil {
			t.Errorf("JSON from getTestFormDefinitionJSON should be loadable as FormDefinition: %v", err)
		}

		if formDef == nil {
			t.Error("Should be able to create FormDefinition from helper JSON")
		}

		// Basic sanity checks
		if formDef.Form.Code != "users" {
			t.Error("Loaded form definition should have correct form code")
		}

		if len(formDef.EditFields) == 0 {
			t.Error("Loaded form definition should have edit fields")
		}
	})
}

func TestGetTestFormDefinitionJSON_Consistency(t *testing.T) {
	// Test that multiple calls return the same result
	json1 := getTestFormDefinitionJSON()
	json2 := getTestFormDefinitionJSON()
	
	if json1 != json2 {
		t.Error("getTestFormDefinitionJSON should return consistent results across calls")
	}
}

func TestGetTestFormDefinitionJSON_JSONValidity(t *testing.T) {
	jsonStr := getTestFormDefinitionJSON()
	
	// Parse JSON into different structures to ensure it's well-formed
	var asInterface interface{}
	var asMap map[string]interface{}
	var asFormDef FormDefinition
	
	tests := []struct {
		name   string
		target interface{}
	}{
		{"Parse as interface{}", &asInterface},
		{"Parse as map[string]interface{}", &asMap},
		{"Parse as FormDefinition struct", &asFormDef},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := json.Unmarshal([]byte(jsonStr), test.target)
			if err != nil {
				t.Errorf("JSON should be parseable as %s: %v", test.name, err)
			}
		})
	}
}