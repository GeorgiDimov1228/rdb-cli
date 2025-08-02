package subcommands

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

func TestNewFieldsGenerator(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	
	fieldsGen := NewFieldsGenerator(baseGen)
	
	if fieldsGen == nil {
		t.Error("NewFieldsGenerator should return non-nil generator")
	}
	
	if fieldsGen.BaseGenerator != baseGen {
		t.Error("FieldsGenerator should embed BaseGenerator")
	}
	
	if fieldsGen.DisplayEngine == nil {
		t.Error("FieldsGenerator should initialize DisplayEngine")
	}
}

func TestFieldsGenerator_AddSubcommand(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	fieldsGen := NewFieldsGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "Test VMs",
		},
		Item: parser.ItemInfo{
			Title: "Test VM",
		},
		EditFields: map[string]parser.Field{
			"name": {
				Code:       "name",
				Title:      "Name",
				Type:       "text",
				Validation: "required",
			},
		},
	}
	
	// Add fields subcommand
	fieldsGen.AddSubcommand(parentCmd, "test_vms", formDef)
	
	// Check that fields command was added
	fieldsCmd, _, err := parentCmd.Find([]string{"fields"})
	if err != nil {
		t.Errorf("Fields command should be added: %v", err)
	}
	
	if fieldsCmd.Use != "fields" {
		t.Errorf("Fields command should have 'fields' as Use, got: %s", fieldsCmd.Use)
	}
	
	expectedShort := "Show all Test VMs fields"
	if fieldsCmd.Short != expectedShort {
		t.Errorf("Fields command should have correct short description, expected: %s, got: %s", expectedShort, fieldsCmd.Short)
	}
	
	expectedLong := "Display comprehensive information about all available fields for Test VMs resources"
	if fieldsCmd.Long != expectedLong {
		t.Errorf("Fields command should have correct long description, expected: %s, got: %s", expectedLong, fieldsCmd.Long)
	}
}

func TestFieldsGenerator_AddSubcommand_Flags(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	fieldsGen := NewFieldsGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "Test Users",
		},
		Item: parser.ItemInfo{
			Title: "Test User",
		},
	}
	
	// Add fields subcommand
	fieldsGen.AddSubcommand(parentCmd, "test_users", formDef)
	
	// Get the fields command
	fieldsCmd, _, err := parentCmd.Find([]string{"fields"})
	if err != nil {
		t.Fatalf("Fields command should be added: %v", err)
	}
	
	// Check that required flag is added
	requiredFlag := fieldsCmd.Flags().Lookup("required")
	if requiredFlag == nil {
		t.Error("Fields command should have 'required' flag")
	}
	
	// Check that format flag is added
	formatFlag := fieldsCmd.Flags().Lookup("format")
	if formatFlag == nil {
		t.Error("Fields command should have 'format' flag")
	}
	
	// Check flag types and default values
	if requiredFlag.Value.Type() != "bool" {
		t.Error("Required flag should be bool type")
	}
	
	if requiredFlag.DefValue != "false" {
		t.Error("Required flag should default to false")
	}
	
	if formatFlag.Value.Type() != "string" {
		t.Error("Format flag should be string type")
	}
	
	if formatFlag.DefValue != "table" {
		t.Error("Format flag should default to 'table'")
	}
}

func TestFieldsGenerator_AddSubcommand_CommandStructure(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	fieldsGen := NewFieldsGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "Test Products",
		},
		Item: parser.ItemInfo{
			Title: "Product",
		},
	}
	
	// Add fields subcommand
	fieldsGen.AddSubcommand(parentCmd, "products", formDef)
	
	// Get the fields command
	fieldsCmd, _, err := parentCmd.Find([]string{"fields"})
	if err != nil {
		t.Fatalf("Fields command should be added: %v", err)
	}
	
	// Test that command accepts no arguments by default
	if fieldsCmd.Args != nil {
		// The command should not have specific argument requirements
		err := fieldsCmd.Args(fieldsCmd, []string{})
		if err != nil {
			t.Errorf("Fields command should accept no arguments: %v", err)
		}
		
		// Should also accept arguments without error if Args is set
		err = fieldsCmd.Args(fieldsCmd, []string{"extra", "args"})
		if err != nil {
			t.Errorf("Fields command should be flexible with arguments: %v", err)
		}
	}
	
	// Check that RunE is set
	if fieldsCmd.RunE == nil {
		t.Error("Fields command should have RunE function")
	}
}

func TestFieldsGenerator_AddSubcommand_EmptyFormDefinition(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	fieldsGen := NewFieldsGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	// Create minimal form definition
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "",
		},
		Item: parser.ItemInfo{
			Title: "",
		},
	}
	
	// Add fields subcommand
	fieldsGen.AddSubcommand(parentCmd, "minimal", formDef)
	
	// Check that fields command was still added
	fieldsCmd, _, err := parentCmd.Find([]string{"fields"})
	if err != nil {
		t.Errorf("Fields command should be added even with empty form definition: %v", err)
	}
	
	// Should still have the basic structure
	if fieldsCmd.Use != "fields" {
		t.Error("Fields command should have correct Use even with empty form definition")
	}
	
	expectedShort := "Show all  fields"
	if fieldsCmd.Short != expectedShort {
		t.Errorf("Fields command should handle empty title, expected: %s, got: %s", expectedShort, fieldsCmd.Short)
	}
}

