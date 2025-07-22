package subcommands

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

func TestNewDeleteGenerator(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	
	deleteGen := NewDeleteGenerator(baseGen)
	
	if deleteGen == nil {
		t.Error("NewDeleteGenerator should return non-nil generator")
	}
	
	if deleteGen.BaseGenerator != baseGen {
		t.Error("DeleteGenerator should embed BaseGenerator")
	}
}

func TestDeleteGenerator_AddSubcommand(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	deleteGen := NewDeleteGenerator(baseGen)
	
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
	}
	
	// Add delete subcommand
	deleteGen.AddSubcommand(parentCmd, "test_vms", formDef)
	
	// Check that delete command was added
	deleteCmd, _, err := parentCmd.Find([]string{"delete"})
	if err != nil {
		t.Errorf("Delete command should be added: %v", err)
	}
	
	if deleteCmd.Use != "delete <id>" {
		t.Errorf("Delete command should have 'delete <id>' as Use, got: %s", deleteCmd.Use)
	}
	
	if deleteCmd.Short != "Delete Test VM" {
		t.Errorf("Delete command should have correct short description, got: %s", deleteCmd.Short)
	}
	
	// Check that it requires exactly one argument
	if deleteCmd.Args == nil {
		t.Error("Delete command should have Args validation")
	}
}

func TestDeleteGenerator_AddSubcommand_Flags(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	deleteGen := NewDeleteGenerator(baseGen)
	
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
	
	// Add delete subcommand
	deleteGen.AddSubcommand(parentCmd, "test_users", formDef)
	
	// Get the delete command
	deleteCmd, _, err := parentCmd.Find([]string{"delete"})
	if err != nil {
		t.Fatalf("Delete command should be added: %v", err)
	}
	
	// Check that force flag is added
	forceFlag := deleteCmd.Flags().Lookup("force")
	if forceFlag == nil {
		t.Error("Delete command should have 'force' flag")
	}
	
	// Check flag type and default value
	if forceFlag.Value.Type() != "bool" {
		t.Error("Force flag should be bool type")
	}
	
	if forceFlag.DefValue != "false" {
		t.Error("Force flag should default to false")
	}
}

func TestDeleteGenerator_AddSubcommand_CommandValidation(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	deleteGen := NewDeleteGenerator(baseGen)
	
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
	
	// Add delete subcommand
	deleteGen.AddSubcommand(parentCmd, "products", formDef)
	
	// Get the delete command
	deleteCmd, _, err := parentCmd.Find([]string{"delete"})
	if err != nil {
		t.Fatalf("Delete command should be added: %v", err)
	}
	
	// Test that command requires exactly one argument
	testCases := []struct {
		name     string
		args     []string
		hasError bool
	}{
		{"No arguments", []string{}, true},
		{"One argument", []string{"123"}, false},
		{"Too many arguments", []string{"123", "456"}, true},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := deleteCmd.Args(deleteCmd, tc.args)
			if tc.hasError && err == nil {
				t.Error("Expected argument validation error")
			}
			if !tc.hasError && err != nil {
				t.Errorf("Unexpected argument validation error: %v", err)
			}
		})
	}
}

func TestDeleteGenerator_AddSubcommand_EmptyFormDefinition(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	deleteGen := NewDeleteGenerator(baseGen)
	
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
	
	// Add delete subcommand
	deleteGen.AddSubcommand(parentCmd, "minimal", formDef)
	
	// Check that delete command was still added
	deleteCmd, _, err := parentCmd.Find([]string{"delete"})
	if err != nil {
		t.Errorf("Delete command should be added even with empty form definition: %v", err)
	}
	
	// Should still have the basic structure
	if deleteCmd.Use != "delete <id>" {
		t.Error("Delete command should have correct Use even with empty form definition")
	}
}

func TestDeleteGenerator_AddSubcommand_UnicodeTitles(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	deleteGen := NewDeleteGenerator(baseGen)
	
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
	
	// Add delete subcommand
	deleteGen.AddSubcommand(parentCmd, "users_unicode", formDef)
	
	// Get the delete command
	deleteCmd, _, err := parentCmd.Find([]string{"delete"})
	if err != nil {
		t.Fatalf("Delete command should be added: %v", err)
	}
	
	// Check that unicode is handled correctly
	expectedShort := "Delete 用户"
	if deleteCmd.Short != expectedShort {
		t.Errorf("Delete command should handle unicode titles, expected: %s, got: %s", expectedShort, deleteCmd.Short)
	}
}

func TestDeleteGenerator_AddSubcommand_MultipleCommands(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	deleteGen := NewDeleteGenerator(baseGen)
	
	// Add multiple delete commands to different parents
	formDef1 := &parser.FormDefinition{
		Form: parser.FormInfo{Title: "Users"},
		Item: parser.ItemInfo{Title: "User"},
	}
	
	formDef2 := &parser.FormDefinition{
		Form: parser.FormInfo{Title: "Products"},
		Item: parser.ItemInfo{Title: "Product"},
	}
	
	// Add two delete commands to different parents
	parentCmd1 := &cobra.Command{Use: "users"}
	parentCmd2 := &cobra.Command{Use: "products"}
	
	deleteGen.AddSubcommand(parentCmd1, "users", formDef1)
	deleteGen.AddSubcommand(parentCmd2, "products", formDef2)
	
	// Each parent should have one delete command
	commands1 := parentCmd1.Commands()
	commands2 := parentCmd2.Commands()
	
	if len(commands1) != 1 {
		t.Errorf("Expected 1 command in parentCmd1, got %d", len(commands1))
	}
	
	if len(commands2) != 1 {
		t.Errorf("Expected 1 command in parentCmd2, got %d", len(commands2))
	}
	
	if commands1[0].Use != "delete <id>" {
		t.Error("First parent should have delete command")
	}
	
	if commands2[0].Use != "delete <id>" {
		t.Error("Second parent should have delete command")
	}
}

func TestDeleteGenerator_AddSubcommand_EdgeCases(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	deleteGen := NewDeleteGenerator(baseGen)
	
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
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create fresh parent command for each test
			parentCmd := &cobra.Command{
				Use: "resource",
			}
			
			// Should not panic or error
			deleteGen.AddSubcommand(parentCmd, tc.formName, tc.formDef)
			
			// Verify command was added
			deleteCmd, _, err := parentCmd.Find([]string{"delete"})
			if err != nil {
				t.Errorf("Delete command should be added for %s: %v", tc.name, err)
			}
			
			// Basic sanity check
			if deleteCmd.Use != "delete <id>" {
				t.Errorf("Delete command should have correct Use for %s", tc.name)
			}
		})
	}
}