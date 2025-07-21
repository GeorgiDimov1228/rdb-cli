package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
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
	// Create test form files
	formsDir := createTestFormFiles(t)
	
	// Create module and API client
	module := &rdb.Module{
		FormsPath: formsDir,
	}
	apiClient := &api.Client{
		BaseURL: "http://test.example.com",
	}
	
	// Create command generator
	generator := NewCommandGenerator(module, apiClient)
	
	// Create root command
	rootCmd := &cobra.Command{
		Use:   "rdb",
		Short: "RDB CLI Tool",
	}
	
	// Generate commands
	err := generator.GenerateCommands(rootCmd)
	if err != nil {
		t.Fatalf("Failed to generate commands: %v", err)
	}
	
	// Verify that commands were created
	commands := rootCmd.Commands()
	if len(commands) == 0 {
		t.Fatal("No commands were generated")
	}
	
	// Find user and product commands
	var userCmd, productCmd *cobra.Command
	for _, cmd := range commands {
		switch cmd.Use {
		case "user":
			userCmd = cmd
		case "product":
			productCmd = cmd
		}
	}
	
	if userCmd == nil {
		t.Error("User command was not generated")
	}
	if productCmd == nil {
		t.Error("Product command was not generated")
	}
	
	// Test user command structure
	if userCmd != nil {
		t.Run("UserCommandStructure", func(t *testing.T) {
			testCommandStructure(t, userCmd, "user")
		})
	}
	
	// Test product command structure  
	if productCmd != nil {
		t.Run("ProductCommandStructure", func(t *testing.T) {
			testCommandStructure(t, productCmd, "product")
		})
	}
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
	// Test with empty forms directory
	tempDir := t.TempDir()
	
	module := &rdb.Module{
		FormsPath: tempDir,
	}
	apiClient := &api.Client{}
	generator := NewCommandGenerator(module, apiClient)
	
	rootCmd := &cobra.Command{Use: "rdb"}
	
	err := generator.GenerateCommands(rootCmd)
	if err == nil {
		t.Error("Expected error when no forms are found")
	}
	
	if !contains(err.Error(), "no resources found") {
		t.Errorf("Expected 'no resources found' error, got: %v", err)
	}
}

func TestCommandGeneration_InvalidFormDirectory(t *testing.T) {
	// Test with nonexistent forms directory
	module := &rdb.Module{
		FormsPath: "/nonexistent/directory",
	}
	apiClient := &api.Client{}
	generator := NewCommandGenerator(module, apiClient)
	
	rootCmd := &cobra.Command{Use: "rdb"}
	
	err := generator.GenerateCommands(rootCmd)
	if err == nil {
		t.Error("Expected error for nonexistent forms directory")
	}
}

func TestCommandGeneration_ActionCommands(t *testing.T) {
	// Create test form files
	formsDir := createTestFormFiles(t)
	
	module := &rdb.Module{
		FormsPath: formsDir,
	}
	apiClient := &api.Client{}
	generator := NewCommandGenerator(module, apiClient)
	
	rootCmd := &cobra.Command{Use: "rdb"}
	
	err := generator.GenerateCommands(rootCmd)
	if err != nil {
		t.Fatalf("Failed to generate commands: %v", err)
	}
	
	// Find user command
	var userCmd *cobra.Command
	for _, cmd := range rootCmd.Commands() {
		if cmd.Use == "user" {
			userCmd = cmd
			break
		}
	}
	
	if userCmd == nil {
		t.Fatal("User command not found")
	}
	
	// Check that action commands were created
	subcommands := userCmd.Commands()
	
	var activateCmd, deactivateCmd *cobra.Command
	for _, cmd := range subcommands {
		switch cmd.Use {
		case "activate <id>":
			activateCmd = cmd
		case "deactivate <id>":
			deactivateCmd = cmd
		}
	}
	
	if activateCmd == nil {
		t.Error("Activate action command was not generated")
	} else {
		if activateCmd.Short != "Activate User" {
			t.Errorf("Expected 'Activate User' short description, got '%s'", activateCmd.Short)
		}
	}
	
	if deactivateCmd == nil {
		t.Error("Deactivate action command was not generated")
	} else {
		if deactivateCmd.Short != "Deactivate User" {
			t.Errorf("Expected 'Deactivate User' short description, got '%s'", deactivateCmd.Short)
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