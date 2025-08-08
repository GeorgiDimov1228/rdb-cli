package validation

import (
	"testing"

	"rdb-cli/pkg/parser"
)

// Test helper to create a basic form definition
func createTestFormDef() *parser.FormDefinition {
	return &parser.FormDefinition{
		EditFields: map[string]parser.Field{
			"name": {
				Code:       "name",
				Title:      "Name",
				Type:       "text",
				Validation: "required|min:3|max:50",
			},
			"email": {
				Code:       "email",
				Title:      "Email",
				Type:       "email",
				Validation: "required",
			},
			"age": {
				Code:       "age",
				Title:      "Age",
				Type:       "number",
				Validation: "min:18|max:120",
			},
			"website": {
				Code:       "website",
				Title:      "Website",
				Type:       "url",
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
				Validation: "required",
			},
			"description": {
				Code:       "description",
				Title:      "Description",
				Type:       "textarea",
				Validation: "max:500",
			},
		},
	}
}

func TestNewValidator(t *testing.T) {
	formDef := createTestFormDef()
	validator := NewValidator(formDef)

	if validator == nil {
		t.Fatal("NewValidator returned nil")
	}

	if validator.formDef != formDef {
		t.Error("Validator form definition not set correctly")
	}
}

func TestValidationError_Error(t *testing.T) {
	result := &ValidationResult{
		Valid: false,
		Errors: []ValidationError{
			{
				Field:   "name",
				Message: "This field is required",
				Value:   "",
			},
			{
				Field:   "email",
				Message: "Must be a valid email address",
				Value:   "invalid-email",
			},
		},
	}

	expected := "Field 'name': This field is required\nField 'email': Must be a valid email address"
	actual := result.Error()

	if actual != expected {
		t.Errorf("Expected error message '%s', got '%s'", expected, actual)
	}

	// Test valid result
	validResult := &ValidationResult{Valid: true, Errors: []ValidationError{}}
	if validResult.Error() != "" {
		t.Error("Valid result should return empty error message")
	}
}

func TestValidateCreateData_ValidData(t *testing.T) {
	validator := NewValidator(createTestFormDef())
	
	data := map[string]interface{}{
		"name":        "John Doe",
		"email":       "john@example.com",
		"age":         25,
		"website":     "https://example.com",
		"active":      true,
		"category":    "admin",
		"description": "Test description",
	}

	result := validator.ValidateCreateData(data)

	if !result.Valid {
		t.Errorf("Expected valid result, got errors: %s", result.Error())
	}

	if len(result.Errors) != 0 {
		t.Errorf("Expected no errors, got %d errors", len(result.Errors))
	}
}

func TestValidateCreateData_MissingRequiredFields(t *testing.T) {
	validator := NewValidator(createTestFormDef())
	
	data := map[string]interface{}{
		"age": 25,
	}

	result := validator.ValidateCreateData(data)

	if result.Valid {
		t.Error("Expected invalid result due to missing required fields")
	}

	expectedErrors := 3 // name, email, and category are required
	if len(result.Errors) != expectedErrors {
		t.Errorf("Expected %d errors, got %d", expectedErrors, len(result.Errors))
	}

	// Check specific error messages
	errorFields := make(map[string]bool)
	for _, err := range result.Errors {
		errorFields[err.Field] = true
	}

	if !errorFields["name"] {
		t.Error("Expected error for missing 'name' field")
	}
	if !errorFields["email"] {
		t.Error("Expected error for missing 'email' field")
	}
	if !errorFields["category"] {
		t.Error("Expected error for missing 'category' field")
	}
}

func TestValidateUpdateData(t *testing.T) {
	validator := NewValidator(createTestFormDef())
	
	// For update, we only validate provided fields (no required field check)
	data := map[string]interface{}{
		"name": "Updated Name",
		"age":  30,
	}

	result := validator.ValidateUpdateData(data)

	if !result.Valid {
		t.Errorf("Expected valid result, got errors: %s", result.Error())
	}

	if len(result.Errors) != 0 {
		t.Errorf("Expected no errors, got %d errors", len(result.Errors))
	}
}

