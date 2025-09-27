package iac

import (
	"rdb-cli/pkg/parser"
	"strings"
	"testing"
)

func TestFieldValidator_ValidateFieldName(t *testing.T) {
	validator := NewFieldValidator()

	tests := []struct {
		name      string
		fieldName string
		formDef   *parser.FormDefinition
		wantErr   bool
		errMsg    string
	}{
		{
			name:      "valid field name",
			fieldName: "hostname",
			formDef: &parser.FormDefinition{
				EditFields: map[string]parser.Field{
					"hostname": {Code: "hostname", Type: "text"},
				},
			},
			wantErr: false,
		},
		{
			name:      "invalid characters in field name",
			fieldName: "host-name!@#",
			formDef:   nil,
			wantErr:   true,
			errMsg:    "invalid field name format",
		},
		{
			name:      "field starts with number",
			fieldName: "123hostname",
			formDef:   nil,
			wantErr:   true,
			errMsg:    "invalid field name format",
		},
		{
			name:      "field not in form definition",
			fieldName: "nonexistent",
			formDef: &parser.FormDefinition{
				EditFields: map[string]parser.Field{
					"hostname": {Code: "hostname", Type: "text"},
				},
			},
			wantErr: true,
			errMsg:  "not found in resource definition",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateFieldName(tt.fieldName, tt.formDef)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateFieldName() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("ValidateFieldName() error = %v, want error containing %s", err, tt.errMsg)
			}
		})
	}
}

func TestFieldValidator_ValidateFieldValue(t *testing.T) {
	validator := NewFieldValidator()

	tests := []struct {
		name       string
		fieldName  string
		fieldValue interface{}
		field      parser.Field
		wantErr    bool
		errMsg     string
	}{
		{
			name:       "valid text value",
			fieldName:  "hostname",
			fieldValue: "test-server",
			field:      parser.Field{Type: "text"},
			wantErr:    false,
		},
		{
			name:       "SQL injection attempt",
			fieldName:  "hostname",
			fieldValue: "'; DROP TABLE users; --",
			field:      parser.Field{Type: "text"},
			wantErr:    true,
			errMsg:     "dangerous content",
		},
		{
			name:       "command injection attempt",
			fieldName:  "hostname",
			fieldValue: "test$(rm -rf /)",
			field:      parser.Field{Type: "text"},
			wantErr:    true,
			errMsg:     "dangerous content",
		},
		{
			name:       "path traversal attempt",
			fieldName:  "path",
			fieldValue: "../../etc/passwd",
			field:      parser.Field{Type: "text"},
			wantErr:    true,
			errMsg:     "dangerous content",
		},
		{
			name:       "XSS attempt",
			fieldName:  "description",
			fieldValue: "<script>alert('xss')</script>",
			field:      parser.Field{Type: "text"},
			wantErr:    true,
			errMsg:     "dangerous content",
		},
		{
			name:       "invalid email",
			fieldName:  "email",
			fieldValue: "not-an-email",
			field:      parser.Field{Type: "email"},
			wantErr:    true,
			errMsg:     "valid email",
		},
		{
			name:       "valid email",
			fieldName:  "email",
			fieldValue: "test@example.com",
			field:      parser.Field{Type: "email"},
			wantErr:    false,
		},
		{
			name:       "invalid URL",
			fieldName:  "url",
			fieldValue: "not a url",
			field:      parser.Field{Type: "url"},
			wantErr:    true,
			errMsg:     "valid URL",
		},
		{
			name:       "valid URL",
			fieldName:  "url",
			fieldValue: "https://example.com",
			field:      parser.Field{Type: "url"},
			wantErr:    false,
		},
		{
			name:       "invalid number",
			fieldName:  "port",
			fieldValue: "abc",
			field:      parser.Field{Type: "number"},
			wantErr:    true,
			errMsg:     "numeric value",
		},
		{
			name:       "valid number",
			fieldName:  "port",
			fieldValue: "8080",
			field:      parser.Field{Type: "number"},
			wantErr:    false,
		},
		{
			name:       "required field empty",
			fieldName:  "hostname",
			fieldValue: "",
			field:      parser.Field{Type: "text", Validation: "required"},
			wantErr:    true,
			errMsg:     "required",
		},
		{
			name:       "min length violation",
			fieldName:  "hostname",
			fieldValue: "ab",
			field:      parser.Field{Type: "text", Validation: "min:3"},
			wantErr:    true,
			errMsg:     "at least 3 characters",
		},
		{
			name:       "max length violation",
			fieldName:  "hostname",
			fieldValue: "verylonghostname",
			field:      parser.Field{Type: "text", Validation: "max:10"},
			wantErr:    true,
			errMsg:     "at most 10 characters",
		},
		{
			name:       "value exceeds max field length",
			fieldName:  "description",
			fieldValue: strings.Repeat("a", 10001),
			field:      parser.Field{Type: "text"},
			wantErr:    true,
			errMsg:     "exceeds maximum length",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateFieldValue(tt.fieldName, tt.fieldValue, tt.field)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateFieldValue() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("ValidateFieldValue() error = %v, want error containing %s", err, tt.errMsg)
			}
		})
	}
}

