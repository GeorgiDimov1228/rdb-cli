package subcommands

import (
	"testing"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

// TestGenerator is a test implementation of the Generator interface
type TestGenerator struct {
	*BaseGenerator
	addSubcommandCalled bool
	lastFormName        string
	lastFormDef         *parser.FormDefinition
}

func NewTestGenerator(baseGen *BaseGenerator) *TestGenerator {
	return &TestGenerator{
		BaseGenerator: baseGen,
	}
}

func (g *TestGenerator) AddSubcommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
	g.addSubcommandCalled = true
	g.lastFormName = formName
	g.lastFormDef = formDef
	
	// Add a simple test command
	testCmd := &cobra.Command{
		Use:   "test",
		Short: "Test command",
	}
	parentCmd.AddCommand(testCmd)
}

func TestGeneratorInterface_Implementation(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	
	// Create test generator
	testGen := NewTestGenerator(baseGen)
	
	// Verify it implements the Generator interface
	var _ Generator = testGen
	
	// Create test data
	parentCmd := &cobra.Command{Use: "resource"}
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{Title: "Test Form"},
		Item: parser.ItemInfo{Title: "Test Item"},
	}
	
	// Test interface method call
	testGen.AddSubcommand(parentCmd, "test_form", formDef)
	
	// Verify method was called
	if !testGen.addSubcommandCalled {
		t.Error("AddSubcommand method should have been called")
	}
	
	if testGen.lastFormName != "test_form" {
		t.Errorf("Expected form name 'test_form', got '%s'", testGen.lastFormName)
	}
	
	if testGen.lastFormDef != formDef {
		t.Error("Form definition should be passed correctly")
	}
	
	// Verify command was added
	commands := parentCmd.Commands()
	if len(commands) != 1 {
		t.Errorf("Expected 1 command, got %d", len(commands))
	}
	
	if commands[0].Use != "test" {
		t.Errorf("Expected command use 'test', got '%s'", commands[0].Use)
	}
}

func TestGeneratorInterface_MultipleImplementations(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	
	// Create multiple generators that implement the interface
	testCases := []struct {
		name      string
		generator Generator
		formDef   *parser.FormDefinition
		shouldAddCommand bool
	}{
		{
			name:      "CreateGenerator",
			generator: NewCreateGenerator(baseGen),
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Test Form"},
				Item: parser.ItemInfo{Title: "Test Item"},
				EditFields: map[string]parser.Field{
					"name": {Code: "name", Title: "Name", Type: "text"},
				},
			},
			shouldAddCommand: true,
		},
		{
			name:      "ListGenerator",
			generator: NewListGenerator(baseGen),
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Test Form"},
				Item: parser.ItemInfo{Title: "Test Item"},
			},
			shouldAddCommand: true,
		},
		{
			name:      "DeleteGenerator",
			generator: NewDeleteGenerator(baseGen),
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Test Form"},
				Item: parser.ItemInfo{Title: "Test Item"},
			},
			shouldAddCommand: true,
		},
		{
			name:      "UpdateGenerator",
			generator: NewUpdateGenerator(baseGen),
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Test Form"},
				Item: parser.ItemInfo{Title: "Test Item"},
				EditFields: map[string]parser.Field{
					"name": {Code: "name", Title: "Name", Type: "text"},
				},
			},
			shouldAddCommand: true,
		},
		{
			name:      "ViewGenerator",
			generator: NewViewGenerator(baseGen),
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Test Form"},
				Item: parser.ItemInfo{Title: "Test Item"},
			},
			shouldAddCommand: true,
		},
		{
			name:      "FieldsGenerator",
			generator: NewFieldsGenerator(baseGen),
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Test Form"},
				Item: parser.ItemInfo{Title: "Test Item"},
			},
			shouldAddCommand: true,
		},
		{
			name:      "ActionsGenerator with actions",
			generator: NewActionsGenerator(baseGen),
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Test Form"},
				Item: parser.ItemInfo{Title: "Test Item"},
				Actions: map[string]interface{}{
					"restart": map[string]interface{}{
						"code":  "restart",
						"title": "Restart",
						"type":  "api",
					},
				},
			},
			shouldAddCommand: true,
		},
		{
			name:      "ActionsGenerator without actions",
			generator: NewActionsGenerator(baseGen),
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Test Form"},
				Item: parser.ItemInfo{Title: "Test Item"},
			},
			shouldAddCommand: false,
		},
		{
			name:      "TestGenerator",
			generator: NewTestGenerator(baseGen),
			formDef: &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Test Form"},
				Item: parser.ItemInfo{Title: "Test Item"},
			},
			shouldAddCommand: true,
		},
	}
	
	// Test that all implement the interface
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.generator == nil {
				t.Errorf("Generator should not be nil")
				return
			}
			
			// Verify interface compliance by creating a command
			parentCmd := &cobra.Command{Use: "resource"}
			
			// Should not panic
			tc.generator.AddSubcommand(parentCmd, "test_form", tc.formDef)
			
			// Check command count based on expectation
			cmdCount := len(parentCmd.Commands())
			if tc.shouldAddCommand && cmdCount == 0 {
				t.Errorf("Generator should add at least one command, got %d", cmdCount)
			} else if !tc.shouldAddCommand && cmdCount > 0 {
				t.Errorf("Generator should not add commands when no relevant data, got %d", cmdCount)
			}
		})
	}
}