func TestValidateTextField(t *testing.T) {
	validator := NewValidator(createTestFormDef())
	result := &ValidationResult{Valid: true, Errors: []ValidationError{}}

	// Test valid text
	field := parser.Field{Code: "name", Type: "text", Validation: "min:3|max:10"}
	validator.validateTextField(field, "Valid", result)
	if len(result.Errors) != 0 {
		t.Error("Expected no errors for valid text")
	}

	// Test non-string value
	result.Errors = []ValidationError{}
	validator.validateTextField(field, 123, result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for non-string value")
	}

	// Test text too short
	result.Errors = []ValidationError{}
	validator.validateTextField(field, "Hi", result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for text too short")
	}

	// Test text too long
	result.Errors = []ValidationError{}
	validator.validateTextField(field, "This is way too long", result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for text too long")
	}
}

func TestValidateNumberField(t *testing.T) {
	validator := NewValidator(createTestFormDef())
	result := &ValidationResult{Valid: true, Errors: []ValidationError{}}

	field := parser.Field{Code: "age", Type: "number", Validation: "min:18|max:65"}

	// Test valid number as int
	validator.validateNumberField(field, 25, result)
	if len(result.Errors) != 0 {
		t.Error("Expected no errors for valid number")
	}

	// Test valid number as string
	result.Errors = []ValidationError{}
	validator.validateNumberField(field, "30", result)
	if len(result.Errors) != 0 {
		t.Error("Expected no errors for valid number string")
	}

	// Test invalid number type
	result.Errors = []ValidationError{}
	validator.validateNumberField(field, "not-a-number", result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for invalid number string")
	}

	// Test number too small
	result.Errors = []ValidationError{}
	validator.validateNumberField(field, 15, result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for number too small")
	}

	// Test number too large
	result.Errors = []ValidationError{}
	validator.validateNumberField(field, 70, result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for number too large")
	}
}

func TestValidateCheckboxField(t *testing.T) {
	validator := NewValidator(createTestFormDef())
	result := &ValidationResult{Valid: true, Errors: []ValidationError{}}

	field := parser.Field{Code: "active", Type: "checkbox"}

	// Test valid boolean
	validator.validateCheckboxField(field, true, result)
	if len(result.Errors) != 0 {
		t.Error("Expected no errors for valid boolean")
	}

	// Test valid string
	result.Errors = []ValidationError{}
	validator.validateCheckboxField(field, "true", result)
	if len(result.Errors) != 0 {
		t.Error("Expected no errors for valid string")
	}

	// Test valid int (0/1)
	result.Errors = []ValidationError{}
	validator.validateCheckboxField(field, 1, result)
	if len(result.Errors) != 0 {
		t.Error("Expected no errors for valid int")
	}

	// Test invalid type
	result.Errors = []ValidationError{}
	validator.validateCheckboxField(field, []string{"invalid"}, result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for invalid checkbox type")
	}
}

func TestValidateSelectField(t *testing.T) {
	validator := NewValidator(createTestFormDef())
	result := &ValidationResult{Valid: true, Errors: []ValidationError{}}

	field := parser.Field{Code: "category", Type: "select"}

	// Test valid string
	validator.validateSelectField(field, "admin", result)
	if len(result.Errors) != 0 {
		t.Error("Expected no errors for valid string")
	}

	// Test valid number
	result.Errors = []ValidationError{}
	validator.validateSelectField(field, 1, result)
	if len(result.Errors) != 0 {
		t.Error("Expected no errors for valid number")
	}

	// Test invalid type
	result.Errors = []ValidationError{}
	validator.validateSelectField(field, []string{"invalid"}, result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for invalid select type")
	}
}

func TestValidateEmailField(t *testing.T) {
	validator := NewValidator(createTestFormDef())
	result := &ValidationResult{Valid: true, Errors: []ValidationError{}}

	field := parser.Field{Code: "email", Type: "email"}

	// Test valid email
	validator.validateEmailField(field, "test@example.com", result)
	if len(result.Errors) != 0 {
		t.Error("Expected no errors for valid email")
	}

	// Test invalid email format
	result.Errors = []ValidationError{}
	validator.validateEmailField(field, "invalid-email", result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for invalid email format")
	}

	// Test non-string value
	result.Errors = []ValidationError{}
	validator.validateEmailField(field, 123, result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for non-string email")
	}
}

func TestValidateURLField(t *testing.T) {
	validator := NewValidator(createTestFormDef())
	result := &ValidationResult{Valid: true, Errors: []ValidationError{}}

	field := parser.Field{Code: "website", Type: "url"}

	// Test valid URL
	validator.validateURLField(field, "https://example.com", result)
	if len(result.Errors) != 0 {
		t.Error("Expected no errors for valid URL")
	}

	// Test invalid URL format
	result.Errors = []ValidationError{}
	validator.validateURLField(field, "not-a-url", result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for invalid URL format")
	}

	// Test non-string value
	result.Errors = []ValidationError{}
	validator.validateURLField(field, 123, result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for non-string URL")
	}
}

