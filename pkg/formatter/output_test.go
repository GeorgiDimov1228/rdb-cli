package formatter

import (
	"testing"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"
)

// Helper function to create a test form definition
func createTestFormDef() *parser.FormDefinition {
	return &parser.FormDefinition{
		ListFields: map[string]parser.Field{
			"id": {
				Code:  "id",
				Title: "ID",
				Type:  "number",
			},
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
		},
		ViewFields: map[string]parser.Field{
			"id": {
				Code:  "id",
				Title: "ID",
				Type:  "number",
			},
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
			"description": {
				Code:  "description",
				Title: "Description",
				Type:  "textarea",
			},
		},
		EditFields: map[string]parser.Field{
			"id": {
				Code:  "id",
				Title: "ID",
				Type:  "number",
			},
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
		},
	}
}

func TestValidateFormat(t *testing.T) {
	tests := []struct {
		input    string
		expected OutputFormat
		hasError bool
	}{
		{"table", TableFormat, false},
		{"TABLE", TableFormat, false},
		{"json", JSONFormat, false},
		{"JSON", JSONFormat, false},
		{"xml", "", true},
		{"", "", true},
		{"invalid", "", true},
	}

	for _, test := range tests {
		result, err := ValidateFormat(test.input)
		
		if test.hasError {
			if err == nil {
				t.Errorf("Expected error for input '%s', got none", test.input)
			}
		} else {
			if err != nil {
				t.Errorf("Expected no error for input '%s', got: %v", test.input, err)
			}
			if result != test.expected {
				t.Errorf("Expected format '%s' for input '%s', got '%s'", test.expected, test.input, result)
			}
		}
	}
}

func TestFormatList_UnsupportedFormat(t *testing.T) {
	resp := &api.ListResponse{Data: []interface{}{}}
	formDef := createTestFormDef()
	
	err := FormatList(resp, formDef, "invalid")
	if err == nil {
		t.Error("Expected error for unsupported format")
	}
	
	if !contains(err.Error(), "unsupported output format") {
		t.Errorf("Expected 'unsupported output format' error, got: %v", err)
	}
}

func TestFormatSingle_UnsupportedFormat(t *testing.T) {
	resp := &api.APIResponse{Data: map[string]interface{}{"id": 1}}
	formDef := createTestFormDef()
	
	err := FormatSingle(resp, formDef, "invalid")
	if err == nil {
		t.Error("Expected error for unsupported format")
	}
	
	if !contains(err.Error(), "unsupported output format") {
		t.Errorf("Expected 'unsupported output format' error, got: %v", err)
	}
}

func TestFormatList_JSON(t *testing.T) {
	resp := &api.ListResponse{
		Data: []interface{}{
			map[string]interface{}{"id": 1, "name": "Test Item"},
		},
		Total:      1,
		Page:       1,
		TotalPages: 1,
	}
	formDef := createTestFormDef()
	
	err := FormatList(resp, formDef, JSONFormat)
	if err != nil {
		t.Errorf("Expected no error for JSON format, got: %v", err)
	}
}

func TestFormatSingle_JSON(t *testing.T) {
	resp := &api.APIResponse{
		Data: map[string]interface{}{"id": 1, "name": "Test Item"},
	}
	formDef := createTestFormDef()
	
	err := FormatSingle(resp, formDef, JSONFormat)
	if err != nil {
		t.Errorf("Expected no error for JSON format, got: %v", err)
	}
}

func TestFormatList_Table(t *testing.T) {
	resp := &api.ListResponse{
		Data: []interface{}{
			map[string]interface{}{"id": 1, "name": "Test Item", "active": true},
		},
		Total:      1,
		Page:       1,
		TotalPages: 1,
	}
	formDef := createTestFormDef()
	
	err := FormatList(resp, formDef, TableFormat)
	if err != nil {
		t.Errorf("Expected no error for table format, got: %v", err)
	}
}

func TestFormatSingle_Table(t *testing.T) {
	resp := &api.APIResponse{
		Data: map[string]interface{}{"id": 1, "name": "Test Item", "description": "Test Description"},
	}
	formDef := createTestFormDef()
	
	err := FormatSingle(resp, formDef, TableFormat)
	if err != nil {
		t.Errorf("Expected no error for table format, got: %v", err)
	}
}

func TestFormatList_EmptyData(t *testing.T) {
	resp := &api.ListResponse{
		Data:       []interface{}{},
		Total:      0,
		Page:       1,
		TotalPages: 1,
	}
	formDef := createTestFormDef()
	
	err := FormatList(resp, formDef, TableFormat)
	if err != nil {
		t.Errorf("Expected no error for empty data, got: %v", err)
	}
}

func TestFormatSingle_NilData(t *testing.T) {
	resp := &api.APIResponse{Data: nil}
	formDef := createTestFormDef()
	
	err := FormatSingle(resp, formDef, TableFormat)
	if err != nil {
		t.Errorf("Expected no error for nil data, got: %v", err)
	}
}

