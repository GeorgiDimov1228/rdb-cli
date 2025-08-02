package interactive

import (
	"bufio"
	"strings"
	"testing"

	"rdb-cli/pkg/parser"
)

func TestPrompter_promptForText_ValidInput(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
		field    parser.Field
	}{
		{
			name:     "Simple text input",
			input:    "test value\n",
			expected: "test value",
			field: parser.Field{
				Code:  "text_field",
				Title: "Text Field",
				Type:  "text",
			},
		},
		{
			name:     "Input with spaces",
			input:    "  spaced value  \n",
			expected: "spaced value",
			field: parser.Field{
				Code:  "text_field",
				Title: "Text Field",
				Type:  "text",
			},
		},
		{
			name:     "URL input",
			input:    "https://example.com\n",
			expected: "https://example.com",
			field: parser.Field{
				Code:  "url_field",
				Title: "URL Field",
				Type:  "url",
			},
		},
		{
			name:     "Email input",
			input:    "user@example.com\n",
			expected: "user@example.com",
			field: parser.Field{
				Code:  "email_field",
				Title: "Email Field",
				Type:  "email",
			},
		},
		{
			name:     "Textarea input",
			input:    "multi line text\n",
			expected: "multi line text",
			field: parser.Field{
				Code:  "textarea_field",
				Title: "Textarea Field",
				Type:  "textarea",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			prompter := &Prompter{
				reader: bufio.NewReader(strings.NewReader(tc.input)),
			}

			result, err := prompter.promptForText(tc.field)

			if err != nil {
				t.Errorf("Expected no error, got: %v", err)
			}

			if result != tc.expected {
				t.Errorf("Expected '%s', got: '%s'", tc.expected, result)
			}
		})
	}
}

func TestPrompter_promptForNumber_ValidInput(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Positive integer",
			input:    "123\n",
			expected: "123",
		},
		{
			name:     "Zero",
			input:    "0\n",
			expected: "0",
		},
		{
			name:     "Negative integer",
			input:    "-456\n",
			expected: "-456",
		},
		{
			name:     "Number with spaces",
			input:    "  789  \n",
			expected: "789",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			field := parser.Field{
				Code:  "number_field",
				Title: "Number Field",
				Type:  "number",
			}

			prompter := &Prompter{
				reader: bufio.NewReader(strings.NewReader(tc.input)),
			}

			result, err := prompter.promptForNumber(field)

			if err != nil {
				t.Errorf("Expected no error, got: %v", err)
			}

			if result != tc.expected {
				t.Errorf("Expected '%s', got: '%s'", tc.expected, result)
			}
		})
	}
}

func TestPrompter_promptForNumber_InvalidInput(t *testing.T) {
	testCases := []struct {
		name  string
		input string
	}{
		{
			name:  "Non-numeric input",
			input: "abc\n123\n", // Provide valid input after invalid
		},
		{
			name:  "Empty input",
			input: "\n456\n", // Provide valid input after empty
		},
		{
			name:  "Mixed alphanumeric",
			input: "123abc\n789\n", // Provide valid input after invalid
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			field := parser.Field{
				Code:  "number_field",
				Title: "Number Field",
				Type:  "number",
			}

			prompter := &Prompter{
				reader: bufio.NewReader(strings.NewReader(tc.input)),
			}

			result, err := prompter.promptForNumber(field)

			if err != nil {
				t.Errorf("Expected no error after providing valid input, got: %v", err)
			}

			// Should have accepted the valid number after the invalid one
			if !strings.Contains(result, "123") && !strings.Contains(result, "456") && !strings.Contains(result, "789") {
				t.Errorf("Expected valid number in result, got: %s", result)
			}
		})
	}
}

func TestPrompter_promptForNumber_ValidFloatingPoint(t *testing.T) {
	field := parser.Field{
		Code:  "number_field",
		Title: "Number Field",
		Type:  "number",
	}

	prompter := &Prompter{
		reader: bufio.NewReader(strings.NewReader("123.45\n")),
	}

	result, err := prompter.promptForNumber(field)

	if err != nil {
		t.Errorf("Expected no error for floating point, got: %v", err)
	}

	if result != "123.45" {
		t.Errorf("Expected '123.45', got: '%s'", result)
	}
}

func TestPrompter_promptForCheckbox_ValidInput(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:     "True - y",
			input:    "y\n",
			expected: true,
		},
		{
			name:     "True - yes",
			input:    "yes\n",
			expected: true,
		},
		{
			name:     "True - Y",
			input:    "Y\n",
			expected: true,
		},
		{
			name:     "True - YES",
			input:    "YES\n",
			expected: true,
		},
		{
			name:     "False - n",
			input:    "n\n",
			expected: false,
		},
		{
			name:     "False - no",
			input:    "no\n",
			expected: false,
		},
		{
			name:     "False - N",
			input:    "N\n",
			expected: false,
		},
		{
			name:     "False - NO",
			input:    "NO\n",
			expected: false,
		},
		{
			name:     "False - empty (default)",
			input:    "\n",
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			field := parser.Field{
				Code:  "checkbox_field",
				Title: "Checkbox Field",
				Type:  "checkbox",
			}

			prompter := &Prompter{
				reader: bufio.NewReader(strings.NewReader(tc.input)),
			}

			result, err := prompter.promptForCheckbox(field)

			if err != nil {
				t.Errorf("Expected no error, got: %v", err)
			}

			if result != tc.expected {
				t.Errorf("Expected %t, got: %t", tc.expected, result)
			}
		})
	}
}

// Note: promptWithOptions tests skipped due to interface complexity with OptionsFetcher
// The option selection logic is tested through the dedicated options_test.go file
// which provides comprehensive coverage of the option fetching and parsing functionality

// Note: resolveOption tests skipped due to interface complexity with OptionsFetcher
// The core functionality is tested through the options_test.go file

func TestPrompter_promptForField_TypeDispatch(t *testing.T) {
	testCases := []struct {
		name      string
		fieldType string
		input     string
		shouldErr bool
	}{
		{
			name:      "Text field",
			fieldType: "text",
			input:     "test value\n",
			shouldErr: false,
		},
		{
			name:      "Number field",
			fieldType: "number",
			input:     "123\n",
			shouldErr: false,
		},
		{
			name:      "Checkbox field",
			fieldType: "checkbox",
			input:     "y\n",
			shouldErr: false,
		},
		{
			name:      "Unknown field type defaults to text",
			fieldType: "unknown",
			input:     "default text\n",
			shouldErr: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			field := parser.Field{
				Code:  "test_field",
				Title: "Test Field",
				Type:  tc.fieldType,
			}

			prompter := &Prompter{
				reader: bufio.NewReader(strings.NewReader(tc.input)),
			}

			_, err := prompter.promptForField(field)

			if tc.shouldErr && err == nil {
				t.Error("Expected error but got none")
			}

			if !tc.shouldErr && err != nil {
				t.Errorf("Expected no error, got: %v", err)
			}
		})
	}
}