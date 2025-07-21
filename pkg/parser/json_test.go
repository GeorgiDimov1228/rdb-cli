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