func TestFormatValue(t *testing.T) {
	tests := []struct {
		input    interface{}
		expected string
	}{
		{nil, "-"},
		{"", "-"},
		{"test", "test"},
		{true, "Yes"},
		{false, "No"},
		{42, "42"},
		{int32(42), "42"},
		{int64(42), "42"},
		{3.14, "3.14"},
		{1.0, "1"},
		{[]string{"a", "b"}, `["a","b"]`},
	}

	for _, test := range tests {
		result := formatValue(test.input)
		if result != test.expected {
			t.Errorf("formatValue(%v) = '%s', expected '%s'", test.input, result, test.expected)
		}
	}
}

func TestFormatBooleanValue(t *testing.T) {
	tests := []struct {
		input    interface{}
		expected string
	}{
		{true, "Yes"},
		{false, "No"},
		{1, "Yes"},
		{0, "No"},
		{int32(1), "Yes"},
		{int64(0), "No"},
		{1.0, "Yes"},
		{0.0, "No"},
		{"1", "Yes"},
		{"0", "No"},
		{"true", "Yes"},
		{"false", "No"},
		{"TRUE", "Yes"},
		{"FALSE", "No"},
		{"invalid", "No"},
		{[]string{"test"}, `[test]`},
	}

	for _, test := range tests {
		result := formatBooleanValue(test.input)
		if result != test.expected {
			t.Errorf("formatBooleanValue(%v) = '%s', expected '%s'", test.input, result, test.expected)
		}
	}
}

func TestIsBooleanField(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"active", true},
		{"installed", true},
		{"trial", true},
		{"external", true},
		{"firewall", true},
		{"template", true},
		{"dedicated", true},
		{"bare_metal", true},
		{"v2", true},
		{"is_active", true},
		{"has_permission", true},
		{"can_edit", true},
		{"is_something", true},
		{"name", false},
		{"description", false},
		{"id", false},
		{"email", false},
	}

	for _, test := range tests {
		result := isBooleanField(test.input)
		if result != test.expected {
			t.Errorf("isBooleanField('%s') = %v, expected %v", test.input, result, test.expected)
		}
	}
}

func TestFormatValueForField(t *testing.T) {
	formDef := createTestFormDef()
	
	// Test boolean field formatting
	result := formatValueForField(true, "active", formDef)
	if result != "Yes" {
		t.Errorf("Expected 'Yes' for boolean field, got '%s'", result)
	}
	
	// Test non-boolean field formatting
	result = formatValueForField("Test Name", "name", formDef)
	if result != "Test Name" {
		t.Errorf("Expected 'Test Name' for text field, got '%s'", result)
	}
	
	// Test field not in form definition (should use default formatting)
	result = formatValueForField(true, "unknown_field", formDef)
	if result != "Yes" {
		t.Errorf("Expected 'Yes' for unknown boolean field, got '%s'", result)
	}
}

func TestFormatList_MapData(t *testing.T) {
	// Test with map data instead of slice
	resp := &api.ListResponse{
		Data: map[string]interface{}{
			"item1": map[string]interface{}{"id": 1, "name": "Item 1"},
			"item2": map[string]interface{}{"id": 2, "name": "Item 2"},
		},
		Total:      2,
		Page:       1,
		TotalPages: 1,
	}
	formDef := createTestFormDef()
	
	err := FormatList(resp, formDef, TableFormat)
	if err != nil {
		t.Errorf("Expected no error for map data, got: %v", err)
	}
}

func TestFormatList_InvalidData(t *testing.T) {
	// Test with invalid data type
	resp := &api.ListResponse{
		Data:       "invalid data type",
		Total:      0,
		Page:       1,
		TotalPages: 1,
	}
	formDef := createTestFormDef()
	
	err := FormatList(resp, formDef, TableFormat)
	if err != nil {
		t.Errorf("Expected no error for invalid data type, got: %v", err)
	}
}

func TestFormatList_NoListFields(t *testing.T) {
	// Test with form definition that has no list fields
	formDef := &parser.FormDefinition{
		ListFields: map[string]parser.Field{},
		EditFields: map[string]parser.Field{
			"id": {Code: "id", Title: "ID", Type: "number"},
		},
	}
	
	resp := &api.ListResponse{
		Data: []interface{}{
			map[string]interface{}{"id": 1, "hostname": "test"},
		},
		Total:      1,
		Page:       1,
		TotalPages: 1,
	}
	
	err := FormatList(resp, formDef, TableFormat)
	if err != nil {
		t.Errorf("Expected no error when no list fields defined, got: %v", err)
	}
}

func TestFormatSingle_NoViewFields(t *testing.T) {
	// Test with form definition that has no view fields (should use edit fields)
	formDef := &parser.FormDefinition{
		ViewFields: map[string]parser.Field{},
		EditFields: map[string]parser.Field{
			"id":   {Code: "id", Title: "ID", Type: "number"},
			"name": {Code: "name", Title: "Name", Type: "text"},
		},
	}
	
	resp := &api.APIResponse{
		Data: map[string]interface{}{"id": 1, "name": "Test Item"},
	}
	
	err := FormatSingle(resp, formDef, TableFormat)
	if err != nil {
		t.Errorf("Expected no error when no view fields defined, got: %v", err)
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && 
		   (s == substr || 
			(len(s) > len(substr) && 
			 (s[:len(substr)] == substr || 
			  s[len(s)-len(substr):] == substr || 
			  indexOf(s, substr) >= 0)))
}

// Simple indexOf implementation
func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}