package fields

import (
	"testing"

	"rdb-cli/pkg/parser"
)

func TestCategorizeFields(t *testing.T) {
	formDef := &parser.FormDefinition{
		EditFields: make(map[string]parser.Field),
	}
	
	// Add test fields
	formDef.EditFields["hostname"] = parser.Field{
		Type:       "text",
		Title:      "Hostname",
		Validation: "required",
	}
	formDef.EditFields["description"] = parser.Field{
		Type:  "text",
		Title: "Description",
	}
	formDef.EditFields["product_id"] = parser.Field{
		Type:       "select",
		Title:      "Product",
		Validation: "required|numeric",
	}
	formDef.EditFields["notes"] = parser.Field{
		Type:  "textarea",
		Title: "Notes",
	}
	
	required, optional := CategorizeFields(formDef)
	
	// Check required fields
	if len(required) != 2 {
		t.Errorf("Expected 2 required fields, got %d", len(required))
	}
	
	// Check optional fields
	if len(optional) != 2 {
		t.Errorf("Expected 2 optional fields, got %d", len(optional))
	}
	
	// Verify specific required fields
	requiredCodes := make(map[string]bool)
	for _, field := range required {
		requiredCodes[field.Code] = true
	}
	
	if !requiredCodes["hostname"] {
		t.Error("hostname should be in required fields")
	}
	if !requiredCodes["product_id"] {
		t.Error("product_id should be in required fields")
	}
	
	// Verify specific optional fields
	optionalCodes := make(map[string]bool)
	for _, field := range optional {
		optionalCodes[field.Code] = true
	}
	
	if !optionalCodes["description"] {
		t.Error("description should be in optional fields")
	}
	if !optionalCodes["notes"] {
		t.Error("notes should be in optional fields")
	}
}

func TestCollectFieldInfos(t *testing.T) {
	formDef := &parser.FormDefinition{
		EditFields: make(map[string]parser.Field),
	}
	
	// Add test fields in non-alphabetical order
	formDef.EditFields["zebra"] = parser.Field{
		Type:       "text",
		Title:      "Zebra Field",
		Validation: "required",
	}
	formDef.EditFields["alpha"] = parser.Field{
		Type:  "select",
		Title: "Alpha Field",
	}
	formDef.EditFields["beta"] = parser.Field{
		Type:       "textarea",
		Title:      "Beta Field",
		Validation: "min:5",
	}
	
	fieldInfos := CollectFieldInfos(formDef)
	
	// Check total count
	if len(fieldInfos) != 3 {
		t.Errorf("Expected 3 field infos, got %d", len(fieldInfos))
	}
	
	// Check alphabetical ordering
	expectedOrder := []string{"alpha", "beta", "zebra"}
	for i, expected := range expectedOrder {
		if fieldInfos[i].Code != expected {
			t.Errorf("Field %d: expected code %s, got %s", i, expected, fieldInfos[i].Code)
		}
	}
	
	// Check field info structure
	alphaField := fieldInfos[0]
	if alphaField.Code != "alpha" {
		t.Errorf("Expected code 'alpha', got %s", alphaField.Code)
	}
	if alphaField.Type != "select" {
		t.Errorf("Expected type 'select', got %s", alphaField.Type)
	}
	if alphaField.Title != "Alpha Field" {
		t.Errorf("Expected title 'Alpha Field', got %s", alphaField.Title)
	}
	if alphaField.Required {
		t.Error("Alpha field should not be required")
	}
	
	// Check required field
	zebraField := fieldInfos[2]
	if !zebraField.Required {
		t.Error("Zebra field should be required")
	}
	if zebraField.Validation != "required" {
		t.Errorf("Expected validation 'required', got %s", zebraField.Validation)
	}
}

func TestIsRequiredField(t *testing.T) {
	tests := []struct {
		name       string
		field      parser.Field
		expected   bool
	}{
		{
			name:     "field with required validation",
			field:    parser.Field{Validation: "required"},
			expected: true,
		},
		{
			name:     "field with required in compound validation",
			field:    parser.Field{Validation: "required|min:3"},
			expected: true,
		},
		{
			name:     "field with required at end",
			field:    parser.Field{Validation: "min:3|required"},
			expected: true,
		},
		{
			name:     "field without required",
			field:    parser.Field{Validation: "min:3|max:10"},
			expected: false,
		},
		{
			name:     "field with empty validation",
			field:    parser.Field{Validation: ""},
			expected: false,
		},
		{
			name:     "field with no validation",
			field:    parser.Field{},
			expected: false,
		},
		{
			name:     "field with similar but not required",
			field:    parser.Field{Validation: "require_something"},
			expected: false, // Does not contain exact "required" substring
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := IsRequiredField(test.field)
			if result != test.expected {
				t.Errorf("IsRequiredField(%+v) = %t, expected %t", test.field, result, test.expected)
			}
		})
	}
}

