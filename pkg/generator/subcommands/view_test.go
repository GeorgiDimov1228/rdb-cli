package subcommands

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

func TestNewViewGenerator(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	
	viewGen := NewViewGenerator(baseGen)
	
	if viewGen == nil {
		t.Error("NewViewGenerator should return non-nil generator")
	}
	
	if viewGen.BaseGenerator != baseGen {
		t.Error("ViewGenerator should embed BaseGenerator")
	}
}

func TestViewGenerator_AddSubcommand(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	viewGen := NewViewGenerator(baseGen)
	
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
		ViewFields: map[string]parser.Field{
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
			"status": {
				Code:  "status",
				Title: "Status",
				Type:  "text",
			},
		},
	}
	
	// Add view subcommand
	viewGen.AddSubcommand(parentCmd, "test_vms", formDef)
	
	// Check that view command was added
	viewCmd, _, err := parentCmd.Find([]string{"view"})
	if err != nil {
		t.Errorf("View command should be added: %v", err)
	}
	
	if viewCmd.Use != "view <id>" {
		t.Errorf("View command should have 'view <id>' as Use, got: %s", viewCmd.Use)
	}
	
	if viewCmd.Short != "View Test VM details" {
		t.Errorf("View command should have correct short description, got: %s", viewCmd.Short)
	}
	
	// Check that it requires exactly one argument
	if viewCmd.Args == nil {
		t.Error("View command should have Args validation")
	}
}

func TestViewGenerator_AddSubcommand_CommandValidation(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	viewGen := NewViewGenerator(baseGen)
	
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
	
	// Add view subcommand
	viewGen.AddSubcommand(parentCmd, "products", formDef)
	
	// Get the view command
	viewCmd, _, err := parentCmd.Find([]string{"view"})
	if err != nil {
		t.Fatalf("View command should be added: %v", err)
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
			err := viewCmd.Args(viewCmd, tc.args)
			if tc.hasError && err == nil {
				t.Error("Expected argument validation error")
			}
			if !tc.hasError && err != nil {
				t.Errorf("Unexpected argument validation error: %v", err)
			}
		})
	}
}

func TestViewGenerator_AddSubcommand_RunE(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	viewGen := NewViewGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "Test Users",
		},
		Item: parser.ItemInfo{
			Title: "User",
		},
	}
	
	// Add view subcommand
	viewGen.AddSubcommand(parentCmd, "test_users", formDef)
	
	// Get the view command
	viewCmd, _, err := parentCmd.Find([]string{"view"})
	if err != nil {
		t.Fatalf("View command should be added: %v", err)
	}
	
	// Check that RunE is set
	if viewCmd.RunE == nil {
		t.Error("View command should have RunE function")
	}
}

func TestViewGenerator_AddSubcommand_EmptyFormDefinition(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	viewGen := NewViewGenerator(baseGen)
	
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
	
	// Add view subcommand
	viewGen.AddSubcommand(parentCmd, "minimal", formDef)
	
	// Check that view command was still added
	viewCmd, _, err := parentCmd.Find([]string{"view"})
	if err != nil {
		t.Errorf("View command should be added even with empty form definition: %v", err)
	}
	
	// Should still have the basic structure
	if viewCmd.Use != "view <id>" {
		t.Error("View command should have correct Use even with empty form definition")
	}
	
	expectedShort := "View  details"
	if viewCmd.Short != expectedShort {
		t.Errorf("View command should handle empty title, expected: %s, got: %s", expectedShort, viewCmd.Short)
	}
}

func TestViewGenerator_AddSubcommand_UnicodeTitles(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	viewGen := NewViewGenerator(baseGen)
	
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
	
	// Add view subcommand
	viewGen.AddSubcommand(parentCmd, "users_unicode", formDef)
	
	// Get the view command
	viewCmd, _, err := parentCmd.Find([]string{"view"})
	if err != nil {
		t.Fatalf("View command should be added: %v", err)
	}
	
	// Check that unicode is handled correctly
	expectedShort := "View 用户 details"
	if viewCmd.Short != expectedShort {
		t.Errorf("View command should handle unicode titles, expected: %s, got: %s", expectedShort, viewCmd.Short)
	}
}

