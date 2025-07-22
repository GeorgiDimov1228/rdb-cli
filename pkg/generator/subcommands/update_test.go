package subcommands

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

func TestNewUpdateGenerator(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	
	updateGen := NewUpdateGenerator(baseGen)
	
	if updateGen == nil {
		t.Error("NewUpdateGenerator should return non-nil generator")
	}
	
	if updateGen.BaseGenerator != baseGen {
		t.Error("UpdateGenerator should embed BaseGenerator")
	}
}

func TestUpdateGenerator_AddSubcommand(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	updateGen := NewUpdateGenerator(baseGen)
	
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
	
	// Add update subcommand
	updateGen.AddSubcommand(parentCmd, "test_vms", formDef)
	
	// Check that update command was added
	updateCmd, _, err := parentCmd.Find([]string{"update"})
	if err != nil {
		t.Errorf("Update command should be added: %v", err)
	}
	
	if updateCmd.Use != "update <id>" {
		t.Errorf("Update command should have 'update <id>' as Use, got: %s", updateCmd.Use)
	}
	
	if updateCmd.Short != "Update Test VM" {
		t.Errorf("Update command should have correct short description, got: %s", updateCmd.Short)
	}
	
	// Check that it requires exactly one argument
	if updateCmd.Args == nil {
		t.Error("Update command should have Args validation")
	}
}

func TestUpdateGenerator_AddSubcommand_Flags(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	updateGen := NewUpdateGenerator(baseGen)
	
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
			"description": {
				Code:       "description",
				Title:      "Description",
				Type:       "textarea",
				Validation: "",
			},
			"email": {
				Code:       "email",
				Title:      "Email",
				Type:       "email",
				Validation: "",
			},
			"website": {
				Code:       "website",
				Title:      "Website",
				Type:       "url",
				Validation: "",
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
			"category": {
				Code:       "category",
				Title:      "Category",
				Type:       "select",
				Validation: "",
			},
			"subcategory": {
				Code:       "subcategory",
				Title:      "Subcategory",
				Type:       "dependentselect",
				Validation: "",
			},
		},
	}
	
	// Add update subcommand
	updateGen.AddSubcommand(parentCmd, "test_resource", formDef)
	
	// Get the update command
	updateCmd, _, err := parentCmd.Find([]string{"update"})
	if err != nil {
		t.Fatalf("Update command should be added: %v", err)
	}
	
	// Check that edit fields are added as flags
	testCases := []struct {
		fieldName    string
		expectedType string
	}{
		{"name", "string"},
		{"description", "string"},
		{"email", "string"},
		{"website", "string"},
		{"count", "string"},
		{"active", "bool"},
		{"category", "string"},
		{"subcategory", "string"},
	}
	
	for _, tc := range testCases {
		flag := updateCmd.Flags().Lookup(tc.fieldName)
		if flag == nil {
			t.Errorf("Update command should have '%s' flag", tc.fieldName)
			continue
		}
		
		if flag.Value.Type() != tc.expectedType {
			t.Errorf("Field %s should be %s flag, got %s", tc.fieldName, tc.expectedType, flag.Value.Type())
		}
	}
}

func TestUpdateGenerator_AddSubcommand_CommandValidation(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	updateGen := NewUpdateGenerator(baseGen)
	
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
		EditFields: map[string]parser.Field{
			"name": {Code: "name", Title: "Name", Type: "text"},
		},
	}
	
	// Add update subcommand
	updateGen.AddSubcommand(parentCmd, "products", formDef)
	
	// Get the update command
	updateCmd, _, err := parentCmd.Find([]string{"update"})
	if err != nil {
		t.Fatalf("Update command should be added: %v", err)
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
			err := updateCmd.Args(updateCmd, tc.args)
			if tc.hasError && err == nil {
				t.Error("Expected argument validation error")
			}
			if !tc.hasError && err != nil {
				t.Errorf("Unexpected argument validation error: %v", err)
			}
		})
	}
}

func TestUpdateGenerator_AddSubcommand_RunE(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	updateGen := NewUpdateGenerator(baseGen)
	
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
		EditFields: map[string]parser.Field{
			"name": {Code: "name", Title: "Name", Type: "text"},
		},
	}
	
	// Add update subcommand
	updateGen.AddSubcommand(parentCmd, "test_users", formDef)
	
	// Get the update command
	updateCmd, _, err := parentCmd.Find([]string{"update"})
	if err != nil {
		t.Fatalf("Update command should be added: %v", err)
	}
	
	// Check that RunE is set
	if updateCmd.RunE == nil {
		t.Error("Update command should have RunE function")
	}
}

func TestUpdateGenerator_AddSubcommand_NoEditFields(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	updateGen := NewUpdateGenerator(baseGen)
	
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
	
	// Add update subcommand
	updateGen.AddSubcommand(parentCmd, "no_edit", formDef)
	
	// Check that update command was still added
	updateCmd, _, err := parentCmd.Find([]string{"update"})
	if err != nil {
		t.Errorf("Update command should be added even without edit fields: %v", err)
	}
	
	// Should still have the basic structure
	if updateCmd.Use != "update <id>" {
		t.Error("Update command should have correct Use even without edit fields")
	}
}

func TestUpdateGenerator_AddSubcommand_EmptyFormDefinition(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	updateGen := NewUpdateGenerator(baseGen)
	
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
		EditFields: make(map[string]parser.Field),
	}
	
	// Add update subcommand
	updateGen.AddSubcommand(parentCmd, "minimal", formDef)
	
	// Check that update command was still added
	updateCmd, _, err := parentCmd.Find([]string{"update"})
	if err != nil {
		t.Errorf("Update command should be added even with empty form definition: %v", err)
	}
	
	// Should still have the basic structure
	if updateCmd.Use != "update <id>" {
		t.Error("Update command should have correct Use even with empty form definition")
	}
}

