package generator

import (
	"fmt"
	"strings"
	"testing"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"

	"github.com/spf13/cobra"
)

// This test file focuses on integration testing of the command generation
// with a simpler approach that doesn't require mocking the module

func TestCommandGeneratorIntegration(t *testing.T) {
	// Create a simple module with pre-populated form definitions
	module := &rdb.Module{
		CommonFormDefinitions: map[string]*parser.FormDefinition{
			"users": createSampleFormDefinition("users", "User", "/api/users"),
		},
		HostFormDefinitions: map[string]*parser.FormDefinition{
			"vms": createSampleFormDefinition("vms", "Virtual Machine", "/api/vms"),
		},
		FormDefinitions: map[string]*parser.FormDefinition{
			"users": createSampleFormDefinition("users", "User", "/api/users"),
			"vms":   createSampleFormDefinition("vms", "Virtual Machine", "/api/vms"),
		},
	}

	// Create API client
	apiClient := &api.Client{
		BaseURL:     "http://test.example.com",
		BearerToken: "test-token",
	}

	// Create generator
	generator := NewCommandGenerator(module, apiClient)

	// Create root command
	rootCmd := &cobra.Command{
		Use:   "test",
		Short: "Test CLI",
	}

	// Test generateResourceCommands
	t.Run("generateResourceCommands", func(t *testing.T) {
		// Create parent command
		parentCmd := &cobra.Command{
			Use:   "resources",
			Short: "Resource commands",
		}

		// Generate commands for common resources
		err := generator.generateResourceCommands(parentCmd, module.CommonFormDefinitions, "common")
		if err != nil {
			t.Errorf("Failed to generate resource commands: %v", err)
		}

		// Check that user command was created
		found := false
		for _, cmd := range parentCmd.Commands() {
			if cmd.Use == "user" {
				found = true
				// Check for subcommands
				hasCreate := false
				hasList := false
				hasView := false
				hasUpdate := false
				hasDelete := false

				for _, subCmd := range cmd.Commands() {
					switch {
					case startsWithString(subCmd.Use, "create"):
						hasCreate = true
					case subCmd.Use == "list":
						hasList = true
					case startsWithString(subCmd.Use, "view"):
						hasView = true
					case startsWithString(subCmd.Use, "update"):
						hasUpdate = true
					case startsWithString(subCmd.Use, "delete"):
						hasDelete = true
					}
				}

				if !hasCreate {
					t.Error("User command missing create subcommand")
				}
				if !hasList {
					t.Error("User command missing list subcommand")
				}
				if !hasView {
					t.Error("User command missing view subcommand")
				}
				if !hasUpdate {
					t.Error("User command missing update subcommand")
				}
				if !hasDelete {
					t.Error("User command missing delete subcommand")
				}
				break
			}
		}

		if !found {
			t.Error("User command not found in parent command")
		}
	})

	// Test generateFlatCommands
	t.Run("generateFlatCommands", func(t *testing.T) {
		err := generator.generateFlatCommands(rootCmd)
		if err != nil {
			t.Errorf("Failed to generate flat commands: %v", err)
		}

		// Check for user and vm commands
		hasUser := false
		hasVM := false

		for _, cmd := range rootCmd.Commands() {
			if cmd.Use == "user" {
				hasUser = true
			}
			if cmd.Use == "vm" {
				hasVM = true
			}
		}

		if !hasUser {
			t.Error("Flat user command not found")
		}
		if !hasVM {
			t.Error("Flat vm command not found")
		}
	})

	// Test sortFormsByPriority
	t.Run("sortFormsByPriority", func(t *testing.T) {
		forms := []string{
			"user_vms",
			"main_vms",
			"client_vms",
			"raw_data",
			"vms",
		}

		sorted := generator.sortFormsByPriority(forms)

		// Check expected order
		expectedOrder := []string{
			"main_vms",  // main forms first
			"vms",       // regular forms
			"raw_data",  // raw forms
			"user_vms",  // user forms
			"client_vms", // client forms last
		}

		if len(sorted) != len(expectedOrder) {
			t.Errorf("Expected %d forms, got %d", len(expectedOrder), len(sorted))
		}

		for i, expected := range expectedOrder {
			if i < len(sorted) && sorted[i] != expected {
				t.Errorf("At position %d: expected '%s', got '%s'", i, expected, sorted[i])
			}
		}
	})
}

func TestGenerateResourceCommandsEdgeCases(t *testing.T) {
	module := &rdb.Module{
		FormDefinitions: map[string]*parser.FormDefinition{},
	}

	apiClient := &api.Client{
		BaseURL:     "http://test.example.com",
		BearerToken: "test-token",
	}

	generator := NewCommandGenerator(module, apiClient)

	t.Run("empty forms map", func(t *testing.T) {
		parentCmd := &cobra.Command{
			Use:   "parent",
			Short: "Parent command",
		}

		err := generator.generateResourceCommands(parentCmd, map[string]*parser.FormDefinition{}, "common")
		if err != nil {
			t.Errorf("Should not error with empty forms map: %v", err)
		}

		if len(parentCmd.Commands()) != 0 {
			t.Error("Should not generate commands for empty forms map")
		}
	})

}