func TestFieldValidator_ValidateResource(t *testing.T) {
	validator := NewFieldValidator()

	tests := []struct {
		name    string
		spec    ResourceSpec
		formDef *parser.FormDefinition
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid resource",
			spec: ResourceSpec{
				Type: "client_vm",
				Name: "test-vm",
				Fields: map[string]interface{}{
					"hostname": "test-server",
				},
			},
			formDef: &parser.FormDefinition{
				EditFields: map[string]parser.Field{
					"hostname": {Code: "hostname", Type: "text"},
				},
			},
			wantErr: false,
		},
		{
			name: "missing resource type",
			spec: ResourceSpec{
				Name: "test-vm",
				Fields: map[string]interface{}{
					"hostname": "test-server",
				},
			},
			wantErr: true,
			errMsg:  "resource type is required",
		},
		{
			name: "missing resource name",
			spec: ResourceSpec{
				Type: "client_vm",
				Fields: map[string]interface{}{
					"hostname": "test-server",
				},
			},
			wantErr: true,
			errMsg:  "resource name is required",
		},
		{
			name: "invalid resource name format",
			spec: ResourceSpec{
				Type: "client_vm",
				Name: "test vm with spaces",
				Fields: map[string]interface{}{
					"hostname": "test-server",
				},
			},
			wantErr: true,
			errMsg:  "invalid resource name format",
		},
		{
			name: "field validation error",
			spec: ResourceSpec{
				Type: "client_vm",
				Name: "test-vm",
				Fields: map[string]interface{}{
					"hostname": "'; DROP TABLE users; --",
				},
			},
			formDef: &parser.FormDefinition{
				EditFields: map[string]parser.Field{
					"hostname": {Code: "hostname", Type: "text"},
				},
			},
			wantErr: true,
			errMsg:  "dangerous content",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateResource(tt.spec, tt.formDef)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateResource() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("ValidateResource() error = %v, want error containing %s", err, tt.errMsg)
			}
		})
	}
}

func TestSanitizeFieldValue(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{
			name:     "simple string",
			input:    "test",
			expected: "test",
		},
		{
			name:     "string with spaces trimmed",
			input:    "  test  ",
			expected: "test",
		},
		{
			name:     "null bytes removed",
			input:    "test\x00value",
			expected: "testvalue",
		},
		{
			name:     "shell special characters quoted",
			input:    "test$value",
			expected: "'test$value'",
		},
		{
			name:     "single quotes escaped",
			input:    "test'value",
			expected: "'test'\\''value'",
		},
		{
			name:     "multiple special characters",
			input:    "test$(rm -rf /)",
			expected: "'test$(rm -rf /)'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeFieldValue(tt.input)
			if result != tt.expected {
				t.Errorf("SanitizeFieldValue() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestValidationHelpers(t *testing.T) {
	// Test isValidEmail
	emailTests := []struct {
		email string
		valid bool
	}{
		{"test@example.com", true},
		{"user.name@domain.co.uk", true},
		{"invalid", false},
		{"@example.com", false},
		{"test@", false},
		{"test@.com", false},
	}

	for _, tt := range emailTests {
		t.Run("email_"+tt.email, func(t *testing.T) {
			if isValidEmail(tt.email) != tt.valid {
				t.Errorf("isValidEmail(%s) = %v, want %v", tt.email, !tt.valid, tt.valid)
			}
		})
	}

	// Test isValidURL
	urlTests := []struct {
		url   string
		valid bool
	}{
		{"https://example.com", true},
		{"http://localhost:8080", true},
		{"ftp://files.example.com", true},
		{"not a url", false},
		{"example.com", false},
		{"://example.com", false},
	}

	for _, tt := range urlTests {
		t.Run("url_"+tt.url, func(t *testing.T) {
			if isValidURL(tt.url) != tt.valid {
				t.Errorf("isValidURL(%s) = %v, want %v", tt.url, !tt.valid, tt.valid)
			}
		})
	}

	// Test isNumeric
	numericTests := []struct {
		value string
		valid bool
	}{
		{"123", true},
		{"-456", true},
		{"3.14", true},
		{"-2.5", true},
		{"abc", false},
		{"12a", false},
		{"", false},
	}

	for _, tt := range numericTests {
		t.Run("numeric_"+tt.value, func(t *testing.T) {
			if isNumeric(tt.value) != tt.valid {
				t.Errorf("isNumeric(%s) = %v, want %v", tt.value, !tt.valid, tt.valid)
			}
		})
	}
}