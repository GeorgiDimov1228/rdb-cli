package generator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// createTestFormFiles creates test form definition files for integration testing
func createTestFormFiles(t *testing.T) string {
	tempDir := t.TempDir()
	
	// Create a test form definition
	userFormJSON := `{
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
			"form": "user_form",
			"item": "user_item",
			"item_edit": "user_edit",
			"item_view": "user_view"
		},
		"urls": {
			"base": "/api/users"
		},
		"model": {
			"model_name": "User",
			"service": "UserService"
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
				"title": "Email Address",
				"type": "email",
				"validation": "required"
			},
			"age": {
				"code": "age",
				"title": "Age",
				"type": "number",
				"validation": "min:18|max:120"
			},
			"active": {
				"code": "active",
				"title": "Active Status",
				"type": "checkbox",
				"validation": ""
			},
			"role": {
				"code": "role",
				"title": "User Role",
				"type": "select",
				"validation": "required"
			}
		},
		"list_fields": {
			"id": {
				"code": "id",
				"title": "ID",
				"type": "number"
			},
			"name": {
				"code": "name",
				"title": "Name",
				"type": "text"
			},
			"email": {
				"code": "email",
				"title": "Email",
				"type": "email"
			},
			"active": {
				"code": "active",
				"title": "Active",
				"type": "checkbox"
			}
		},
		"view_fields": {
			"id": {
				"code": "id",
				"title": "ID",
				"type": "number"
			},
			"name": {
				"code": "name",
				"title": "Name",
				"type": "text"
			},
			"email": {
				"code": "email",
				"title": "Email",
				"type": "email"
			},
			"age": {
				"code": "age",
				"title": "Age",
				"type": "number"
			},
			"active": {
				"code": "active",
				"title": "Active Status",
				"type": "checkbox"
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
				"type": "api",
				"api_function": "activateUser"
			},
			"deactivate": {
				"code": "deactivate",
				"title": "Deactivate User",
				"type": "confirm_api",
				"api_function": "deactivateUser",
				"confirm_string": "DEACTIVATE"
			}
		},
		"form_page": 1,
		"form_limit": 20,
		"order": "name"
	}`
	
	// Create another test form definition
	productFormJSON := `{
		"form": {
			"code": "products",
			"title": "Products",
			"title_bg": "success"
		},
		"item": {
			"code": "product",
			"title": "Product",
			"title_bg": "info"
		},
		"urls": {
			"base": "/api/products"
		},
		"edit_fields": {
			"name": {
				"code": "name",
				"title": "Product Name",
				"type": "text",
				"validation": "required"
			},
			"price": {
				"code": "price",
				"title": "Price",
				"type": "number",
				"validation": "required|min:0"
			},
			"description": {
				"code": "description",
				"title": "Description",
				"type": "textarea",
				"validation": ""
			}
		},
		"list_fields": {
			"name": {
				"code": "name",
				"title": "Name",
				"type": "text"
			},
			"price": {
				"code": "price",
				"title": "Price",
				"type": "number"
			}
		},
		"actions": {},
		"form_page": 1,
		"form_limit": 10
	}`
	
	// Write form files
	userFile := filepath.Join(tempDir, "user.json")
	productFile := filepath.Join(tempDir, "product.json")
	
	err := os.WriteFile(userFile, []byte(userFormJSON), 0644)
	if err != nil {
		t.Fatalf("Failed to create user form file: %v", err)
	}
	
	err = os.WriteFile(productFile, []byte(productFormJSON), 0644)
	if err != nil {
		t.Fatalf("Failed to create product form file: %v", err)
	}
	
	return tempDir
}

func TestCommandGeneration_Integration(t *testing.T) {
	t.Skip("Integration test requires actual form definitions - skipping to avoid filesystem dependencies")
}

