package fields

import (
	"bytes"
	"io"
	"os"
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
			"port": {
				Code:       "port",
				Title:      "Port Number",
				Type:       "number",
				Validation: "min:1,max:65535",
			},
			"active": {
				Code:       "active",
				Title:      "Active Status",
				Type:       "checkbox",
				Validation: "",
			},
			"description": {
				Code:       "description",
				Title:      "Description",
				Type:       "textarea",
				Validation: "",
			},
		},
	}
}

func TestNewDisplayEngine(t *testing.T) {
	engine := NewDisplayEngine()
	if engine == nil {
		t.Error("NewDisplayEngine should return non-nil engine")
	}
}

func TestDisplayEngine_CollectFieldInfos(t *testing.T) {
	engine := NewDisplayEngine()
	formDef := createTestFormDef()
	
	// Test collecting all fields
	allFields := engine.collectFieldInfos(formDef, false)
	
	if len(allFields) != 4 {
		t.Errorf("Expected 4 fields, got %d", len(allFields))
	}
	
	// Check that fields are sorted alphabetically
	expectedOrder := []string{"active", "description", "hostname", "port"}
	for i, field := range allFields {
		if field.Code != expectedOrder[i] {
			t.Errorf("Fields should be sorted alphabetically. Expected %s at position %d, got %s", 
				expectedOrder[i], i, field.Code)
		}
	}
	
	// Check required field detection
	var hostnameField *FieldInfo
	for _, field := range allFields {
		if field.Code == "hostname" {
			hostnameField = &field
			break
		}
	}
	
	if hostnameField == nil {
		t.Error("Hostname field should be present")
	} else if !hostnameField.Required {
		t.Error("Hostname field should be marked as required")
	}
}

func TestDisplayEngine_CollectFieldInfos_RequiredOnly(t *testing.T) {
	engine := NewDisplayEngine()
	formDef := createTestFormDef()
	
	// Test collecting only required fields
	requiredFields := engine.collectFieldInfos(formDef, true)
	
	// Should only have hostname field (the only required one)
	if len(requiredFields) != 1 {
		t.Errorf("Expected 1 required field, got %d", len(requiredFields))
	}
	
	if len(requiredFields) > 0 && requiredFields[0].Code != "hostname" {
		t.Errorf("Expected required field to be 'hostname', got '%s'", requiredFields[0].Code)
	}
}

func TestDisplayEngine_DisplayFields_Table(t *testing.T) {
	engine := NewDisplayEngine()
	formDef := createTestFormDef()
	
	// Capture stdout
	originalStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	
	// Call the method
	err := engine.DisplayFields(formDef, false, "table")
	
	// Restore stdout
	w.Close()
	os.Stdout = originalStdout
	
	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()
	
	if err != nil {
		t.Errorf("DisplayFields should not return error: %v", err)
	}
	
	// Check that output contains expected elements
	if !strings.Contains(output, "Test Virtual Machines") {
		t.Error("Output should contain resource title")
	}
	
	if !strings.Contains(output, "Required Fields") {
		t.Error("Output should contain required fields section")
	}
	
	if !strings.Contains(output, "Optional Fields") {
		t.Error("Output should contain optional fields section")
	}
	
	if !strings.Contains(output, "--hostname") {
		t.Error("Output should contain hostname field")
	}
	
	if !strings.Contains(output, "Total Fields: 4") {
		t.Error("Output should show total field count")
	}
}

func TestDisplayEngine_DisplayFields_RequiredOnly(t *testing.T) {
	engine := NewDisplayEngine()
	formDef := createTestFormDef()
	
	// Capture stdout
	originalStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	
	// Call the method with requiredOnly = true
	err := engine.DisplayFields(formDef, true, "table")
	
	// Restore stdout
	w.Close()
	os.Stdout = originalStdout
	
	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()
	
	if err != nil {
		t.Errorf("DisplayFields should not return error: %v", err)
	}
	
	// Should only show required fields
	if !strings.Contains(output, "--hostname") {
		t.Error("Output should contain required hostname field")
	}
	
	// Should not show optional fields section if only required fields requested
	if strings.Contains(output, "--port") {
		t.Error("Output should not contain optional port field when requiredOnly=true")
	}
	
	if !strings.Contains(output, "Total Fields: 1") {
		t.Error("Output should show total field count as 1 for required only")
	}
}

func TestDisplayEngine_DisplayFields_JSON(t *testing.T) {
	engine := NewDisplayEngine()
	formDef := createTestFormDef()
	
	// Capture stdout
	originalStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	
	// Call the method
	err := engine.DisplayFields(formDef, false, "json")
	
	// Restore stdout
	w.Close()
	os.Stdout = originalStdout
	
	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()
	
	if err != nil {
		t.Errorf("DisplayFields should not return error: %v", err)
	}
	
	// Check that output contains JSON structure
	if !strings.Contains(output, `"fields"`) {
		t.Error("JSON output should contain 'fields' key")
	}
	
	if !strings.Contains(output, `"total"`) {
		t.Error("JSON output should contain 'total' key")
	}
	
	if !strings.Contains(output, `"hostname"`) {
		t.Error("JSON output should contain hostname field")
	}
	
	if !strings.Contains(output, `"required"`) {
		t.Error("JSON output should contain required field information")
	}
}

func TestDisplayEngine_DisplayFields_YAML(t *testing.T) {
	engine := NewDisplayEngine()
	formDef := createTestFormDef()
	
	// Capture stdout
	originalStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	
	// Call the method
	err := engine.DisplayFields(formDef, false, "yaml")
	
	// Restore stdout
	w.Close()
	os.Stdout = originalStdout
	
	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()
	
	if err != nil {
		t.Errorf("DisplayFields should not return error: %v", err)
	}
	
	// Check that output contains YAML structure
	if !strings.Contains(output, "fields:") {
		t.Error("YAML output should contain 'fields:' key")
	}
	
	if !strings.Contains(output, "total:") {
		t.Error("YAML output should contain 'total:' key")
	}
	
	if !strings.Contains(output, "hostname") {
		t.Error("YAML output should contain hostname field")
	}
}

func TestDisplayEngine_DisplayFields_EmptyForm(t *testing.T) {
	engine := NewDisplayEngine()
	formDef := &parser.FormDefinition{
		Form: parser.FormInfo{
			Title: "Empty Resource",
		},
		EditFields: map[string]parser.Field{}, // No fields
	}
	
	// Capture stdout
	originalStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	
	// Call the method
	err := engine.DisplayFields(formDef, false, "table")
	
	// Restore stdout
	w.Close()
	os.Stdout = originalStdout
	
	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()
	
	if err != nil {
		t.Errorf("DisplayFields should not return error: %v", err)
	}
	
	// Should still show header and total
	if !strings.Contains(output, "Empty Resource") {
		t.Error("Output should contain resource title even when empty")
	}
	
	if !strings.Contains(output, "Total Fields: 0") {
		t.Error("Output should show zero total fields")
	}
}