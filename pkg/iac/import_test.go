package iac

import (
	"testing"
	"rdb-cli/pkg/parser"
)

func TestIsImportableField(t *testing.T) {
	tests := []struct {
		name     string
		field    parser.Field
		expected bool
	}{
		{
			name: "normal field",
			field: parser.Field{
				Code: "hostname",
				Type: "text",
			},
			expected: true,
		},
		{
			name: "id field should be skipped",
			field: parser.Field{
				Code: "id",
				Type: "text",
			},
			expected: false,
		},
		{
			name: "password field should be skipped",
			field: parser.Field{
				Code: "api_key",
				Type: "password",
			},
			expected: false,
		},
		{
			name: "created_at should be skipped",
			field: parser.Field{
				Code: "created_at",
				Type: "datetime",
			},
			expected: false,
		},
		{
			name: "readonly field should be skipped",
			field: parser.Field{
				Code:       "computed_field",
				Type:       "text",
				Validation: "required|readonly",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isImportableField(tt.field)
			if result != tt.expected {
				t.Errorf("isImportableField() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestBoolToStatus(t *testing.T) {
	tests := []struct {
		input    bool
		expected string
	}{
		{true, "Enabled"},
		{false, "Disabled"},
	}

	for _, tt := range tests {
		result := boolToStatus(tt.input)
		if result != tt.expected {
			t.Errorf("boolToStatus(%v) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}