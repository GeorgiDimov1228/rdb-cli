package help

import (
	"strings"
	"testing"

	"rdb-cli/pkg/parser"
)

func createTestFormDef() *parser.FormDefinition {
	return &parser.FormDefinition{
		Form: parser.FormInfo{
			Code:  "test_vms",
			Title: "Test Virtual Machines",
		},
		Item: parser.ItemInfo{
			Code:  "test_vm",
			Title: "Test VM",
		},
		EditFields: map[string]parser.Field{
			"hostname": {
				Code:       "hostname",
				Title:      "Host Name",
				Type:       "text",
				Validation: "required",
			},
			"ram": {
				Code:       "ram",
				Title:      "RAM (MB)",
				Type:       "number",
				Validation: "min:512",
			},
			"active": {
				Code:       "active",
				Title:      "Active Status",
				Type:       "checkbox",
				Validation: "",
			},
		},
		FilterFields: map[string]parser.Field{
			"hostname": {
				Code:  "hostname",
				Title: "Host Name",
				Type:  "text",
			},
			"active": {
				Code:  "active",
				Title: "Active",
				Type:  "checkbox",
			},
		},
		Actions: map[string]interface{}{
			"reboot": map[string]interface{}{
				"code":  "reboot",
				"title": "Reboot VM",
				"type":  "api",
			},
		},
	}
}

func TestNewGenerator(t *testing.T) {
	gen := NewGenerator()
	if gen == nil {
		t.Error("NewGenerator should return a non-nil generator")
	}
}

func TestGenerateResourceHelpText(t *testing.T) {
	gen := NewGenerator()
	formDef := createTestFormDef()
	
	helpText := gen.GenerateResourceHelpText(formDef, HelpOptions{}, "test_vm")
	
	// Should contain resource title
	if !strings.Contains(helpText, "Test Virtual Machines") {
		t.Error("Help text should contain resource title")
	}
	
	// Should contain field information
	if !strings.Contains(helpText, "--hostname") {
		t.Error("Help text should contain hostname field")
	}
	
	if !strings.Contains(helpText, "required") {
		t.Error("Help text should indicate required fields")
	}
	
	// Should contain action information
	if !strings.Contains(helpText, "reboot") {
		t.Error("Help text should contain actions")
	}
}

func TestGenerateResourceHelpText_FieldsOnly(t *testing.T) {
	gen := NewGenerator()
	formDef := createTestFormDef()
	
	opts := HelpOptions{Fields: true}
	helpText := gen.GenerateResourceHelpText(formDef, opts, "test_vm")
	
	// Should show fields-only header
	if !strings.Contains(helpText, "Available Fields for") {
		t.Error("Fields-only mode should show appropriate header")
	}
	
	// Should contain fields
	if !strings.Contains(helpText, "--hostname") {
		t.Error("Should contain field information")
	}
	
	// Should NOT contain documentation reference in fields-only mode
	if strings.Contains(helpText, "For comprehensive documentation") {
		t.Error("Fields-only mode should not contain documentation reference")
	}
}

func TestGenerateResourceHelpText_Examples(t *testing.T) {
	gen := NewGenerator()
	formDef := createTestFormDef()
	
	opts := HelpOptions{Examples: true}
	helpText := gen.GenerateResourceHelpText(formDef, opts, "test_vm")
	
	// Should contain documentation reference since examples are requested
	if !strings.Contains(helpText, "For comprehensive documentation") {
		t.Error("Examples mode should contain documentation reference")
	}
}

func TestGenerateResourceHelpText_NoFields(t *testing.T) {
	gen := NewGenerator()
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "Empty Resource",
		},
		EditFields: map[string]parser.Field{}, // Empty fields
	}
	
	helpText := gen.GenerateResourceHelpText(formDef, HelpOptions{}, "empty")
	
	// Should still generate basic help text
	if !strings.Contains(helpText, "Empty Resource") {
		t.Error("Should generate basic help text even without fields")
	}
	
	// Should not contain "Common Fields" section
	if strings.Contains(helpText, "Common Fields:") {
		t.Error("Should not show Common Fields section when no fields exist")
	}
}

func TestGenerateResourceHelpText_NoActions(t *testing.T) {
	gen := NewGenerator()
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "No Actions Resource",
		},
		EditFields: map[string]parser.Field{
			"name": {Code: "name", Title: "Name", Type: "text"},
		},
		Actions: nil, // No actions
	}
	
	helpText := gen.GenerateResourceHelpText(formDef, HelpOptions{}, "no_actions")
	
	// Should generate help text without action section
	if !strings.Contains(helpText, "No Actions Resource") {
		t.Error("Should generate basic help text")
	}
	
	// Should contain fields
	if !strings.Contains(helpText, "--name") {
		t.Error("Should contain field information")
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
		{-1, 0, 0},
		{-5, -3, -3},
	}
	
	for _, test := range tests {
		result := max(test.a, test.b)
		if result != test.expected {
			t.Errorf("max(%d, %d) = %d, expected %d", test.a, test.b, result, test.expected)
		}
	}
}