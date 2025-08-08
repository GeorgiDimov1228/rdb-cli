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

