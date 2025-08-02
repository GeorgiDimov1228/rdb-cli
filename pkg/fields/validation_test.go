package fields

import (
	"testing"
)

func TestParseValidation(t *testing.T) {
	tests := []struct {
		name       string
		validation string
		expected   ValidationInfo
	}{
		{
			name:       "empty validation",
			validation: "",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "none",
				HumanReadable: "No validation constraints",
			},
		},
		{
			name:       "simple required",
			validation: "required",
			expected: ValidationInfo{
				IsRequired:    true,
				Description:   "required",
				HumanReadable: "Required field",
			},
		},
		{
			name:       "required with min",
			validation: "required|min:3",
			expected: ValidationInfo{
				IsRequired:    true,
				Description:   "required|min:3",
				HumanReadable: "Required field; Minimum value: 3",
			},
		},
		{
			name:       "complex validation",
			validation: "required|min:3|max:255|email",
			expected: ValidationInfo{
				IsRequired:    true,
				Description:   "required|min:3|max:255|email",
				HumanReadable: "Required field; Minimum value: 3; Maximum value: 255; Must be a valid email address",
			},
		},
		{
			name:       "numeric only",
			validation: "numeric",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "numeric",
				HumanReadable: "Must be a number",
			},
		},
		{
			name:       "email validation",
			validation: "email",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "email",
				HumanReadable: "Must be a valid email address",
			},
		},
		{
			name:       "url validation",
			validation: "url",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "url",
				HumanReadable: "Must be a valid URL",
			},
		},
		{
			name:       "alpha validation",
			validation: "alpha",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "alpha",
				HumanReadable: "Only alphabetic characters allowed",
			},
		},
		{
			name:       "alpha_num validation",
			validation: "alpha_num",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "alpha_num",
				HumanReadable: "Only alphanumeric characters allowed",
			},
		},
		{
			name:       "alpha_dash validation",
			validation: "alpha_dash",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "alpha_dash",
				HumanReadable: "Only letters, numbers, dashes and underscores allowed",
			},
		},
		{
			name:       "between validation",
			validation: "between:5,10",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "between:5,10",
				HumanReadable: "Value range: 5,10",
			},
		},
		{
			name:       "regex validation",
			validation: "regex:^[a-zA-Z]+$",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "regex:^[a-zA-Z]+$",
				HumanReadable: "Must match pattern: ^[a-zA-Z]+$",
			},
		},
		{
			name:       "in validation",
			validation: "in:red,green,blue",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "in:red,green,blue",
				HumanReadable: "Allowed values: red,green,blue",
			},
		},
		{
			name:       "not_in validation",
			validation: "not_in:admin,root",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "not_in:admin,root",
				HumanReadable: "Forbidden values: admin,root",
			},
		},
		{
			name:       "confirmed validation",
			validation: "confirmed",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "confirmed",
				HumanReadable: "Must be confirmed (password confirmation)",
			},
		},
		{
			name:       "unique validation",
			validation: "unique",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "unique",
				HumanReadable: "Must be unique",
			},
		},
		{
			name:       "size validation",
			validation: "size:10",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "size:10",
				HumanReadable: "Must be exactly 10 characters/items",
			},
		},
		{
			name:       "integer validation",
			validation: "integer",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "integer",
				HumanReadable: "Must be an integer",
			},
		},
		{
			name:       "unknown validation rule",
			validation: "custom_rule:some_value",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "custom_rule:some_value",
				HumanReadable: "custom_rule:some_value",
			},
		},
		{
			name:       "mixed known and unknown",
			validation: "required|custom_rule|email",
			expected: ValidationInfo{
				IsRequired:    true,
				Description:   "required|custom_rule|email",
				HumanReadable: "Required field; custom_rule; Must be a valid email address",
			},
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := ParseValidation(test.validation)
			
			if result.IsRequired != test.expected.IsRequired {
				t.Errorf("IsRequired: expected %t, got %t", test.expected.IsRequired, result.IsRequired)
			}
			
			if result.Description != test.expected.Description {
				t.Errorf("Description: expected %s, got %s", test.expected.Description, result.Description)
			}
			
			if result.HumanReadable != test.expected.HumanReadable {
				t.Errorf("HumanReadable: expected %s, got %s", test.expected.HumanReadable, result.HumanReadable)
			}
		})
	}
}

func TestGetHumanReadableValidation(t *testing.T) {
	tests := []struct {
		validation string
		expected   string
	}{
		{"", "No validation constraints"},
		{"required", "Required field"},
		{"required|min:3", "Required field; Minimum value: 3"},
		{"email|unique", "Must be a valid email address; Must be unique"},
		{"numeric", "Must be a number"},
	}
	
	for _, test := range tests {
		t.Run(test.validation, func(t *testing.T) {
			result := GetHumanReadableValidation(test.validation)
			if result != test.expected {
				t.Errorf("GetHumanReadableValidation(%s) = %s, expected %s", test.validation, result, test.expected)
			}
		})
	}
}

func TestIsValidationRequired(t *testing.T) {
	tests := []struct {
		validation string
		expected   bool
	}{
		{"", false},
		{"required", true},
		{"required|min:3", true},
		{"min:3|required", true},
		{"email|numeric", false},
		{"unique", false},
		{"require_something", false}, // Does not contain exact "required"
	}
	
	for _, test := range tests {
		t.Run(test.validation, func(t *testing.T) {
			result := IsValidationRequired(test.validation)
			if result != test.expected {
				t.Errorf("IsValidationRequired(%s) = %t, expected %t", test.validation, result, test.expected)
			}
		})
	}
}