func TestViewGenerator_AddSubcommand_MultipleCommands(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	viewGen := NewViewGenerator(baseGen)
	
	// Add view commands to different parents
	formDef1 := &parser.FormDefinition{
		Form: parser.FormInfo{Title: "Users"},
		Item: parser.ItemInfo{Title: "User"},
	}
	
	formDef2 := &parser.FormDefinition{
		Form: parser.FormInfo{Title: "Products"},
		Item: parser.ItemInfo{Title: "Product"},
	}
	
	// Add two view commands to different parents
	parentCmd1 := &cobra.Command{Use: "users"}
	parentCmd2 := &cobra.Command{Use: "products"}
	
	viewGen.AddSubcommand(parentCmd1, "users", formDef1)
	viewGen.AddSubcommand(parentCmd2, "products", formDef2)
	
	// Each parent should have one view command
	commands1 := parentCmd1.Commands()
	commands2 := parentCmd2.Commands()
	
	if len(commands1) != 1 {
		t.Errorf("Expected 1 command in parentCmd1, got %d", len(commands1))
	}
	
	if len(commands2) != 1 {
		t.Errorf("Expected 1 command in parentCmd2, got %d", len(commands2))
	}
	
	if commands1[0].Use != "view <id>" {
		t.Error("First parent should have view command")
	}
	
	if commands2[0].Use != "view <id>" {
		t.Error("Second parent should have view command")
	}
}

func TestViewGenerator_AddSubcommand_EdgeCases(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	viewGen := NewViewGenerator(baseGen)
	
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
		{
			name: "With view fields",
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Test Form"},
				Item: parser.ItemInfo{Title: "Test Item"},
				ViewFields: map[string]parser.Field{
					"id":     {Code: "id", Title: "ID", Type: "text"},
					"name":   {Code: "name", Title: "Name", Type: "text"},
					"status": {Code: "status", Title: "Status", Type: "text"},
				},
			},
			formName: "with_view_fields",
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create fresh parent command for each test
			parentCmd := &cobra.Command{
				Use: "resource",
			}
			
			// Should not panic or error
			viewGen.AddSubcommand(parentCmd, tc.formName, tc.formDef)
			
			// Verify command was added
			viewCmd, _, err := parentCmd.Find([]string{"view"})
			if err != nil {
				t.Errorf("View command should be added for %s: %v", tc.name, err)
			}
			
			// Basic sanity check
			if viewCmd.Use != "view <id>" {
				t.Errorf("View command should have correct Use for %s", tc.name)
			}
		})
	}
}

func TestViewGenerator_AddSubcommand_WithViewFields(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	viewGen := NewViewGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	// Create form definition with view fields
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "Test Products",
		},
		Item: parser.ItemInfo{
			Title: "Product",
		},
		ViewFields: map[string]parser.Field{
			"id": {
				Code:  "id",
				Title: "ID",
				Type:  "number",
			},
			"name": {
				Code:  "name",
				Title: "Product Name",
				Type:  "text",
			},
			"price": {
				Code:  "price",
				Title: "Price",
				Type:  "number",
			},
			"description": {
				Code:  "description",
				Title: "Description",
				Type:  "textarea",
			},
			"active": {
				Code:  "active",
				Title: "Active Status",
				Type:  "checkbox",
			},
		},
	}
	
	// Add view subcommand
	viewGen.AddSubcommand(parentCmd, "products", formDef)
	
	// Get the view command
	viewCmd, _, err := parentCmd.Find([]string{"view"})
	if err != nil {
		t.Fatalf("View command should be added: %v", err)
	}
	
	// Check basic command structure
	if viewCmd.Use != "view <id>" {
		t.Error("View command should have correct Use")
	}
	
	if viewCmd.Short != "View Product details" {
		t.Errorf("View command should have correct short description, got: %s", viewCmd.Short)
	}
	
	// Check that RunE is set
	if viewCmd.RunE == nil {
		t.Error("View command should have RunE function")
	}
}

func TestViewGenerator_AddSubcommand_NoViewFields(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	viewGen := NewViewGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	// Create form definition without view fields
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "No View Resource",
		},
		Item: parser.ItemInfo{
			Title: "No View Item",
		},
		ViewFields: make(map[string]parser.Field), // Empty view fields
	}
	
	// Add view subcommand
	viewGen.AddSubcommand(parentCmd, "no_view", formDef)
	
	// Check that view command was still added
	viewCmd, _, err := parentCmd.Find([]string{"view"})
	if err != nil {
		t.Errorf("View command should be added even without view fields: %v", err)
	}
	
	// Should still have the basic structure
	if viewCmd.Use != "view <id>" {
		t.Error("View command should have correct Use even without view fields")
	}
	
	if viewCmd.Short != "View No View Item details" {
		t.Errorf("View command should have correct short description even without view fields, got: %s", viewCmd.Short)
	}
}