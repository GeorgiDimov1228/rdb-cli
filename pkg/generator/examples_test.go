package generator

import (
	"strings"
	"testing"

	"rdb-cli/pkg/generator/help"
	"rdb-cli/pkg/parser"
)

// Helper function to create a test form definition with various field types
func createExampleTestFormDef() *parser.FormDefinition {
	return &parser.FormDefinition{
		Form: parser.FormInfo{
			Code:  "test_resources",
			Title: "Test Resources",
		},
		Item: parser.ItemInfo{
			Code:  "test_resource",
			Title: "Test Resource",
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
				Title:      "Email Address",
				Type:       "email",
				Validation: "required",
			},
			"age": {
				Code:       "age",
				Title:      "Age",
				Type:       "number",
				Validation: "min:18",
			},
			"active": {
				Code:       "active",
				Title:      "Active Status",
				Type:       "checkbox",
				Validation: "",
			},
			"role": {
				Code:       "role",
				Title:      "User Role",
				Type:       "select",
				Validation: "required",
			},
			"website": {
				Code:       "website",
				Title:      "Website",
				Type:       "url",
				Validation: "",
			},
			"description": {
				Code:       "description",
				Title:      "Description",
				Type:       "textarea",
				Validation: "",
			},
		},
		FilterFields: map[string]parser.Field{
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
			"active": {
				Code:  "active",
				Title: "Active",
				Type:  "checkbox",
			},
			"role": {
				Code:  "role",
				Title: "Role",
				Type:  "select",
			},
		},
		Actions: map[string]interface{}{
			"activate": map[string]interface{}{
				"code":  "activate",
				"title": "Activate Resource",
				"type":  "api",
			},
			"delete_permanently": map[string]interface{}{
				"code":           "delete_permanently",
				"title":          "Delete Permanently",
				"type":           "confirm_api",
				"confirm_string": "DELETE",
			},
		},
	}
}

func TestGenerateSmartCreateExamples(t *testing.T) {
	exampleGen := help.NewExampleGenerator()
	formDef := createExampleTestFormDef()
	
	examples := exampleGen.GenerateSmartCreateExamples(formDef, "test_resource")
	
	// Verify basic structure
	if !strings.Contains(examples, "rdb test_resource create") {
		t.Error("Should contain basic create command")
	}
	
	// Verify required fields are included
	if !strings.Contains(examples, "--name") {
		t.Error("Should include required name field")
	}
	
	if !strings.Contains(examples, "--email") {
		t.Error("Should include required email field")
	}
	
	if !strings.Contains(examples, "--role") {
		t.Error("Should include required role field")
	}
	
	// Verify checkbox fields don't have values
	if strings.Contains(examples, "--active user@example.com") {
		t.Error("Checkbox fields should not have values in examples")
	}
	
	// Verify realistic example values are used
	if !strings.Contains(examples, "user@example.com") {
		t.Error("Should use realistic email example")
	}
	
	// Verify comments are included
	if !strings.Contains(examples, "# Create new resource") {
		t.Error("Should include explanatory comments")
	}
}

func TestGenerateUpdateExamples(t *testing.T) {
	exampleGen := help.NewExampleGenerator()
	formDef := createExampleTestFormDef()
	
	examples := exampleGen.GenerateUpdateExamples(formDef, "test_resource")
	
	// Verify basic structure
	if !strings.Contains(examples, "rdb test_resource update 123") {
		t.Error("Should contain basic update command with ID")
	}
	
	// Verify single field update example
	if !strings.Contains(examples, "# Update") {
		t.Error("Should include update comments")
	}
	
	// Verify multiple field update example
	if !strings.Contains(examples, "# Update multiple fields") {
		t.Error("Should include multiple field update example")
	}
	
	// Count number of examples (should have at least 2)
	exampleCount := strings.Count(examples, "rdb test_resource update")
	if exampleCount < 2 {
		t.Errorf("Should have at least 2 update examples, got %d", exampleCount)
	}
}

func TestGenerateFilterExamples(t *testing.T) {
	exampleGen := help.NewExampleGenerator()
	formDef := createExampleTestFormDef()
	
	examples := exampleGen.GenerateFilterExamples(formDef, "test_resource")
	
	// Verify pagination example
	if !strings.Contains(examples, "--page 2 --limit 20") {
		t.Error("Should include pagination example")
	}
	
	// Verify filter examples are included
	if !strings.Contains(examples, "rdb test_resource list") {
		t.Error("Should contain list command with filters")
	}
	
	// Verify comments explain the filters
	if !strings.Contains(examples, "# Pagination") {
		t.Error("Should include explanatory comments for pagination")
	}
	
	if !strings.Contains(examples, "# Filter by") {
		t.Error("Should include explanatory comments for filters")
	}
}