func TestGetValidationSeverity(t *testing.T) {
	tests := []struct {
		validation string
		expected   string
	}{
		{"", "none"},
		{"required", "required"},
		{"required|min:3", "required"},
		{"unique", "important"},
		{"email", "important"},
		{"email|unique", "important"},
		{"numeric", "optional"},
		{"min:3|max:10", "optional"},
		{"alpha", "optional"},
	}
	
	for _, test := range tests {
		t.Run(test.validation, func(t *testing.T) {
			result := GetValidationSeverity(test.validation)
			if result != test.expected {
				t.Errorf("GetValidationSeverity(%s) = %s, expected %s", test.validation, result, test.expected)
			}
		})
	}
}

func TestFormatValidationForDisplay(t *testing.T) {
	tests := []struct {
		name       string
		validation string
		maxLength  int
		expected   string
	}{
		{
			name:       "short validation within limit",
			validation: "required",
			maxLength:  50,
			expected:   "Required field",
		},
		{
			name:       "exact length limit",
			validation: "numeric",
			maxLength:  15,
			expected:   "Must be a nu...", // Truncated because of logic
		},
		{
			name:       "long validation truncated",
			validation: "required|min:3|max:255|email",
			maxLength:  20,
			expected:   "Required field; M...", // Truncated with ellipsis
		},
		{
			name:       "very short limit",
			validation: "required",
			maxLength:  5,
			expected:   "Re...", // Truncated to fit
		},
		{
			name:       "empty validation",
			validation: "",
			maxLength:  30,
			expected:   "No validation constraints",
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := FormatValidationForDisplay(test.validation, test.maxLength)
			if result != test.expected {
				t.Errorf("FormatValidationForDisplay(%s, %d) = %s, expected %s",
					test.validation, test.maxLength, result, test.expected)
			}
			
			// Also verify length constraint
			if len(result) > test.maxLength {
				t.Errorf("Result length %d exceeds maxLength %d", len(result), test.maxLength)
			}
		})
	}
}

func TestGetValidationIcon(t *testing.T) {
	tests := []struct {
		validation string
		expected   string
	}{
		{"required", "🔴"},           // Red circle for required
		{"required|min:3", "🔴"},    // Red circle for required
		{"unique", "🟡"},            // Yellow circle for important
		{"email", "🟡"},             // Yellow circle for important
		{"email|unique", "🟡"},      // Yellow circle for important
		{"numeric", "⚪"},           // White circle for optional
		{"min:3", "⚪"},             // White circle for optional
		{"", "⭕"},                  // Empty circle for no validation
	}
	
	for _, test := range tests {
		t.Run(test.validation, func(t *testing.T) {
			result := GetValidationIcon(test.validation)
			if result != test.expected {
				t.Errorf("GetValidationIcon(%s) = %s, expected %s", test.validation, result, test.expected)
			}
		})
	}
}

func TestValidationInfoStructure(t *testing.T) {
	validationInfo := ValidationInfo{
		IsRequired:    true,
		MinLength:     5,
		MaxLength:     255,
		Pattern:       "^[a-zA-Z]+$",
		Description:   "required|min:5|max:255|regex:^[a-zA-Z]+$",
		HumanReadable: "Required field; Minimum value: 5; Maximum value: 255; Must match pattern: ^[a-zA-Z]+$",
	}
	
	// Test that all fields are set correctly
	if !validationInfo.IsRequired {
		t.Error("Expected IsRequired to be true")
	}
	if validationInfo.MinLength != 5 {
		t.Errorf("Expected MinLength 5, got %d", validationInfo.MinLength)
	}
	if validationInfo.MaxLength != 255 {
		t.Errorf("Expected MaxLength 255, got %d", validationInfo.MaxLength)
	}
	if validationInfo.Pattern != "^[a-zA-Z]+$" {
		t.Errorf("Expected Pattern '^[a-zA-Z]+$', got %s", validationInfo.Pattern)
	}
	if validationInfo.Description != "required|min:5|max:255|regex:^[a-zA-Z]+$" {
		t.Errorf("Expected Description 'required|min:5|max:255|regex:^[a-zA-Z]+$', got %s", validationInfo.Description)
	}
	if !containsSubstring(validationInfo.HumanReadable, "Required field") {
		t.Error("HumanReadable should contain 'Required field'")
	}
}

func TestParseValidationEdgeCases(t *testing.T) {
	tests := []struct {
		name       string
		validation string
		expected   ValidationInfo
	}{
		{
			name:       "validation with spaces",
			validation: " required | min:3 ",
			expected: ValidationInfo{
				IsRequired:    true,
				Description:   " required | min:3 ",
				HumanReadable: "Required field; Minimum value: 3",
			},
		},
		{
			name:       "empty rules in validation",
			validation: "required||min:3",
			expected: ValidationInfo{
				IsRequired:    true,
				Description:   "required||min:3",
				HumanReadable: "Required field; Minimum value: 3",
			},
		},
		{
			name:       "single pipe",
			validation: "|",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "|",
				HumanReadable: "No validation constraints",
			},
		},
		{
			name:       "multiple pipes",
			validation: "|||",
			expected: ValidationInfo{
				IsRequired:    false,
				Description:   "|||",
				HumanReadable: "No validation constraints",
			},
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := ParseValidation(test.validation)
			
			if result.IsRequired != test.expected.IsRequired {
				t.Errorf("IsRequired: expected %t, got %t", test.expected.IsRequired, result.IsRequired)
			}
			
			if result.HumanReadable != test.expected.HumanReadable {
				t.Errorf("HumanReadable: expected %s, got %s", test.expected.HumanReadable, result.HumanReadable)
			}
		})
	}
}

// Helper function to check if a string contains a substring
func containsSubstring(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || 
		func() bool {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
			return false
		}())
}