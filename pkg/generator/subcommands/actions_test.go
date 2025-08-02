package subcommands

import (
	"testing"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

func TestNewActionsGenerator(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	
	actionsGen := NewActionsGenerator(baseGen)
	
	if actionsGen == nil {
		t.Error("NewActionsGenerator should return non-nil generator")
	}
	
	if actionsGen.BaseGenerator != baseGen {
		t.Error("ActionsGenerator should embed BaseGenerator")
	}
}

func TestActionsGenerator_AddSubcommand_WithActions(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	actionsGen := NewActionsGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	// Create form definition with actions
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "VM Resource",
		},
		Item: parser.ItemInfo{
			Title: "VM",
		},
		Actions: map[string]interface{}{
			"reboot": map[string]interface{}{
				"code":  "reboot",
				"title": "Reboot VM",
				"type":  "api",
			},
			"shutdown": map[string]interface{}{
				"code":  "shutdown",
				"title": "Shutdown VM",
				"type":  "confirm_api",
				"confirm_string": "SHUTDOWN",
			},
		},
	}
	
	// Add action subcommands
	actionsGen.AddSubcommand(parentCmd, "test_vms", formDef)
	
	// Check that action commands were added
	rebootCmd, _, err := parentCmd.Find([]string{"reboot"})
	if err != nil {
		t.Errorf("Reboot action command should be added: %v", err)
	}
	
	shutdownCmd, _, err := parentCmd.Find([]string{"shutdown"})
	if err != nil {
		t.Errorf("Shutdown action command should be added: %v", err)
	}
	
	// Check command properties
	if rebootCmd.Use != "reboot <id>" {
		t.Errorf("Reboot command should require ID, got: %s", rebootCmd.Use)
	}
	
	if rebootCmd.Short != "Reboot VM" {
		t.Errorf("Reboot command should have correct title, got: %s", rebootCmd.Short)
	}
	
	if shutdownCmd.Use != "shutdown <id>" {
		t.Errorf("Shutdown command should require ID, got: %s", shutdownCmd.Use)
	}
	
	// Check args validation
	if rebootCmd.Args == nil {
		t.Error("Action commands should have args validation")
	}
}

func TestActionsGenerator_AddSubcommand_SkipsFormActions(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	actionsGen := NewActionsGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	// Create form definition with form-type action (should be skipped)
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "VM Resource",
		},
		Item: parser.ItemInfo{
			Title: "VM",
		},
		Actions: map[string]interface{}{
			"configure": map[string]interface{}{
				"code":  "configure",
				"title": "Configure VM",
				"type":  "form", // This should be skipped
			},
			"reboot": map[string]interface{}{
				"code":  "reboot",
				"title": "Reboot VM",
				"type":  "api", // This should be added
			},
		},
	}
	
	// Add action subcommands
	actionsGen.AddSubcommand(parentCmd, "test_vms", formDef)
	
	// Check that only non-form actions were added
	_, _, err := parentCmd.Find([]string{"configure"})
	if err == nil {
		t.Error("Form-type actions should be skipped")
	}
	
	_, _, err = parentCmd.Find([]string{"reboot"})
	if err != nil {
		t.Error("Non-form actions should be added")
	}
}

func TestActionsGenerator_AddSubcommand_NoActions(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	actionsGen := NewActionsGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	// Create form definition without actions
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "Simple Resource",
		},
		Item: parser.ItemInfo{
			Title: "Simple Item",
		},
		Actions: nil, // No actions
	}
	
	// Add action subcommands (should not add any)
	actionsGen.AddSubcommand(parentCmd, "simple_resource", formDef)
	
	// Check that no action commands were added
	commands := parentCmd.Commands()
	if len(commands) > 0 {
		t.Error("No action commands should be added when form has no actions")
	}
}

func TestActionsGenerator_AddSubcommand_EmptyActions(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	actionsGen := NewActionsGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	// Create form definition with empty actions map
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "Empty Actions Resource",
		},
		Item: parser.ItemInfo{
			Title: "Empty Actions Item",
		},
		Actions: map[string]interface{}{}, // Empty actions
	}
	
	// Add action subcommands (should not add any)
	actionsGen.AddSubcommand(parentCmd, "empty_actions", formDef)
	
	// Check that no action commands were added
	commands := parentCmd.Commands()
	if len(commands) > 0 {
		t.Error("No action commands should be added when actions map is empty")
	}
}

func TestActionsGenerator_AddSubcommand_WithActionFields(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	actionsGen := NewActionsGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	// Create form definition with action that has action_fields
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "VM Resource",
		},
		Item: parser.ItemInfo{
			Title: "VM",
		},
		Actions: map[string]interface{}{
			"resize_vm": map[string]interface{}{
				"code":           "resize_vm",
				"title":          "Resize VM",
				"type":           "confirm_api",
				"api_function":   "start_resize_vm",
				"confirm_string": "resize",
				"action_fields": map[string]interface{}{
					"product_group_id": map[string]interface{}{
						"code":  "product_group_id",
						"title": "Product Group",
						"type":  "select",
					},
					"product_id": map[string]interface{}{
						"code":  "product_id",
						"title": "Product",
						"type":  "dependentselect",
					},
					"memory": map[string]interface{}{
						"code":  "memory",
						"title": "Memory (GB)",
						"type":  "number",
					},
					"enable_backup": map[string]interface{}{
						"code":  "enable_backup",
						"title": "Enable Backup",
						"type":  "checkbox",
					},
				},
			},
		},
	}
	
	// Add action subcommands
	actionsGen.AddSubcommand(parentCmd, "test_vms", formDef)
	
	// Check that action command was added
	resizeCmd, _, err := parentCmd.Find([]string{"resize_vm"})
	if err != nil {
		t.Errorf("Resize VM action command should be added: %v", err)
	}
	
	// Check that flags were generated for action fields
	productGroupFlag := resizeCmd.Flags().Lookup("product_group_id")
	if productGroupFlag == nil {
		t.Error("Expected --product_group_id flag to be generated")
	} else {
		if productGroupFlag.Usage != "Product Group" {
			t.Errorf("Expected product_group_id flag usage 'Product Group', got '%s'", productGroupFlag.Usage)
		}
	}
	
	productFlag := resizeCmd.Flags().Lookup("product_id")
	if productFlag == nil {
		t.Error("Expected --product_id flag to be generated")
	} else {
		if productFlag.Usage != "Product" {
			t.Errorf("Expected product_id flag usage 'Product', got '%s'", productFlag.Usage)
		}
	}
	
	memoryFlag := resizeCmd.Flags().Lookup("memory")
	if memoryFlag == nil {
		t.Error("Expected --memory flag to be generated")
	} else {
		if memoryFlag.Usage != "Memory (GB)" {
			t.Errorf("Expected memory flag usage 'Memory (GB)', got '%s'", memoryFlag.Usage)
		}
	}
	
	backupFlag := resizeCmd.Flags().Lookup("enable_backup")
	if backupFlag == nil {
		t.Error("Expected --enable_backup flag to be generated")
	} else {
		if backupFlag.Usage != "Enable Backup" {
			t.Errorf("Expected enable_backup flag usage 'Enable Backup', got '%s'", backupFlag.Usage)
		}
	}
}