func TestValidateCustomPattern(t *testing.T) {
	validator := NewValidator(createTestFormDef())
	result := &ValidationResult{Valid: true, Errors: []ValidationError{}}

	field := parser.Field{Code: "code", Type: "text", Validation: "regex:^[A-Z]{3}$"}

	// Test valid pattern
	validator.validateCustomPattern(field, "ABC", result)
	if len(result.Errors) != 0 {
		t.Error("Expected no errors for valid pattern")
	}

	// Test invalid pattern
	result.Errors = []ValidationError{}
	validator.validateCustomPattern(field, "abc", result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for invalid pattern")
	}

	// Test non-string value
	result.Errors = []ValidationError{}
	validator.validateCustomPattern(field, 123, result)
	if len(result.Errors) != 1 {
		t.Error("Expected error for non-string value with pattern")
	}
}

func TestIsEmpty(t *testing.T) {
	tests := []struct {
		value    interface{}
		expected bool
	}{
		{nil, true},
		{"", true},
		{"   ", true},
		{"text", false},
		{0, false},
		{1, false},
		{0.0, false},
		{1.5, false},
		{true, false},
		{false, false},
	}

	for _, test := range tests {
		result := isEmpty(test.value)
		if result != test.expected {
			t.Errorf("isEmpty(%v) = %v, expected %v", test.value, result, test.expected)
		}
	}
}

func TestExtractNumber(t *testing.T) {
	tests := []struct {
		validation string
		prefix     string
		expected   int
	}{
		{"min:5", "min:", 5},
		{"max:100", "max:", 100},
		{"required|min:3|max:50", "min:", 3},
		{"required|min:3|max:50", "max:", 50},
		{"required", "min:", 0},
		{"min:", "min:", 0},
		{"min:abc", "min:", 0},
	}

	for _, test := range tests {
		result := extractNumber(test.validation, test.prefix)
		if result != test.expected {
			t.Errorf("extractNumber(%s, %s) = %d, expected %d", test.validation, test.prefix, result, test.expected)
		}
	}
}

func TestExtractString(t *testing.T) {
	tests := []struct {
		validation string
		prefix     string
		expected   string
	}{
		{"regex:^[A-Z]+$", "regex:", "^[A-Z]+$"},
		{"required|regex:^[0-9]{3}$|max:10", "regex:", "^[0-9]{3}$"},
		{"regex:pattern", "regex:", "pattern"},
		{"required", "regex:", ""},
		{"regex:", "regex:", ""},
	}

	for _, test := range tests {
		result := extractString(test.validation, test.prefix)
		if result != test.expected {
			t.Errorf("extractString(%s, %s) = %s, expected %s", test.validation, test.prefix, result, test.expected)
		}
	}
}

func TestComplexValidationScenarios(t *testing.T) {
	validator := NewValidator(createTestFormDef())

	// Test mixed valid and invalid data
	data := map[string]interface{}{
		"name":        "Jo", // Too short
		"email":       "valid@email.com",
		"age":         15, // Too young
		"website":     "invalid-url",
		"active":      true,
		"category":    "admin",
		"description": "Valid description",
	}

	result := validator.ValidateCreateData(data)

	if result.Valid {
		t.Error("Expected invalid result due to validation errors")
	}

	expectedErrors := 3 // name too short, age too young, invalid website URL
	if len(result.Errors) != expectedErrors {
		t.Errorf("Expected %d errors, got %d: %s", expectedErrors, len(result.Errors), result.Error())
	}
}

func TestEmptyFieldValidation(t *testing.T) {
	validator := NewValidator(createTestFormDef())

	// Test that non-required empty fields don't cause errors
	data := map[string]interface{}{
		"name":     "Valid Name",
		"email":    "valid@email.com",
		"category": "admin",
		"website":  "", // Empty but not required
		"age":      "", // Empty but not required
	}

	result := validator.ValidateCreateData(data)

	if !result.Valid {
		t.Errorf("Expected valid result, got errors: %s", result.Error())
	}
}

// Tests for helper functions