func TestFieldsGenerator_AddSubcommand_UnicodeTitles(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	fieldsGen := NewFieldsGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "用户管理",
		},
		Item: parser.ItemInfo{
			Title: "用户",
		},
	}
	
	// Add fields subcommand
	fieldsGen.AddSubcommand(parentCmd, "users_unicode", formDef)
	
	// Get the fields command
	fieldsCmd, _, err := parentCmd.Find([]string{"fields"})
	if err != nil {
		t.Fatalf("Fields command should be added: %v", err)
	}
	
	// Check that unicode is handled correctly
	expectedShort := "Show all 用户管理 fields"
	if fieldsCmd.Short != expectedShort {
		t.Errorf("Fields command should handle unicode titles, expected: %s, got: %s", expectedShort, fieldsCmd.Short)
	}
	
	expectedLong := "Display comprehensive information about all available fields for 用户管理 resources"
	if fieldsCmd.Long != expectedLong {
		t.Errorf("Fields command should handle unicode in long description, expected: %s, got: %s", expectedLong, fieldsCmd.Long)
	}
}

func TestFieldsGenerator_AddSubcommand_MultipleCommands(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	fieldsGen := NewFieldsGenerator(baseGen)
	
	// Add fields commands to different parents
	formDef1 := &parser.FormDefinition{
		Form: parser.FormInfo{Title: "Users"},
		Item: parser.ItemInfo{Title: "User"},
	}
	
	formDef2 := &parser.FormDefinition{
		Form: parser.FormInfo{Title: "Products"},
		Item: parser.ItemInfo{Title: "Product"},
	}
	
	// Add two fields commands to different parents
	parentCmd1 := &cobra.Command{Use: "users"}
	parentCmd2 := &cobra.Command{Use: "products"}
	
	fieldsGen.AddSubcommand(parentCmd1, "users", formDef1)
	fieldsGen.AddSubcommand(parentCmd2, "products", formDef2)
	
	// Each parent should have one fields command
	commands1 := parentCmd1.Commands()
	commands2 := parentCmd2.Commands()
	
	if len(commands1) != 1 {
		t.Errorf("Expected 1 command in parentCmd1, got %d", len(commands1))
	}
	
	if len(commands2) != 1 {
		t.Errorf("Expected 1 command in parentCmd2, got %d", len(commands2))
	}
	
	if commands1[0].Use != "fields" {
		t.Error("First parent should have fields command")
	}
	
	if commands2[0].Use != "fields" {
		t.Error("Second parent should have fields command")
	}
}

func TestFieldsGenerator_AddSubcommand_EdgeCases(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	fieldsGen := NewFieldsGenerator(baseGen)
	
	testCases := []struct {
		name     string
		formDef  *parser.FormDefinition
		formName string
	}{
		{
			name: "Very long titles",
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: strings.Repeat("LongTitle", 20)},
				Item: parser.ItemInfo{Title: strings.Repeat("LongItem", 20)},
			},
			formName: "long_form",
		},
		{
			name: "Special characters in titles",
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Special!@#$%^&*()"},
				Item: parser.ItemInfo{Title: "Item!@#$%"},
			},
			formName: "special_form",
		},
		{
			name: "Numbers in titles",
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Form123"},
				Item: parser.ItemInfo{Title: "Item456"},
			},
			formName: "numeric_form",
		},
		{
			name: "Whitespace in titles",
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "  Spaced Form  "},
				Item: parser.ItemInfo{Title: "  Spaced Item  "},
			},
			formName: "spaced_form",
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create fresh parent command for each test
			parentCmd := &cobra.Command{
				Use: "resource",
			}
			
			// Should not panic or error
			fieldsGen.AddSubcommand(parentCmd, tc.formName, tc.formDef)
			
			// Verify command was added
			fieldsCmd, _, err := parentCmd.Find([]string{"fields"})
			if err != nil {
				t.Errorf("Fields command should be added for %s: %v", tc.name, err)
			}
			
			// Basic sanity check
			if fieldsCmd.Use != "fields" {
				t.Errorf("Fields command should have correct Use for %s", tc.name)
			}
		})
	}
}

func TestFieldsGenerator_AddSubcommand_FlagValidation(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	fieldsGen := NewFieldsGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{Title: "Test"},
		Item: parser.ItemInfo{Title: "Item"},
	}
	
	// Add fields subcommand
	fieldsGen.AddSubcommand(parentCmd, "test", formDef)
	
	// Get the fields command
	fieldsCmd, _, err := parentCmd.Find([]string{"fields"})
	if err != nil {
		t.Fatalf("Fields command should be added: %v", err)
	}
	
	// Test flag interactions
	flags := fieldsCmd.Flags()
	
	// Test setting required flag
	err = flags.Set("required", "true")
	if err != nil {
		t.Errorf("Should be able to set required flag to true: %v", err)
	}
	
	// Test setting format flag to valid values
	validFormats := []string{"table", "json", "yaml"}
	for _, format := range validFormats {
		err = flags.Set("format", format)
		if err != nil {
			t.Errorf("Should be able to set format flag to %s: %v", format, err)
		}
	}
	
	// Test setting format flag to potentially invalid value (should still work as it's a string flag)
	err = flags.Set("format", "invalid")
	if err != nil {
		t.Errorf("Should be able to set format flag to any string: %v", err)
	}
}