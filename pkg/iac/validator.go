package iac

import (
	"fmt"
	"regexp"
	"strings"
	"rdb-cli/pkg/parser"
)

// FieldValidator validates field names and values for security and correctness
type FieldValidator struct {
	// Patterns that could indicate injection attempts
	dangerousPatterns []*regexp.Regexp

	// Valid field name pattern (alphanumeric with underscores)
	validFieldPattern *regexp.Regexp

	// Maximum field value length to prevent overflow
	maxFieldLength int
}

// NewFieldValidator creates a new field validator
func NewFieldValidator() *FieldValidator {
	return &FieldValidator{
		dangerousPatterns: []*regexp.Regexp{
			regexp.MustCompile(`(?i)(drop\s+table|delete\s+from|update\s+set|insert\s+into)`), // SQL injection
			regexp.MustCompile(`(?i)(\$\(|`+"`"+`|&&|\|\||;|\n|\r)`),                          // Command injection
			regexp.MustCompile(`(?i)(\.\.\/|\.\.\\)`),                                         // Path traversal
			regexp.MustCompile(`(?i)(<script|javascript:|onerror=)`),                          // XSS attempts
			regexp.MustCompile(`(?i)(\x00|\x1a)`),                                            // Null bytes
		},
		validFieldPattern: regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`),
		maxFieldLength:    10000, // Reasonable limit for field values
	}
}

// ValidateFieldName checks if a field name is valid and safe
func (v *FieldValidator) ValidateFieldName(fieldName string, formDef *parser.FormDefinition) error {
	// Check if field name matches valid pattern
	if !v.validFieldPattern.MatchString(fieldName) {
		return fmt.Errorf("invalid field name format: %s (must be alphanumeric with underscores)", fieldName)
	}

	// Check if field exists in form definition
	if formDef != nil {
		if _, exists := formDef.EditFields[fieldName]; !exists {
			// Also check ListFields and ViewFields as fallback
			if _, exists := formDef.ListFields[fieldName]; !exists {
				if _, exists := formDef.ViewFields[fieldName]; !exists {
					// List available fields for better error message
					availableFields := make([]string, 0, len(formDef.EditFields))
					for field := range formDef.EditFields {
						availableFields = append(availableFields, field)
					}

					if len(availableFields) > 5 {
						availableFields = availableFields[:5]
						availableFields = append(availableFields, "...")
					}

					return fmt.Errorf("field '%s' not found in resource definition. Available fields: %s",
						fieldName, strings.Join(availableFields, ", "))
				}
			}
		}
	}

	return nil
}

// ValidateFieldValue checks if a field value is safe
func (v *FieldValidator) ValidateFieldValue(fieldName string, fieldValue interface{}, field parser.Field) error {
	// Convert value to string for validation
	valueStr := fmt.Sprintf("%v", fieldValue)

	// Check length
	if len(valueStr) > v.maxFieldLength {
		return fmt.Errorf("field '%s' value exceeds maximum length of %d characters", fieldName, v.maxFieldLength)
	}

	// Check for dangerous patterns
	for _, pattern := range v.dangerousPatterns {
		if pattern.MatchString(valueStr) {
			return fmt.Errorf("field '%s' contains potentially dangerous content", fieldName)
		}
	}

	// Field-type specific validation
	switch field.Type {
	case "email":
		if !isValidEmail(valueStr) {
			return fmt.Errorf("field '%s' must be a valid email address", fieldName)
		}
	case "url":
		if !isValidURL(valueStr) {
			return fmt.Errorf("field '%s' must be a valid URL", fieldName)
		}
	case "number":
		if !isNumeric(valueStr) {
			return fmt.Errorf("field '%s' must be a numeric value", fieldName)
		}
	case "checkbox":
		// Boolean values are acceptable
		if valueStr != "true" && valueStr != "false" && valueStr != "1" && valueStr != "0" {
			return fmt.Errorf("field '%s' must be a boolean value", fieldName)
		}
	}

	// Validate against field's validation rules
	if field.Validation != "" {
		if err := v.validateFieldRules(fieldName, valueStr, field.Validation); err != nil {
			return err
		}
	}

	return nil
}

// validateFieldRules validates a value against field validation rules
func (v *FieldValidator) validateFieldRules(fieldName, value, rules string) error {
	ruleParts := strings.Split(rules, "|")

	for _, rule := range ruleParts {
		rule = strings.TrimSpace(rule)

		if rule == "required" && value == "" {
			return fmt.Errorf("field '%s' is required", fieldName)
		}

		if strings.HasPrefix(rule, "min:") {
			minStr := strings.TrimPrefix(rule, "min:")
			var minVal int
			if _, err := fmt.Sscanf(minStr, "%d", &minVal); err == nil {
				if len(value) < minVal {
					return fmt.Errorf("field '%s' must be at least %d characters", fieldName, minVal)
				}
			}
		}

		if strings.HasPrefix(rule, "max:") {
			maxStr := strings.TrimPrefix(rule, "max:")
			var maxVal int
			if _, err := fmt.Sscanf(maxStr, "%d", &maxVal); err == nil {
				if len(value) > maxVal {
					return fmt.Errorf("field '%s' must be at most %d characters", fieldName, maxVal)
				}
			}
		}
	}

	return nil
}

// ValidateResource validates an entire resource specification
func (v *FieldValidator) ValidateResource(spec ResourceSpec, formDef *parser.FormDefinition) error {
	// Validate resource type
	if spec.Type == "" {
		return fmt.Errorf("resource type is required")
	}

	// Validate resource name
	if spec.Name == "" {
		return fmt.Errorf("resource name is required")
	}

	// Validate resource name format
	if !v.validFieldPattern.MatchString(strings.ReplaceAll(spec.Name, "-", "_")) {
		return fmt.Errorf("invalid resource name format: %s", spec.Name)
	}

	// Validate all fields
	for fieldName, fieldValue := range spec.Fields {
		// Validate field name
		if err := v.ValidateFieldName(fieldName, formDef); err != nil {
			return fmt.Errorf("in resource '%s': %w", spec.Name, err)
		}

		// Get field definition
		if formDef != nil {
			if field, exists := formDef.EditFields[fieldName]; exists {
				// Validate field value
				if err := v.ValidateFieldValue(fieldName, fieldValue, field); err != nil {
					return fmt.Errorf("in resource '%s': %w", spec.Name, err)
				}
			}
		}
	}

	return nil
}

// Helper functions for specific validation types

func isValidEmail(email string) bool {
	// Basic email validation
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func isValidURL(url string) bool {
	// Basic URL validation
	urlRegex := regexp.MustCompile(`^(https?|ftp)://[^\s/$.?#].[^\s]*$`)
	return urlRegex.MatchString(url)
}

func isNumeric(value string) bool {
	// Check if value is numeric
	numericRegex := regexp.MustCompile(`^-?\d+(\.\d+)?$`)
	return numericRegex.MatchString(value)
}

// SanitizeFieldValue sanitizes a field value for safe use
func SanitizeFieldValue(value interface{}) string {
	str := fmt.Sprintf("%v", value)

	// Remove null bytes
	str = strings.ReplaceAll(str, "\x00", "")
	str = strings.ReplaceAll(str, "\x1a", "")

	// Trim whitespace
	str = strings.TrimSpace(str)

	// Escape special characters for shell commands if needed
	// This is a basic implementation - more sophisticated escaping may be needed
	if strings.ContainsAny(str, `$'"` + "`" + `\;|&<>(){}[]`) {
		// Quote the string to prevent shell interpretation
		str = fmt.Sprintf("'%s'", strings.ReplaceAll(str, "'", "'\\''"))
	}

	return str
}