func TestFilterRequiredFields(t *testing.T) {
	fields := map[string]parser.Field{
		"hostname": {
			Type:       "text",
			Validation: "required",
		},
		"description": {
			Type: "text",
		},
		"product_id": {
			Type:       "select",
			Validation: "required|numeric",
		},
		"notes": {
			Type:       "textarea",
			Validation: "min:10",
		},
	}
	
	required := FilterRequiredFields(fields)
	
	// Check count
	if len(required) != 2 {
		t.Errorf("Expected 2 required fields, got %d", len(required))
	}
	
	// Check that correct fields are included
	if _, exists := required["hostname"]; !exists {
		t.Error("hostname should be in required fields")
	}
	if _, exists := required["product_id"]; !exists {
		t.Error("product_id should be in required fields")
	}
	
	// Check that optional fields are excluded
	if _, exists := required["description"]; exists {
		t.Error("description should not be in required fields")
	}
	if _, exists := required["notes"]; exists {
		t.Error("notes should not be in required fields")
	}
}

func TestGetFieldCodes(t *testing.T) {
	fields := map[string]parser.Field{
		"zebra":   {Type: "text"},
		"alpha":   {Type: "select"},
		"charlie": {Type: "textarea"},
		"beta":    {Type: "checkbox"},
	}
	
	codes := GetFieldCodes(fields)
	
	// Check count
	if len(codes) != 4 {
		t.Errorf("Expected 4 field codes, got %d", len(codes))
	}
	
	// Check alphabetical order
	expected := []string{"alpha", "beta", "charlie", "zebra"}
	for i, expectedCode := range expected {
		if codes[i] != expectedCode {
			t.Errorf("Field code %d: expected %s, got %s", i, expectedCode, codes[i])
		}
	}
}

func TestGetRequiredFieldCodes(t *testing.T) {
	fields := map[string]parser.Field{
		"hostname": {
			Type:       "text",
			Validation: "required",
		},
		"description": {
			Type: "text",
		},
		"product_id": {
			Type:       "select",
			Validation: "required|numeric",
		},
		"notes": {
			Type:       "textarea",
			Validation: "min:10",
		},
		"vm_image_id": {
			Type:       "select",
			Validation: "required",
		},
	}
	
	codes := GetRequiredFieldCodes(fields)
	
	// Check count
	if len(codes) != 3 {
		t.Errorf("Expected 3 required field codes, got %d", len(codes))
	}
	
	// Check alphabetical order and correct fields
	expected := []string{"hostname", "product_id", "vm_image_id"}
	for i, expectedCode := range expected {
		if codes[i] != expectedCode {
			t.Errorf("Required field code %d: expected %s, got %s", i, expectedCode, codes[i])
		}
	}
}

func TestCountFields(t *testing.T) {
	formDef := &parser.FormDefinition{
		EditFields: make(map[string]parser.Field),
	}
	
	// Add test fields
	formDef.EditFields["hostname"] = parser.Field{
		Type:       "text",
		Validation: "required",
	}
	formDef.EditFields["description"] = parser.Field{
		Type: "text",
	}
	formDef.EditFields["product_id"] = parser.Field{
		Type:       "select",
		Validation: "required|numeric",
	}
	formDef.EditFields["notes"] = parser.Field{
		Type: "textarea",
	}
	formDef.EditFields["ssh_key_id"] = parser.Field{
		Type:       "select",
		Validation: "required",
	}
	
	required, optional := CountFields(formDef)
	
	if required != 3 {
		t.Errorf("Expected 3 required fields, got %d", required)
	}
	
	if optional != 2 {
		t.Errorf("Expected 2 optional fields, got %d", optional)
	}
}

func TestCountFieldsEmptyForm(t *testing.T) {
	formDef := &parser.FormDefinition{
		EditFields: make(map[string]parser.Field),
	}
	
	required, optional := CountFields(formDef)
	
	if required != 0 {
		t.Errorf("Expected 0 required fields, got %d", required)
	}
	
	if optional != 0 {
		t.Errorf("Expected 0 optional fields, got %d", optional)
	}
}

func TestFieldInfoStructure(t *testing.T) {
	fieldInfo := FieldInfo{
		Code:       "test_field",
		Type:       "text",
		Title:      "Test Field",
		Required:   true,
		Validation: "required|min:3",
	}
	
	// Test that all fields are set correctly
	if fieldInfo.Code != "test_field" {
		t.Errorf("Expected Code 'test_field', got %s", fieldInfo.Code)
	}
	if fieldInfo.Type != "text" {
		t.Errorf("Expected Type 'text', got %s", fieldInfo.Type)
	}
	if fieldInfo.Title != "Test Field" {
		t.Errorf("Expected Title 'Test Field', got %s", fieldInfo.Title)
	}
	if !fieldInfo.Required {
		t.Error("Expected Required to be true")
	}
	if fieldInfo.Validation != "required|min:3" {
		t.Errorf("Expected Validation 'required|min:3', got %s", fieldInfo.Validation)
	}
}