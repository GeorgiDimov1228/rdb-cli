package subcommands

import (
	"testing"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

func createTestFormDefinition() *parser.FormDefinition {
	return &parser.FormDefinition{
		Form: parser.FormInfo{
			Code:  "test_vms",
			Title: "Test VMs",
		},
		Item: parser.ItemInfo{
			Code:  "test_vm",
			Title: "Test VM",
		},
		FilterFields: map[string]parser.Field{
			"hostname": {
				Code:  "hostname",
				Title: "Host Name",
				Type:  "text",
			},
			"active": {
				Code:  "active",
				Title: "Active Status",
				Type:  "checkbox",
			},
			"status": {
				Code:  "status",
				Title: "Status",
				Type:  "select",
			},
		},
	}
}

func TestNewListGenerator(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	
	listGen := NewListGenerator(baseGen)
	
	if listGen == nil {
		t.Error("NewListGenerator should return non-nil generator")
	}
	
	if listGen.BaseGenerator != baseGen {
		t.Error("ListGenerator should embed BaseGenerator")
	}
}

func TestListGenerator_AddSubcommand(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	listGen := NewListGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	formDef := createTestFormDefinition()
	
	// Add list subcommand
	listGen.AddSubcommand(parentCmd, "test_vms", formDef)
	
	// Check that list command was added
	listCmd, _, err := parentCmd.Find([]string{"list"})
	if err != nil {
		t.Errorf("List command should be added: %v", err)
	}
	
	if listCmd.Use != "list" {
		t.Error("List command should have 'list' as Use")
	}
	
	if listCmd.Short != "List Test VMs" {
		t.Errorf("List command should have correct short description, got: %s", listCmd.Short)
	}
}

func TestListGenerator_AddSubcommand_Flags(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	listGen := NewListGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	formDef := createTestFormDefinition()
	
	// Add list subcommand
	listGen.AddSubcommand(parentCmd, "test_vms", formDef)
	
	// Get the list command
	listCmd, _, err := parentCmd.Find([]string{"list"})
	if err != nil {
		t.Fatalf("List command should be added: %v", err)
	}
	
	// Check common flags
	pageFlag := listCmd.Flags().Lookup("page")
	if pageFlag == nil {
		t.Error("List command should have 'page' flag")
	}
	
	limitFlag := listCmd.Flags().Lookup("limit")
	if limitFlag == nil {
		t.Error("List command should have 'limit' flag")
	}
	
	// Check filter flags based on form definition
	hostnameFlag := listCmd.Flags().Lookup("hostname")
	if hostnameFlag == nil {
		t.Error("List command should have 'hostname' filter flag")
	}
	
	activeFlag := listCmd.Flags().Lookup("active")
	if activeFlag == nil {
		t.Error("List command should have 'active' filter flag")
	}
	
	statusFlag := listCmd.Flags().Lookup("status")
	if statusFlag == nil {
		t.Error("List command should have 'status' filter flag")
	}
}

func TestListGenerator_AddSubcommand_NoFilterFields(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	listGen := NewListGenerator(baseGen)
	
	// Create parent command
	parentCmd := &cobra.Command{
		Use: "resource",
	}
	
	// Create form definition without filter fields
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "No Filter Resource",
		},
		FilterFields: map[string]parser.Field{}, // Empty filter fields
	}
	
	// Add list subcommand
	listGen.AddSubcommand(parentCmd, "no_filter", formDef)
	
	// Get the list command
	listCmd, _, err := parentCmd.Find([]string{"list"})
	if err != nil {
		t.Fatalf("List command should be added: %v", err)
	}
	
	// Should still have common flags
	pageFlag := listCmd.Flags().Lookup("page")
	if pageFlag == nil {
		t.Error("List command should have 'page' flag even without filter fields")
	}
	
	limitFlag := listCmd.Flags().Lookup("limit")
	if limitFlag == nil {
		t.Error("List command should have 'limit' flag even without filter fields")
	}
}