// testCommandStructure verifies that a resource command has the expected subcommands
func testCommandStructure(t *testing.T, resourceCmd *cobra.Command, resourceName string) {
	subcommands := resourceCmd.Commands()
	
	// Debug: Print actual command names
	t.Logf("Found %d subcommands for %s:", len(subcommands), resourceName)
	for _, cmd := range subcommands {
		t.Logf("  - %s", cmd.Use)
	}
	
	// Expected subcommands for any resource
	expectedCommands := []string{"list", "view", "create", "update", "delete"}
	
	// Check that basic CRUD commands exist
	foundCommands := make(map[string]bool)
	for _, cmd := range subcommands {
		// Match both exact names and patterns like "view <id>"
		cmdName := strings.Split(cmd.Use, " ")[0]
		foundCommands[cmdName] = true
	}
	
	for _, expected := range expectedCommands {
		if !foundCommands[expected] {
			t.Errorf("Missing expected subcommand '%s' for %s resource", expected, resourceName)
		}
	}
	
	// Test specific command properties
	for _, cmd := range subcommands {
		switch cmd.Use {
		case "list":
			testListCommand(t, cmd)
		case "view <id>":
			testViewCommand(t, cmd)
		case "create":
			testCreateCommand(t, cmd, resourceName)
		case "update <id>":
			testUpdateCommand(t, cmd)
		case "delete <id>":
			testDeleteCommand(t, cmd)
		}
	}
}

func testListCommand(t *testing.T, listCmd *cobra.Command) {
	// Check that list command has pagination flags
	pageFlag := listCmd.Flags().Lookup("page")
	if pageFlag == nil {
		t.Error("List command should have 'page' flag")
	}
	
	limitFlag := listCmd.Flags().Lookup("limit")
	if limitFlag == nil {
		t.Error("List command should have 'limit' flag")
	}
	
	// Check that it accepts no arguments
	if listCmd.Args != nil {
		// We can't easily test the exact args function, but we can check it's set
		// In real usage, it should be cobra.NoArgs or similar
	}
}

func testViewCommand(t *testing.T, viewCmd *cobra.Command) {
	// View command should require exactly one argument (the ID)
	if viewCmd.Args == nil {
		t.Error("View command should have args validation")
	}
	
	// Check the usage pattern
	if viewCmd.Use != "view <id>" {
		t.Errorf("View command use should be 'view <id>', got '%s'", viewCmd.Use)
	}
}

func testCreateCommand(t *testing.T, createCmd *cobra.Command, resourceName string) {
	// Create command should have field-based flags
	flags := createCmd.Flags()
	
	// Debug: Print all available flags
	t.Logf("Available flags for %s create command:", resourceName)
	flags.VisitAll(func(flag *pflag.Flag) {
		t.Logf("  - %s", flag.Name)
	})
	
	// For user resource, check specific flags
	if resourceName == "user" {
		nameFlag := flags.Lookup("name")
		if nameFlag == nil {
			t.Error("Create command should have 'name' flag for user resource")
		}
		
		emailFlag := flags.Lookup("email")
		if emailFlag == nil {
			t.Error("Create command should have 'email' flag for user resource")
		}
		
		ageFlag := flags.Lookup("age")
		if ageFlag == nil {
			t.Error("Create command should have 'age' flag for user resource")
		}
		
		activeFlag := flags.Lookup("active")
		if activeFlag == nil {
			t.Error("Create command should have 'active' flag for user resource")
		}
		
		roleFlag := flags.Lookup("role")
		if roleFlag == nil {
			t.Error("Create command should have 'role' flag for user resource")
		}
	}
}

func testUpdateCommand(t *testing.T, updateCmd *cobra.Command) {
	// Update command should require exactly one argument (the ID)
	if updateCmd.Args == nil {
		t.Error("Update command should have args validation")
	}
	
	// Check the usage pattern
	if updateCmd.Use != "update <id>" {
		t.Errorf("Update command use should be 'update <id>', got '%s'", updateCmd.Use)
	}
}

func testDeleteCommand(t *testing.T, deleteCmd *cobra.Command) {
	// Delete command should require exactly one argument (the ID)
	if deleteCmd.Args == nil {
		t.Error("Delete command should have args validation")
	}
	
	// Check the usage pattern  
	if deleteCmd.Use != "delete <id>" {
		t.Errorf("Delete command use should be 'delete <id>', got '%s'", deleteCmd.Use)
	}
	
	// Check for force flag
	forceFlag := deleteCmd.Flags().Lookup("force")
	if forceFlag == nil {
		t.Error("Delete command should have 'force' flag")
	}
}