func TestGenerateFilterExamples_EmptyFilterFields(t *testing.T) {
	exampleGen := help.NewExampleGenerator()
	formDef := &parser.FormDefinition{
		Item:         parser.ItemInfo{Code: "test"},
		FilterFields: map[string]parser.Field{}, // Empty
	}
	
	examples := exampleGen.GenerateFilterExamples(formDef, "test")
	
	// Should return empty string when no filter fields
	if examples != "" {
		t.Error("Should return empty string when no filter fields exist")
	}
}

func TestGenerateActionExamples(t *testing.T) {
	exampleGen := help.NewExampleGenerator()
	formDef := createExampleTestFormDef()
	actions := formDef.GetActions()
	
	examples := exampleGen.GenerateActionExamples(formDef, actions, "test_resource")
	
	// Verify action commands are included
	if !strings.Contains(examples, "rdb test_resource activate 123") {
		t.Error("Should include activate action example")
	}
	
	if !strings.Contains(examples, "rdb test_resource delete_permanently 123") {
		t.Error("Should include delete_permanently action example")
	}
	
	// Verify confirmation actions are marked
	if !strings.Contains(examples, "(requires confirmation)") {
		t.Error("Should mark confirm_api actions as requiring confirmation")
	}
	
	// Verify action titles are included in comments
	if !strings.Contains(examples, "# Activate Resource") {
		t.Error("Should include action titles in comments")
	}
}

func TestGenerateActionExamples_EmptyActions(t *testing.T) {
	exampleGen := help.NewExampleGenerator()
	formDef := &parser.FormDefinition{
		Item: parser.ItemInfo{Code: "test"},
	}
	actions := make(map[string]parser.Action)
	
	examples := exampleGen.GenerateActionExamples(formDef, actions, "test_resource")
	
	// Should return empty string when no actions
	if examples != "" {
		t.Error("Should return empty string when no actions exist")
	}
}

func TestGenerateSmartCreateExamples_EmptyFields(t *testing.T) {
	exampleGen := help.NewExampleGenerator()
	formDef := &parser.FormDefinition{
		Item:       parser.ItemInfo{Code: "test"},
		EditFields: map[string]parser.Field{}, // Empty
	}
	
	examples := exampleGen.GenerateSmartCreateExamples(formDef, "test")
	
	// Should return empty string when no edit fields
	if examples != "" {
		t.Error("Should return empty string when no edit fields exist")
	}
}

func TestGenerateSmartCreateExamples_OnlyOptionalFields(t *testing.T) {
	exampleGen := help.NewExampleGenerator()
	
	// Test with multiple optional fields (meets >= 3 threshold for comprehensive example)
	formDef := &parser.FormDefinition{
		Item: parser.ItemInfo{Code: "test"},
		EditFields: map[string]parser.Field{
			"field1": {
				Code:       "field1",
				Title:      "Field 1",
				Type:       "text",
				Validation: "", // Not required
			},
			"field2": {
				Code:       "field2",
				Title:      "Field 2",
				Type:       "text",
				Validation: "", // Not required
			},
			"field3": {
				Code:       "field3",
				Title:      "Field 3",
				Type:       "text",
				Validation: "", // Not required
			},
		},
	}
	
	examples := exampleGen.GenerateSmartCreateExamples(formDef, "test")
	
	// Should generate comprehensive example when >= 3 fields exist (even if optional)
	if !strings.Contains(examples, "rdb test create") {
		t.Error("Should generate create example with multiple optional fields")
	}
	
	if !strings.Contains(examples, "# Full example") {
		t.Error("Should include comprehensive example with multiple optional fields")
	}
	
	// Should include at least one of the optional fields
	hasField := strings.Contains(examples, "--field1") || 
	           strings.Contains(examples, "--field2") || 
	           strings.Contains(examples, "--field3")
	if !hasField {
		t.Error("Should include at least one optional field in comprehensive example")
	}
}

func TestGenerateSmartCreateExamples_SingleOptionalField(t *testing.T) {
	exampleGen := help.NewExampleGenerator()
	formDef := &parser.FormDefinition{
		Item: parser.ItemInfo{Code: "test"},
		EditFields: map[string]parser.Field{
			"optional_field": {
				Code:       "optional_field",
				Title:      "Optional Field",
				Type:       "text",
				Validation: "", // Not required
			},
		},
	}
	
	examples := exampleGen.GenerateSmartCreateExamples(formDef, "test")
	
	// Should return empty when only one optional field exists
	// (doesn't meet required field criteria or >= 3 field criteria)
	if examples != "" {
		t.Error("Should return empty string with single optional field (insufficient for examples)")
	}
}

func TestGenerateUpdateExamples_EmptyFields(t *testing.T) {
	exampleGen := help.NewExampleGenerator()
	formDef := &parser.FormDefinition{
		Item:       parser.ItemInfo{Code: "test"},
		EditFields: map[string]parser.Field{}, // Empty
	}
	
	examples := exampleGen.GenerateUpdateExamples(formDef, "test")
	
	// Should return empty string when no edit fields
	if examples != "" {
		t.Error("Should return empty string when no edit fields exist")
	}
}