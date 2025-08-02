package subcommands

import (
	"testing"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

func TestNewCreateGenerator(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	
	createGen := NewCreateGenerator(baseGen)
	
	if createGen == nil {
		t.Error("NewCreateGenerator should return non-nil generator")
	}
	
	if createGen.BaseGenerator != baseGen {
		t.Error("CreateGenerator should embed BaseGenerator")
	}
}

func TestCreateGenerator_AddSubcommand(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	createGen := NewCreateGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	formDef := createTestFormDefinition()
	
	// Add create subcommand
	createGen.AddSubcommand(parentCmd, "test_vms", formDef)
	
	// Check that create command was added
	createCmd, _, err := parentCmd.Find([]string{"create"})
	if err != nil {
		t.Errorf("Create command should be added: %v", err)
	}
	
	if createCmd.Use != "create" {
		t.Error("Create command should have 'create' as Use")
	}
	
	if createCmd.Short != "Create a new Test VM" {
		t.Errorf("Create command should have correct short description, got: %s", createCmd.Short)
	}
}

func TestCreateGenerator_AddSubcommand_Flags(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	createGen := NewCreateGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	// Create form definition with various field types
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "Test Resource",
		},
		Item: parser.ItemInfo{
			Title: "Test Item",
		},
		EditFields: map[string]parser.Field{
			"name": {
				Code:       "name",
				Title:      "Name",
				Type:       "text",
				Validation: "required",
			},
			"count": {
				Code:       "count",
				Title:      "Count",
				Type:       "number",
				Validation: "",
			},
			"active": {
				Code:       "active",
				Title:      "Active",
				Type:       "checkbox",
				Validation: "",
			},
		},
	}
	
	// Add create subcommand
	createGen.AddSubcommand(parentCmd, "test_resource", formDef)
	
	// Get the create command
	createCmd, _, err := parentCmd.Find([]string{"create"})
	if err != nil {
		t.Fatalf("Create command should be added: %v", err)
	}
	
	// Check that edit fields are added as flags
	nameFlag := createCmd.Flags().Lookup("name")
	if nameFlag == nil {
		t.Error("Create command should have 'name' flag")
	}
	
	countFlag := createCmd.Flags().Lookup("count")
	if countFlag == nil {
		t.Error("Create command should have 'count' flag")
	}
	
	activeFlag := createCmd.Flags().Lookup("active")
	if activeFlag == nil {
		t.Error("Create command should have 'active' flag")
	}
	
	// Check flag types
	if nameFlag.Value.Type() != "string" {
		t.Error("Text fields should be string flags")
	}
	
	if countFlag.Value.Type() != "int" {
		t.Error("Number fields should be int flags")
	}
	
	if activeFlag.Value.Type() != "bool" {
		t.Error("Checkbox fields should be bool flags")
	}
}

func TestCreateGenerator_AddSubcommand_NoEditFields(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	createGen := NewCreateGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	// Create form definition without edit fields
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "No Edit Resource",
		},
		Item: parser.ItemInfo{
			Title: "No Edit Item",
		},
		EditFields: map[string]parser.Field{}, // Empty edit fields
	}
	
	// Add create subcommand
	createGen.AddSubcommand(parentCmd, "no_edit", formDef)
	
	// Check that create command was still added
	createCmd, _, err := parentCmd.Find([]string{"create"})
	if err != nil {
		t.Errorf("Create command should be added even without edit fields: %v", err)
	}
	
	// Should still have the basic structure
	if createCmd.Use != "create" {
		t.Error("Create command should have correct Use even without edit fields")
	}
}

// RunE function tests require dependency injection to properly test
// The create.go RunE function directly instantiates validation.NewValidator() and other dependencies
// This makes comprehensive unit testing difficult without refactoring for dependency injection
//
// For now, we have comprehensive tests for:
// - Command structure and flags
// - Generator initialization
// - Edge cases like empty edit fields
//
// The RunE functionality is tested via integration tests rather than unit tests