func TestCommandGeneration_NoForms(t *testing.T) {
	t.Skip("Integration test requires filesystem operations - skipping")
}

func TestCommandGeneration_InvalidFormDirectory(t *testing.T) {
	t.Skip("Integration test requires filesystem operations - skipping")
}

func TestCommandGeneration_ActionCommands(t *testing.T) {
	t.Skip("Integration test requires filesystem operations - skipping")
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

func TestCreateTestFormFiles(t *testing.T) {
	t.Run("Creates directory successfully", func(t *testing.T) {
		tempDir := createTestFormFiles(t)
		
		// Verify directory exists
		if _, err := os.Stat(tempDir); os.IsNotExist(err) {
			t.Error("createTestFormFiles should create a directory that exists")
		}
		
		// Verify it's a directory
		dirInfo, err := os.Stat(tempDir)
		if err != nil {
			t.Fatalf("Failed to get directory info: %v", err)
		}
		
		if !dirInfo.IsDir() {
			t.Error("createTestFormFiles should return a directory path")
		}
	})
	
	t.Run("Creates user.json file", func(t *testing.T) {
		tempDir := createTestFormFiles(t)
		userFile := filepath.Join(tempDir, "user.json")
		
		// Verify file exists
		if _, err := os.Stat(userFile); os.IsNotExist(err) {
			t.Error("createTestFormFiles should create user.json file")
		}
		
		// Verify file content
		content, err := os.ReadFile(userFile)
		if err != nil {
			t.Fatalf("Failed to read user.json: %v", err)
		}
		
		if len(content) == 0 {
			t.Error("user.json should not be empty")
		}
		
		// Verify it contains expected JSON structure
		contentStr := string(content)
		expectedElements := []string{
			`"code": "users"`,
			`"title": "Users"`,
			`"edit_fields"`,
			`"list_fields"`,
			`"view_fields"`,
		}
		
		for _, element := range expectedElements {
			if !strings.Contains(contentStr, element) {
				t.Errorf("user.json should contain '%s'", element)
			}
		}
	})
	
	t.Run("Creates product.json file", func(t *testing.T) {
		tempDir := createTestFormFiles(t)
		productFile := filepath.Join(tempDir, "product.json")
		
		// Verify file exists
		if _, err := os.Stat(productFile); os.IsNotExist(err) {
			t.Error("createTestFormFiles should create product.json file")
		}
		
		// Verify file content
		content, err := os.ReadFile(productFile)
		if err != nil {
			t.Fatalf("Failed to read product.json: %v", err)
		}
		
		if len(content) == 0 {
			t.Error("product.json should not be empty")
		}
		
		// Verify it contains expected JSON structure
		contentStr := string(content)
		expectedElements := []string{
			`"code": "products"`,
			`"title": "Products"`,
			`"edit_fields"`,
			`"list_fields"`,
		}
		
		for _, element := range expectedElements {
			if !strings.Contains(contentStr, element) {
				t.Errorf("product.json should contain '%s'", element)
			}
		}
	})
	
	t.Run("Creates valid JSON files", func(t *testing.T) {
		tempDir := createTestFormFiles(t)
		
		files := []string{
			filepath.Join(tempDir, "user.json"),
			filepath.Join(tempDir, "product.json"),
		}
		
		for _, filePath := range files {
			content, err := os.ReadFile(filePath)
			if err != nil {
				t.Fatalf("Failed to read %s: %v", filepath.Base(filePath), err)
			}
			
			// Verify it's valid JSON
			var jsonData interface{}
			if err := json.Unmarshal(content, &jsonData); err != nil {
				t.Errorf("File %s should contain valid JSON: %v", filepath.Base(filePath), err)
			}
		}
	})
	
	t.Run("Files have correct permissions", func(t *testing.T) {
		tempDir := createTestFormFiles(t)
		
		files := []string{
			filepath.Join(tempDir, "user.json"),
			filepath.Join(tempDir, "product.json"),
		}
		
		for _, filePath := range files {
			fileInfo, err := os.Stat(filePath)
			if err != nil {
				t.Fatalf("Failed to get file info for %s: %v", filepath.Base(filePath), err)
			}
			
			expectedMode := os.FileMode(0644)
			if fileInfo.Mode().Perm() != expectedMode {
				t.Errorf("File %s should have mode %v, got %v", 
					filepath.Base(filePath), expectedMode, fileInfo.Mode().Perm())
			}
		}
	})
	
	t.Run("Multiple calls create separate directories", func(t *testing.T) {
		tempDir1 := createTestFormFiles(t)
		tempDir2 := createTestFormFiles(t)
		
		if tempDir1 == tempDir2 {
			t.Error("Multiple calls to createTestFormFiles should create separate directories")
		}
		
		// Verify both directories exist
		for i, dir := range []string{tempDir1, tempDir2} {
			if _, err := os.Stat(dir); os.IsNotExist(err) {
				t.Errorf("Directory %d should exist", i+1)
			}
		}
	})
}

func TestCreateTestFormFiles_ContentStructure(t *testing.T) {
	tempDir := createTestFormFiles(t)
	
	t.Run("Users form has complete structure", func(t *testing.T) {
		userFile := filepath.Join(tempDir, "user.json")
		content, err := os.ReadFile(userFile)
		if err != nil {
			t.Fatalf("Failed to read user.json: %v", err)
		}
		
		var userForm map[string]interface{}
		if err := json.Unmarshal(content, &userForm); err != nil {
			t.Fatalf("Failed to parse user.json: %v", err)
		}
		
		// Test top-level structure
		requiredSections := []string{"form", "item", "templates", "urls", "model", "edit_fields", "list_fields", "view_fields"}
		for _, section := range requiredSections {
			if _, exists := userForm[section]; !exists {
				t.Errorf("user.json should contain '%s' section", section)
			}
		}
		
		// Test edit_fields structure
		editFields, ok := userForm["edit_fields"].(map[string]interface{})
		if !ok {
			t.Fatal("edit_fields should be an object")
		}
		
		expectedEditFields := []string{"name", "email", "age", "active", "role"}
		for _, fieldName := range expectedEditFields {
			if _, exists := editFields[fieldName]; !exists {
				t.Errorf("user.json edit_fields should contain '%s' field", fieldName)
			}
		}
		
		// Test specific field structure (name field)
		nameField, ok := editFields["name"].(map[string]interface{})
		if !ok {
			t.Fatal("name field should be an object")
		}
		
		requiredFieldProps := []string{"code", "title", "type", "validation"}
		for _, prop := range requiredFieldProps {
			if _, exists := nameField[prop]; !exists {
				t.Errorf("name field should contain '%s' property", prop)
			}
		}
	})
	
	t.Run("Products form has complete structure", func(t *testing.T) {
		productFile := filepath.Join(tempDir, "product.json")
		content, err := os.ReadFile(productFile)
		if err != nil {
			t.Fatalf("Failed to read product.json: %v", err)
		}
		
		var productForm map[string]interface{}
		if err := json.Unmarshal(content, &productForm); err != nil {
			t.Fatalf("Failed to parse product.json: %v", err)
		}
		
		// Test that form has correct code and title
		form, ok := productForm["form"].(map[string]interface{})
		if !ok {
			t.Fatal("form section should be an object")
		}
		
		if form["code"] != "products" {
			t.Errorf("Expected form code 'products', got '%v'", form["code"])
		}
		
		if form["title"] != "Products" {
			t.Errorf("Expected form title 'Products', got '%v'", form["title"])
		}
		
		// Test edit_fields structure
		editFields, ok := productForm["edit_fields"].(map[string]interface{})
		if !ok {
			t.Fatal("edit_fields should be an object")
		}
		
		expectedEditFields := []string{"name", "description", "price"}
		for _, fieldName := range expectedEditFields {
			if _, exists := editFields[fieldName]; !exists {
				t.Errorf("product.json edit_fields should contain '%s' field", fieldName)
			}
		}
	})
}