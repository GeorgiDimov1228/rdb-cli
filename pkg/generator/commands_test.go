package generator

import (
	"fmt"
	"strings"
	"testing"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

func TestNewCommandGenerator(t *testing.T) {
	module := &rdb.Module{}
	apiClient := &api.Client{}
	
	generator := NewCommandGenerator(module, apiClient)
	
	if generator == nil {
		t.Fatal("NewCommandGenerator returned nil")
	}
	
	if generator.Module != module {
		t.Error("Module not set correctly")
	}
	
	if generator.APIClient != apiClient {
		t.Error("APIClient not set correctly")
	}
}

func TestSortFormsByPriority(t *testing.T) {
	generator := &CommandGenerator{}
	
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "Main forms first",
			input:    []string{"user_form", "main_form", "client_form"},
			expected: []string{"main_form", "user_form", "client_form"},
		},
		{
			name:     "Priority order",
			input:    []string{"user_prefix", "raw_data", "client_prefix", "main", "other_user"},
			expected: []string{"main", "raw_data", "user_prefix", "client_prefix", "other_user"},
		},
		{
			name:     "Raw forms after main",
			input:    []string{"raw_form", "normal_form"},
			expected: []string{"normal_form", "raw_form"},
		},
		{
			name:     "User and client containing forms",
			input:    []string{"something_user", "something_client", "normal"},
			expected: []string{"normal", "something_user", "something_client"},
		},
		{
			name:     "Empty input",
			input:    []string{},
			expected: []string{},
		},
		{
			name:     "Single form",
			input:    []string{"single_form"},
			expected: []string{"single_form"},
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := generator.sortFormsByPriority(test.input)
			
			if len(result) != len(test.expected) {
				t.Errorf("Expected %d forms, got %d", len(test.expected), len(result))
				return
			}
			
			for i, expected := range test.expected {
				if result[i] != expected {
					t.Errorf("At position %d: expected '%s', got '%s'", i, expected, result[i])
				}
			}
		})
	}
}

func TestMax(t *testing.T) {
	tests := []struct {
		a, b, expected int
	}{
		{5, 3, 5},
		{3, 5, 5},
		{5, 5, 5},
		{0, 1, 1},
		{-1, -5, -1},
		{0, 0, 0},
	}
	
	for _, test := range tests {
		result := max(test.a, test.b)
		if result != test.expected {
			t.Errorf("max(%d, %d) = %d, expected %d", test.a, test.b, result, test.expected)
		}
	}
}

func TestGenerateResourceHelpText(t *testing.T) {
	generator := &CommandGenerator{}
	
	// Create a test form definition
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Code:  "users",
			Title: "Users",
		},
		Item: parser.ItemInfo{
			Code:  "user",
			Title: "User",
		},
		EditFields: map[string]parser.Field{
			"name": {
				Code:       "name",
				Title:      "Name",
				Type:       "text",
				Validation: "required",
			},
			"email": {
				Code:       "email",
				Title:      "Email",
				Type:       "text",
				Validation: "required",
			},
			"age": {
				Code:       "age",
				Title:      "Age",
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
	
	helpText := generator.generateResourceHelpText(formDef)
	
	// Verify basic structure
	if !strings.Contains(helpText, "Commands for managing Users resources") {
		t.Error("Help text should contain title")
	}
	
	if !strings.Contains(helpText, "Common Fields:") {
		t.Error("Help text should contain common fields section")
	}
	
	if !strings.Contains(helpText, "Examples:") {
		t.Error("Help text should contain examples section")
	}
	
	// Verify required fields are marked
	if !strings.Contains(helpText, "Name (required)") {
		t.Error("Required fields should be marked as required")
	}
	
	if !strings.Contains(helpText, "Email (required)") {
		t.Error("Required fields should be marked as required")
	}
	
	// Verify examples are included
	if !strings.Contains(helpText, "rdb user list") {
		t.Error("List example should be included")
	}
	
	if !strings.Contains(helpText, "rdb user view <id>") {
		t.Error("View example should be included")
	}
	
	if !strings.Contains(helpText, "rdb user create") {
		t.Error("Create example should be included")
	}
	
	// Verify checkbox fields don't have <value> in examples
	createExample := helpText[strings.Index(helpText, "rdb user create"):]
	if strings.Contains(createExample, "--active <value>") {
		t.Error("Checkbox fields should not have <value> in examples")
	}
}

func TestGenerateResourceHelpText_EmptyFields(t *testing.T) {
	generator := &CommandGenerator{}
	
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Code:  "empty",
			Title: "Empty Resource",
		},
		Item: parser.ItemInfo{
			Code:  "empty",
			Title: "Empty Item",
		},
		EditFields: map[string]parser.Field{},
	}
	
	helpText := generator.generateResourceHelpText(formDef)
	
	// Should still contain basic sections
	if !strings.Contains(helpText, "Commands for managing Empty Resource resources") {
		t.Error("Help text should contain title even with no fields")
	}
	
	if !strings.Contains(helpText, "Examples:") {
		t.Error("Help text should contain examples even with no fields")
	}
}