func TestCreateTestFormDef(t *testing.T) {
	t.Run("Returns non-nil form definition", func(t *testing.T) {
		formDef := createTestFormDef()
		if formDef == nil {
			t.Error("createTestFormDef should return non-nil FormDefinition")
		}
	})

	t.Run("Contains expected edit fields", func(t *testing.T) {
		formDef := createTestFormDef()
		
		expectedFields := []string{"name", "email", "age", "website", "active", "category", "description"}
		for _, fieldName := range expectedFields {
			if _, exists := formDef.EditFields[fieldName]; !exists {
				t.Errorf("createTestFormDef should contain edit field '%s'", fieldName)
			}
		}
	})

	t.Run("Fields have correct types", func(t *testing.T) {
		formDef := createTestFormDef()
		
		expectedTypes := map[string]string{
			"name":        "text",
			"email":       "email",
			"age":         "number",
			"website":     "url",
			"active":      "checkbox",
			"category":    "select",
			"description": "textarea",
		}
		
		for fieldName, expectedType := range expectedTypes {
			field, exists := formDef.EditFields[fieldName]
			if !exists {
				t.Errorf("Field '%s' should exist", fieldName)
				continue
			}
			
			if field.Type != expectedType {
				t.Errorf("Field '%s' should have type '%s', got '%s'", 
					fieldName, expectedType, field.Type)
			}
		}
	})

	t.Run("Fields have correct validation rules", func(t *testing.T) {
		formDef := createTestFormDef()
		
		expectedValidations := map[string]string{
			"name":        "required|min:3|max:50",
			"email":       "required",
			"age":         "min:18|max:120",
			"website":     "",
			"active":      "",
			"category":    "required",
			"description": "max:500",
		}
		
		for fieldName, expectedValidation := range expectedValidations {
			field, exists := formDef.EditFields[fieldName]
			if !exists {
				t.Errorf("Field '%s' should exist", fieldName)
				continue
			}
			
			if field.Validation != expectedValidation {
				t.Errorf("Field '%s' should have validation '%s', got '%s'", 
					fieldName, expectedValidation, field.Validation)
			}
		}
	})

	t.Run("Fields have correct titles", func(t *testing.T) {
		formDef := createTestFormDef()
		
		expectedTitles := map[string]string{
			"name":        "Name",
			"email":       "Email",
			"age":         "Age",
			"website":     "Website",
			"active":      "Active",
			"category":    "Category",
			"description": "Description",
		}
		
		for fieldName, expectedTitle := range expectedTitles {
			field, exists := formDef.EditFields[fieldName]
			if !exists {
				t.Errorf("Field '%s' should exist", fieldName)
				continue
			}
			
			if field.Title != expectedTitle {
				t.Errorf("Field '%s' should have title '%s', got '%s'", 
					fieldName, expectedTitle, field.Title)
			}
		}
	})

	t.Run("Fields have correct codes", func(t *testing.T) {
		formDef := createTestFormDef()
		
		for fieldName, field := range formDef.EditFields {
			if field.Code != fieldName {
				t.Errorf("Field '%s' should have code matching its name, got '%s'", 
					fieldName, field.Code)
			}
		}
	})

	t.Run("Multiple calls return consistent results", func(t *testing.T) {
		formDef1 := createTestFormDef()
		formDef2 := createTestFormDef()
		
		// They should be separate instances
		if formDef1 == formDef2 {
			t.Error("Multiple calls should return separate instances")
		}
		
		// But with the same content
		if len(formDef1.EditFields) != len(formDef2.EditFields) {
			t.Error("Multiple calls should return forms with same number of fields")
		}
		
		for fieldName, field1 := range formDef1.EditFields {
			field2, exists := formDef2.EditFields[fieldName]
			if !exists {
				t.Errorf("Field '%s' should exist in both form definitions", fieldName)
				continue
			}
			
			if field1.Type != field2.Type {
				t.Errorf("Field '%s' should have same type in both forms", fieldName)
			}
			
			if field1.Validation != field2.Validation {
				t.Errorf("Field '%s' should have same validation in both forms", fieldName)
			}
		}
	})

	t.Run("Can be used with NewValidator", func(t *testing.T) {
		formDef := createTestFormDef()
		
		// Should not panic
		validator := NewValidator(formDef)
		if validator == nil {
			t.Error("createTestFormDef should produce valid FormDefinition for NewValidator")
		}
		
		// Should be able to validate some data
		data := map[string]interface{}{
			"name":  "Test User",
			"email": "test@example.com",
			"age":   25,
		}
		
		result := validator.ValidateCreateData(data)
		// Should not crash - actual validation results depend on validator implementation
		_ = result
	})
}