func TestGenerateFlatCommandsPriority(t *testing.T) {
	// Test that flat commands prioritize main forms over user/client forms
	module := &rdb.Module{
		CommonFormDefinitions: map[string]*parser.FormDefinition{
			"users":      createSampleFormDefinition("users", "Main User", "/api/users"),
			"user_users": createSampleFormDefinition("user_users", "User's User", "/api/user_users"),
		},
		HostFormDefinitions: map[string]*parser.FormDefinition{
			"vms":        createSampleFormDefinition("vms", "Main VM", "/api/vms"),
			"client_vms": createSampleFormDefinition("client_vms", "Client VM", "/api/client_vms"),
		},
		FormDefinitions: map[string]*parser.FormDefinition{
			"users":      createSampleFormDefinition("users", "Main User", "/api/users"),
			"user_users": createSampleFormDefinition("user_users", "User's User", "/api/user_users"),
			"vms":        createSampleFormDefinition("vms", "Main VM", "/api/vms"),
			"client_vms": createSampleFormDefinition("client_vms", "Client VM", "/api/client_vms"),
		},
	}

	apiClient := &api.Client{
		BaseURL:     "http://test.example.com",
		BearerToken: "test-token",
	}

	generator := NewCommandGenerator(module, apiClient)

	rootCmd := &cobra.Command{
		Use:   "test",
		Short: "Test CLI",
	}

	err := generator.generateFlatCommands(rootCmd)
	if err != nil {
		t.Fatalf("Failed to generate flat commands: %v", err)
	}

	// Check that main forms were used (not user/client forms)
	for _, cmd := range rootCmd.Commands() {
		if cmd.Use == "user" {
			// Should use the main "users" form, not "user_users"
			if !strings.Contains(cmd.Short, "Main User") {
				t.Errorf("User command should use main form, got: %s", cmd.Short)
			}
		}
		if cmd.Use == "vm" {
			// Should use the main "vms" form, not "client_vms"
			if !strings.Contains(cmd.Short, "Main VM") {
				t.Errorf("VM command should use main form, got: %s", cmd.Short)
			}
		}
	}
}

// Helper function to create a sample form definition
func startsWithString(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func createSampleFormDefinition(code, title, baseURL string) *parser.FormDefinition {
	return &parser.FormDefinition{
		Form: parser.FormInfo{
			Code:  code,
			Title: title + " resources",
		},
		Item: parser.ItemInfo{
			Code:  code[:len(code)-1],
			Title: title,
		},
		URLs: parser.URLInfo{
			Base: baseURL,
		},
		EditFields: map[string]parser.Field{
			"name": {
				Code:       "name",
				Title:      "Name",
				Type:       "text",
				Validation: "required",
			},
			"description": {
				Code:  "description",
				Title: "Description",
				Type:  "textarea",
			},
		},
		ListFields: map[string]parser.Field{
			"id": {
				Code:  "id",
				Title: "ID",
				Type:  "text",
			},
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
		},
		ViewFields: map[string]parser.Field{
			"id": {
				Code:  "id",
				Title: "ID",
				Type:  "text",
			},
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
			"description": {
				Code:  "description",
				Title: "Description",
				Type:  "textarea",
			},
		},
		FilterFields: map[string]parser.Field{
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
		},
	}
}


// Additional test to verify error handling
func TestGenerateCommandsErrorHandling(t *testing.T) {
	tests := []struct {
		name          string
		setupModule   func() *rdb.Module
		expectedError string
	}{
		{
			name: "nil form definitions map",
			setupModule: func() *rdb.Module {
				return &rdb.Module{
					CommonFormDefinitions: nil,
					HostFormDefinitions:   nil,
					FormDefinitions:       nil,
				}
			},
			expectedError: "", // Should handle gracefully
		},
		{
			name: "form with missing fields",
			setupModule: func() *rdb.Module {
				return &rdb.Module{
					FormDefinitions: map[string]*parser.FormDefinition{
						"test": {
							Form: parser.FormInfo{
								Code:  "test",
								Title: "Test",
							},
							// Missing other required fields
						},
					},
				}
			},
			expectedError: "", // Should handle gracefully
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			module := tt.setupModule()
			apiClient := &api.Client{
				BaseURL:     "http://test.example.com",
				BearerToken: "test-token",
			}
			generator := NewCommandGenerator(module, apiClient)

			rootCmd := &cobra.Command{
				Use:   "test",
				Short: "Test CLI",
			}

			// Test both command generation methods
			parentCmd := &cobra.Command{
				Use:   "parent",
				Short: "Parent",
			}

			// Should not panic
			_ = generator.generateResourceCommands(parentCmd, module.CommonFormDefinitions, "common")
			_ = generator.generateFlatCommands(rootCmd)

			// If we get here without panic, the test passes
		})
	}
}

// Test to check the coverage of max function
func TestMaxFunction(t *testing.T) {
	tests := []struct {
		a, b     int
		expected int
	}{
		{5, 3, 5},
		{3, 5, 5},
		{5, 5, 5},
		{-1, -5, -1},
		{0, 0, 0},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("max(%d,%d)", tt.a, tt.b), func(t *testing.T) {
			result := max(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("max(%d, %d) = %d, expected %d", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}