func TestGenerateResourceHelpText_ManyOptionalFields(t *testing.T) {
	generator := &CommandGenerator{}
	
	// Create form with many optional fields to test truncation
	editFields := make(map[string]parser.Field)
	for i := 0; i < 15; i++ {
		editFields[fmt.Sprintf("field%d", i)] = parser.Field{
			Code:       fmt.Sprintf("field%d", i),
			Title:      fmt.Sprintf("Field %d", i),
			Type:       "text",
			Validation: "", // Optional
		}
	}
	
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Code:  "many",
			Title: "Many Fields",
		},
		Item: parser.ItemInfo{
			Code:  "many",
			Title: "Many Field Item",
		},
		EditFields: editFields,
	}
	
	helpText := generator.generateResourceHelpText(formDef)
	
	// Should show truncation message
	if !strings.Contains(helpText, "and") || !strings.Contains(helpText, "more optional fields") {
		t.Error("Should show truncation message for many optional fields")
	}
}

func TestGenerateResourceHelpText_FieldTypes(t *testing.T) {
	generator := &CommandGenerator{}
	
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{Code: "test", Title: "Test"},
		Item: parser.ItemInfo{Code: "test", Title: "Test"},
		EditFields: map[string]parser.Field{
			"text_field": {
				Code:  "text_field",
				Title: "Text Field",
				Type:  "text",
			},
			"number_field": {
				Code:  "number_field",
				Title: "Number Field",
				Type:  "number",
			},
			"checkbox_field": {
				Code:  "checkbox_field",
				Title: "Checkbox Field",
				Type:  "checkbox",
			},
			"textarea_field": {
				Code:  "textarea_field",
				Title: "Textarea Field",
				Type:  "textarea",
			},
			"select_field": {
				Code:  "select_field",
				Title: "Select Field",
				Type:  "select",
			},
		},
	}
	
	helpText := generator.generateResourceHelpText(formDef)
	
	// Verify different field types are formatted correctly
	if !strings.Contains(helpText, "--text_field string") {
		t.Error("Text fields should show 'string' type")
	}
	
	if !strings.Contains(helpText, "--number_field int") {
		t.Error("Number fields should show 'int' type")
	}
	
	if !strings.Contains(helpText, "--textarea_field string") {
		t.Error("Textarea fields should show 'string' type")
	}
	
	if !strings.Contains(helpText, "--select_field string") {
		t.Error("Select fields should show 'string' type")
	}
	
	// Checkbox fields should not have a type suffix
	checkboxLine := ""
	lines := strings.Split(helpText, "\n")
	for _, line := range lines {
		if strings.Contains(line, "--checkbox_field") {
			checkboxLine = line
			break
		}
	}
	
	if strings.Contains(checkboxLine, "string") || strings.Contains(checkboxLine, "int") {
		t.Error("Checkbox fields should not have type suffix")
	}
}

// Helper function to create a simple test form definition
func createTestFormDefinition() *parser.FormDefinition {
	return &parser.FormDefinition{
		Form: parser.FormInfo{
			Code:  "test_resource",
			Title: "Test Resources",
		},
		Item: parser.ItemInfo{
			Code:  "test_item",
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
		},
		ListFields: map[string]parser.Field{
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
		},
		ViewFields: map[string]parser.Field{
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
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

// Note: Testing the actual command generation functions (addListCommand, addCreateCommand, etc.)
// would require complex mocking of cobra.Command and API clients. Given the CLAUDE.md emphasis 
// on simplicity, I'm focusing on the core business logic that can be tested independently.
// The command generation functions are primarily about wiring up CLI commands and flags,
// which is better tested through integration tests.