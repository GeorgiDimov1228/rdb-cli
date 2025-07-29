package fields

import (
	"testing"

	"rdb-cli/pkg/parser"
)

func TestGenerateExampleValue(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		field    parser.Field
		expected string
	}{
		{
			name:     "text field with hostname",
			code:     "hostname",
			field:    parser.Field{Type: "text"},
			expected: "server-01",
		},
		{
			name:     "text field generic",
			code:     "description",
			field:    parser.Field{Type: "text"},
			expected: "example-value",
		},
		{
			name:     "textarea field",
			code:     "notes",
			field:    parser.Field{Type: "textarea"},
			expected: "example-value",
		},
		{
			name:     "select field with product_id",
			code:     "product_id",
			field:    parser.Field{Type: "select"},
			expected: "302",
		},
		{
			name:     "select field with ssh_key_id",
			code:     "ssh_key_id",
			field:    parser.Field{Type: "select"},
			expected: "3406",
		},
		{
			name:     "select field with vm_image_id",
			code:     "vm_image_id",
			field:    parser.Field{Type: "select"},
			expected: "1",
		},
		{
			name:     "select field with dc_id",
			code:     "dc_id",
			field:    parser.Field{Type: "select"},
			expected: "1",
		},
		{
			name:     "select field with cloud_provider_id",
			code:     "cloud_provider_id",
			field:    parser.Field{Type: "select"},
			expected: "121",
		},
		{
			name:     "select field with vpc_id",
			code:     "vpc_id",
			field:    parser.Field{Type: "select"},
			expected: "2",
		},
		{
			name:     "select field with net0_id",
			code:     "net0_id",
			field:    parser.Field{Type: "select"},
			expected: "678",
		},
		{
			name:     "select field generic ID",
			code:     "some_other_id",
			field:    parser.Field{Type: "select"},
			expected: "123",
		},
		{
			name:     "select field non-ID",
			code:     "status",
			field:    parser.Field{Type: "select"},
			expected: "1",
		},
		{
			name:     "dependentselect field",
			code:     "region_id",
			field:    parser.Field{Type: "dependentselect"},
			expected: "123",
		},
		{
			name:     "checkbox field",
			code:     "active",
			field:    parser.Field{Type: "checkbox"},
			expected: "",
		},
		{
			name:     "unknown field type",
			code:     "unknown_field",
			field:    parser.Field{Type: "unknown"},
			expected: "example-value",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := GenerateExampleValue(test.code, test.field)
			if result != test.expected {
				t.Errorf("GenerateExampleValue(%s, %+v) = %s, expected %s",
					test.code, test.field, result, test.expected)
			}
		})
	}
}

func TestGenerateTextExample(t *testing.T) {
	field := parser.Field{Type: "text"}
	
	tests := []struct {
		code     string
		expected string
	}{
		{"hostname", "server-01"},
		{"server_hostname", "server-01"},
		{"my_hostname_field", "server-01"},
		{"description", "example-value"},
		{"notes", "example-value"},
		{"title", "example-value"},
		{"random_field", "example-value"},
	}

	for _, test := range tests {
		t.Run(test.code, func(t *testing.T) {
			result := GenerateTextExample(test.code, field)
			if result != test.expected {
				t.Errorf("GenerateTextExample(%s) = %s, expected %s",
					test.code, result, test.expected)
			}
		})
	}
}

func TestGenerateSelectExample(t *testing.T) {
	field := parser.Field{Type: "select"}
	
	tests := []struct {
		code     string
		expected string
		desc     string
	}{
		// Client VM specific IDs (from actual working command)
		{"product_id", "302", "product ID should use specific value"},
		{"ssh_key_id", "3406", "SSH key ID should use specific value"},
		{"vm_image_id", "1", "VM image ID should use specific value"},
		{"dc_id", "1", "datacenter ID should use specific value"},
		{"cloud_provider_id", "121", "cloud provider ID should use specific value"},
		{"cloud_region_id", "631", "cloud region ID should use specific value"},
		{"vpc_id", "2", "VPC ID should use specific value"},
		{"net0_id", "678", "net0 ID should use specific value"},
		{"net1_id", "679", "net1 ID should use specific value"},
		{"net2_id", "680", "net2 ID should use specific value"},
		{"vm_group_id", "45", "VM group ID should use specific value"},
		{"product_group_id", "32", "product group ID should use specific value"},
		{"key_pair_id", "892", "key pair ID should use specific value"},
		{"queue_id", "15", "queue ID should use specific value"},
		
		// Generic ID pattern
		{"some_random_id", "123", "generic ID should use fallback value"},
		{"entity_id", "123", "entity ID should use fallback value"},
		
		// Non-ID fields
		{"status", "1", "non-ID field should use default"},
		{"type", "1", "non-ID field should use default"},
		{"category", "1", "non-ID field should use default"},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			result := GenerateSelectExample(test.code, field)
			if result != test.expected {
				t.Errorf("GenerateSelectExample(%s) = %s, expected %s",
					test.code, result, test.expected)
			}
		})
	}
}

func TestGenerateExampleValue_EdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		field    parser.Field
		expected string
	}{
		{
			name:     "empty code with text field",
			code:     "",
			field:    parser.Field{Type: "text"},
			expected: "example-value",
		},
		{
			name:     "empty code with select field",
			code:     "",
			field:    parser.Field{Type: "select"},
			expected: "1",
		},
		{
			name:     "empty field type",
			code:     "test_field",
			field:    parser.Field{Type: ""},
			expected: "example-value",
		},
		{
			name:     "hostname with select type",
			code:     "hostname",
			field:    parser.Field{Type: "select"},
			expected: "1",
		},
		{
			name:     "product_id with text type",
			code:     "product_id",
			field:    parser.Field{Type: "text"},
			expected: "example-value",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := GenerateExampleValue(test.code, test.field)
			if result != test.expected {
				t.Errorf("GenerateExampleValue(%s, %+v) = %s, expected %s",
					test.code, test.field, result, test.expected)
			}
		})
	}
}