func TestUpdateGenerator_AddSubcommand_UnicodeTitles(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	updateGen := NewUpdateGenerator(baseGen)
	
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
		EditFields: map[string]parser.Field{
			"name": {Code: "name", Title: "姓名", Type: "text"},
		},
	}
	
	// Add update subcommand
	updateGen.AddSubcommand(parentCmd, "users_unicode", formDef)
	
	// Get the update command
	updateCmd, _, err := parentCmd.Find([]string{"update"})
	if err != nil {
		t.Fatalf("Update command should be added: %v", err)
	}
	
	// Check that unicode is handled correctly
	expectedShort := "Update 用户"
	if updateCmd.Short != expectedShort {
		t.Errorf("Update command should handle unicode titles, expected: %s, got: %s", expectedShort, updateCmd.Short)
	}
	
	// Check that field flags are created with unicode titles
	nameFlag := updateCmd.Flags().Lookup("name")
	if nameFlag == nil {
		t.Error("Should create flag for unicode field name")
	}
	
	if nameFlag.Usage != "姓名" {
		t.Errorf("Flag should have unicode usage text, expected: 姓名, got: %s", nameFlag.Usage)
	}
}

func TestUpdateGenerator_AddSubcommand_EdgeCases(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	updateGen := NewUpdateGenerator(baseGen)
	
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
				EditFields: map[string]parser.Field{
					"field": {Code: "field", Title: "Field", Type: "text"},
				},
			},
			formName: "long_form",
		},
		{
			name: "Special characters in titles",
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Special!@#$%^&*()"},
				Item: parser.ItemInfo{Title: "Item!@#$%"},
				EditFields: map[string]parser.Field{
					"special": {Code: "special", Title: "Special!@#", Type: "text"},
				},
			},
			formName: "special_form",
		},
		{
			name: "Numbers in titles and field names",
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Form123"},
				Item: parser.ItemInfo{Title: "Item456"},
				EditFields: map[string]parser.Field{
					"field123": {Code: "field123", Title: "Field456", Type: "number"},
				},
			},
			formName: "numeric_form",
		},
		{
			name: "Mixed field types",
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Mixed"},
				Item: parser.ItemInfo{Title: "Mixed Item"},
				EditFields: map[string]parser.Field{
					"text_field":      {Code: "text_field", Title: "Text", Type: "text"},
					"textarea_field":  {Code: "textarea_field", Title: "Textarea", Type: "textarea"},
					"email_field":     {Code: "email_field", Title: "Email", Type: "email"},
					"url_field":       {Code: "url_field", Title: "URL", Type: "url"},
					"number_field":    {Code: "number_field", Title: "Number", Type: "number"},
					"checkbox_field":  {Code: "checkbox_field", Title: "Checkbox", Type: "checkbox"},
					"select_field":    {Code: "select_field", Title: "Select", Type: "select"},
					"dependent_field": {Code: "dependent_field", Title: "Dependent", Type: "dependentselect"},
				},
			},
			formName: "mixed_form",
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create fresh parent command for each test
			parentCmd := &cobra.Command{
				Use: "resource",
			}
			
			// Should not panic or error
			updateGen.AddSubcommand(parentCmd, tc.formName, tc.formDef)
			
			// Verify command was added
			updateCmd, _, err := parentCmd.Find([]string{"update"})
			if err != nil {
				t.Errorf("Update command should be added for %s: %v", tc.name, err)
			}
			
			// Basic sanity check
			if updateCmd.Use != "update <id>" {
				t.Errorf("Update command should have correct Use for %s", tc.name)
			}
			
			// Verify all edit fields became flags
			for fieldCode := range tc.formDef.EditFields {
				flag := updateCmd.Flags().Lookup(fieldCode)
				if flag == nil {
					t.Errorf("Field %s should become a flag for %s", fieldCode, tc.name)
				}
			}
		})
	}
}

func TestUpdateGenerator_AddSubcommand_MultipleCommands(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	updateGen := NewUpdateGenerator(baseGen)
	
	// Add update commands to different parents
	formDef1 := &parser.FormDefinition{
		Form: parser.FormInfo{Title: "Users"},
		Item: parser.ItemInfo{Title: "User"},
		EditFields: map[string]parser.Field{
			"name": {Code: "name", Title: "Name", Type: "text"},
		},
	}
	
	formDef2 := &parser.FormDefinition{
		Form: parser.FormInfo{Title: "Products"},
		Item: parser.ItemInfo{Title: "Product"},
		EditFields: map[string]parser.Field{
			"price": {Code: "price", Title: "Price", Type: "number"},
		},
	}
	
	// Add two update commands to different parents
	parentCmd1 := &cobra.Command{Use: "users"}
	parentCmd2 := &cobra.Command{Use: "products"}
	
	updateGen.AddSubcommand(parentCmd1, "users", formDef1)
	updateGen.AddSubcommand(parentCmd2, "products", formDef2)
	
	// Each parent should have one update command
	commands1 := parentCmd1.Commands()
	commands2 := parentCmd2.Commands()
	
	if len(commands1) != 1 {
		t.Errorf("Expected 1 command in parentCmd1, got %d", len(commands1))
	}
	
	if len(commands2) != 1 {
		t.Errorf("Expected 1 command in parentCmd2, got %d", len(commands2))
	}
	
	if commands1[0].Use != "update <id>" {
		t.Error("First parent should have update command")
	}
	
	if commands2[0].Use != "update <id>" {
		t.Error("Second parent should have update command")
	}
}