func TestGeneratorInterface_NilHandling(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	testGen := NewTestGenerator(baseGen)
	
	// Test with nil parent command (expected to panic)
	defer func() {
		if r := recover(); r == nil {
			t.Error("Should panic with nil parent command")
		}
	}()
	
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{Title: "Test Form"},
		Item: parser.ItemInfo{Title: "Test Item"},
	}
	
	// This should panic since we can't add commands to nil parent
	testGen.AddSubcommand(nil, "test_form", formDef)
}

func TestGeneratorInterface_EmptyFormDefinition(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	testGen := NewTestGenerator(baseGen)
	
	parentCmd := &cobra.Command{Use: "resource"}
	
	// Test with empty form definition
	emptyFormDef := &parser.FormDefinition{}
	testGen.AddSubcommand(parentCmd, "empty_form", emptyFormDef)
	
	// Verify method was called with empty form
	if !testGen.addSubcommandCalled {
		t.Error("AddSubcommand should be called even with empty form definition")
	}
	
	if testGen.lastFormDef != emptyFormDef {
		t.Error("Empty form definition should be passed correctly")
	}
}

func TestGeneratorInterface_EmptyFormName(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	testGen := NewTestGenerator(baseGen)
	
	parentCmd := &cobra.Command{Use: "resource"}
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{Title: "Test Form"},
		Item: parser.ItemInfo{Title: "Test Item"},
	}
	
	// Test with empty form name
	testGen.AddSubcommand(parentCmd, "", formDef)
	
	// Verify method was called with empty form name
	if !testGen.addSubcommandCalled {
		t.Error("AddSubcommand should be called even with empty form name")
	}
	
	if testGen.lastFormName != "" {
		t.Errorf("Expected empty form name, got '%s'", testGen.lastFormName)
	}
}

func TestGeneratorInterface_Consistency(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	
	// Test that all built-in generators have consistent behavior
	generators := map[string]Generator{
		"create":  NewCreateGenerator(baseGen),
		"list":    NewListGenerator(baseGen),
		"delete":  NewDeleteGenerator(baseGen),
		"update":  NewUpdateGenerator(baseGen),
		"view":    NewViewGenerator(baseGen),
		"fields":  NewFieldsGenerator(baseGen),
		"actions": NewActionsGenerator(baseGen),
	}
	
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{Title: "Consistency Test"},
		Item: parser.ItemInfo{Title: "Test Item"},
		EditFields: map[string]parser.Field{
			"name": {Code: "name", Title: "Name", Type: "text"},
		},
		FilterFields: map[string]parser.Field{
			"active": {Code: "active", Title: "Active", Type: "checkbox"},
		},
		Actions: map[string]interface{}{
			"restart": map[string]interface{}{
				"code":  "restart",
				"title": "Restart",
				"type":  "api",
			},
		},
	}
	
	for genName, gen := range generators {
		t.Run(genName, func(t *testing.T) {
			parentCmd := &cobra.Command{Use: "resource"}
			
			// Should not panic
			gen.AddSubcommand(parentCmd, "consistency_test", formDef)
			
			// Should add at least one command
			commands := parentCmd.Commands()
			if len(commands) == 0 {
				t.Errorf("Generator %s should add at least one command", genName)
			}
			
			// Commands should have reasonable structure
			for _, cmd := range commands {
				if cmd.Use == "" {
					t.Errorf("Generator %s created command with empty Use", genName)
				}
				
				if cmd.Short == "" {
					t.Errorf("Generator %s created command with empty Short description", genName)
				}
			}
		})
	}
}

func TestGeneratorInterface_BaseGeneratorAccess(t *testing.T) {
	module := &rdb.Module{Name: "test"}
	apiClient := &api.Client{}
	baseGen := NewBaseGenerator(module, apiClient)
	
	// Test that generators can access BaseGenerator fields
	generators := []struct {
		name string
		gen  Generator
	}{
		{"create", NewCreateGenerator(baseGen)},
		{"list", NewListGenerator(baseGen)},
		{"delete", NewDeleteGenerator(baseGen)},
		{"update", NewUpdateGenerator(baseGen)},
		{"view", NewViewGenerator(baseGen)},
		{"fields", NewFieldsGenerator(baseGen)},
		{"actions", NewActionsGenerator(baseGen)},
	}
	
	for _, test := range generators {
		t.Run(test.name, func(t *testing.T) {
			// We can't directly access BaseGenerator from the interface,
			// but we can test that the generators work correctly with the base generator
			parentCmd := &cobra.Command{Use: "resource"}
			formDef := &parser.FormDefinition{
				Form: parser.FormInfo{Title: "Base Test"},
				Item: parser.ItemInfo{Title: "Test Item"},
				EditFields: map[string]parser.Field{
					"name": {Code: "name", Title: "Name", Type: "text"},
				},
				Actions: map[string]interface{}{
					"restart": map[string]interface{}{
						"code":  "restart",
						"title": "Restart",
						"type":  "api",
					},
				},
			}
			
			// Should work without errors
			test.gen.AddSubcommand(parentCmd, "base_test", formDef)
			
			// Only expect commands from generators that should add them
			expectedCommands := 1
			if test.name == "actions" {
				// ActionsGenerator only adds commands if there are actions
				expectedCommands = 1 // We have actions now
			}
			
			// Should have added expected commands
			if len(parentCmd.Commands()) != expectedCommands {
				t.Errorf("Generator %s should add %d commands using base generator, got %d", 
					test.name, expectedCommands, len(parentCmd.Commands()))
			}
		})
	}
}