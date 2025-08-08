package validation

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"rdb-cli/pkg/parser"
)

// ValidationError represents a validation error for a specific field
type ValidationError struct {
	Field   string
	Message string
	Value   interface{}
}

// ValidationResult contains the result of validation
type ValidationResult struct {
	Valid  bool
	Errors []ValidationError
}

// Error returns a formatted error message
func (vr *ValidationResult) Error() string {
	if vr.Valid {
		return ""
	}
	
	var messages []string
	for _, err := range vr.Errors {
		messages = append(messages, fmt.Sprintf("Field '%s': %s", err.Field, err.Message))
	}
	
	return strings.Join(messages, "\n")
}

// Validator validates form data against form definitions
type Validator struct {
	formDef *parser.FormDefinition
}

// NewValidator creates a new validator for a form definition
func NewValidator(formDef *parser.FormDefinition) *Validator {
	return &Validator{
		formDef: formDef,
	}
}

// ValidateCreateData validates data for create operations
func (v *Validator) ValidateCreateData(data map[string]interface{}) *ValidationResult {
	result := &ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	// Validate required fields
	v.validateRequiredFields(data, result)
	
	// Validate individual fields
	v.validateFields(data, result)
	
	result.Valid = len(result.Errors) == 0
	return result
}

// ValidateUpdateData validates data for update operations
func (v *Validator) ValidateUpdateData(data map[string]interface{}) *ValidationResult {
	result := &ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	// For updates, we only validate fields that are provided
	// (don't check for required fields as they may not be changing)
	v.validateFields(data, result)
	
	result.Valid = len(result.Errors) == 0
	return result
}

// validateRequiredFields checks that all required fields are present
func (v *Validator) validateRequiredFields(data map[string]interface{}, result *ValidationResult) {
	for _, field := range v.formDef.EditFields {
		if field.Validation == "required" || strings.Contains(field.Validation, "required") {
			if value, exists := data[field.Code]; !exists || isEmpty(value) {
				result.Errors = append(result.Errors, ValidationError{
					Field:   field.Code,
					Message: fmt.Sprintf("This field is required (%s)", field.Title),
					Value:   value,
				})
			}
		}
	}
}

// validateFields validates individual field values
func (v *Validator) validateFields(data map[string]interface{}, result *ValidationResult) {
	for fieldCode, value := range data {
		if field, exists := v.formDef.EditFields[fieldCode]; exists {
			v.validateField(field, value, result)
		}
	}
}

// validateField validates a single field value
func (v *Validator) validateField(field parser.Field, value interface{}, result *ValidationResult) {
	// Skip validation for empty values unless field is required
	if isEmpty(value) && field.Validation != "required" {
		return
	}
	
	// Type-specific validation
	switch field.Type {
	case "text", "textarea":
		v.validateTextField(field, value, result)
	case "number":
		v.validateNumberField(field, value, result)
	case "checkbox":
		v.validateCheckboxField(field, value, result)
	case "select", "dependentselect":
		v.validateSelectField(field, value, result)
	case "email":
		v.validateEmailField(field, value, result)
	case "url":
		v.validateURLField(field, value, result)
	}
	
	// Custom validation patterns
	if field.Validation != "" && field.Validation != "required" {
		v.validateCustomPattern(field, value, result)
	}
}

// validateTextField validates text fields
func (v *Validator) validateTextField(field parser.Field, value interface{}, result *ValidationResult) {
	str, ok := value.(string)
	if !ok {
		result.Errors = append(result.Errors, ValidationError{
			Field:   field.Code,
			Message: "Must be a text value",
			Value:   value,
		})
		return
	}
	
	// Check for minimum length (if specified in validation)
	if strings.Contains(field.Validation, "min:") {
		if minLen := extractNumber(field.Validation, "min:"); minLen > 0 {
			if len(str) < minLen {
				result.Errors = append(result.Errors, ValidationError{
					Field:   field.Code,
					Message: fmt.Sprintf("Must be at least %d characters long", minLen),
					Value:   value,
				})
			}
		}
	}
	
	// Check for maximum length (if specified in validation)
	if strings.Contains(field.Validation, "max:") {
		if maxLen := extractNumber(field.Validation, "max:"); maxLen > 0 {
			if len(str) > maxLen {
				result.Errors = append(result.Errors, ValidationError{
					Field:   field.Code,
					Message: fmt.Sprintf("Must be no more than %d characters long", maxLen),
					Value:   value,
				})
			}
		}
	}
}

// validateNumberField validates number fields
func (v *Validator) validateNumberField(field parser.Field, value interface{}, result *ValidationResult) {
	var num float64
	var err error
	
	switch v := value.(type) {
	case string:
		num, err = strconv.ParseFloat(v, 64)
	case float64:
		num = v
	case int:
		num = float64(v)
	case int64:
		num = float64(v)
	default:
		result.Errors = append(result.Errors, ValidationError{
			Field:   field.Code,
			Message: "Must be a number",
			Value:   value,
		})
		return
	}
	
	if err != nil {
		result.Errors = append(result.Errors, ValidationError{
			Field:   field.Code,
			Message: "Must be a valid number",
			Value:   value,
		})
		return
	}
	
	// Check for minimum value
	if strings.Contains(field.Validation, "min:") {
		if minVal := extractNumber(field.Validation, "min:"); num < float64(minVal) {
			result.Errors = append(result.Errors, ValidationError{
				Field:   field.Code,
				Message: fmt.Sprintf("Must be at least %d", minVal),
				Value:   value,
			})
		}
	}
	
	// Check for maximum value
	if strings.Contains(field.Validation, "max:") {
		if maxVal := extractNumber(field.Validation, "max:"); num > float64(maxVal) {
			result.Errors = append(result.Errors, ValidationError{
				Field:   field.Code,
				Message: fmt.Sprintf("Must be no more than %d", maxVal),
				Value:   value,
			})
		}
	}
}

// validateCheckboxField validates checkbox fields
func (v *Validator) validateCheckboxField(field parser.Field, value interface{}, result *ValidationResult) {
	switch value.(type) {
	case bool, string:
		// Valid boolean types
		return
	case int, int64:
		// Accept 0/1 as valid boolean values
		return
	default:
		result.Errors = append(result.Errors, ValidationError{
			Field:   field.Code,
			Message: "Must be a boolean value (true/false)",
			Value:   value,
		})
	}
}

// validateSelectField validates select fields
func (v *Validator) validateSelectField(field parser.Field, value interface{}, result *ValidationResult) {
	// For now, just validate that it's a string or number
	// In the future, we could validate against available options
	switch value.(type) {
	case string, int, int64, float64:
		// Valid select value types
		return
	default:
		result.Errors = append(result.Errors, ValidationError{
			Field:   field.Code,
			Message: "Must be a valid selection",
			Value:   value,
		})
	}
}

// validateEmailField validates email fields
func (v *Validator) validateEmailField(field parser.Field, value interface{}, result *ValidationResult) {
	str, ok := value.(string)
	if !ok {
		result.Errors = append(result.Errors, ValidationError{
			Field:   field.Code,
			Message: "Must be a text value",
			Value:   value,
		})
		return
	}
	
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(str) {
		result.Errors = append(result.Errors, ValidationError{
			Field:   field.Code,
			Message: "Must be a valid email address",
			Value:   value,
		})
	}
}

// validateURLField validates URL fields
func (v *Validator) validateURLField(field parser.Field, value interface{}, result *ValidationResult) {
	str, ok := value.(string)
	if !ok {
		result.Errors = append(result.Errors, ValidationError{
			Field:   field.Code,
			Message: "Must be a text value",
			Value:   value,
		})
		return
	}
	
	urlRegex := regexp.MustCompile(`^https?://[^\s/$.?#].[^\s]*$`)
	if !urlRegex.MatchString(str) {
		result.Errors = append(result.Errors, ValidationError{
			Field:   field.Code,
			Message: "Must be a valid URL (starting with http:// or https://)",
			Value:   value,
		})
	}
}

// validateCustomPattern validates custom validation patterns
func (v *Validator) validateCustomPattern(field parser.Field, value interface{}, result *ValidationResult) {
	// Handle custom validation patterns like regex, specific formats, etc.
	if strings.Contains(field.Validation, "regex:") {
		pattern := extractString(field.Validation, "regex:")
		if pattern != "" {
			str, ok := value.(string)
			if !ok {
				result.Errors = append(result.Errors, ValidationError{
					Field:   field.Code,
					Message: "Must be a text value for pattern validation",
					Value:   value,
				})
				return
			}
			
			regex, err := regexp.Compile(pattern)
			if err != nil {
				result.Errors = append(result.Errors, ValidationError{
					Field:   field.Code,
					Message: "Invalid validation pattern",
					Value:   value,
				})
				return
			}
			
			if !regex.MatchString(str) {
				result.Errors = append(result.Errors, ValidationError{
					Field:   field.Code,
					Message: "Does not match the required pattern",
					Value:   value,
				})
			}
		}
	}
}

// Helper functions

// isEmpty checks if a value is considered empty
func isEmpty(value interface{}) bool {
	if value == nil {
		return true
	}
	
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v) == ""
	case int, int64:
		return false // Numbers are never considered empty
	case float64:
		return false // Numbers are never considered empty
	case bool:
		return false // Booleans are never considered empty
	default:
		return false
	}
}

// extractNumber extracts a number from a validation string like "min:5"
func extractNumber(validation, prefix string) int {
	if idx := strings.Index(validation, prefix); idx != -1 {
		start := idx + len(prefix)
		end := start
		for end < len(validation) && (validation[end] >= '0' && validation[end] <= '9') {
			end++
		}
		if end > start {
			if num, err := strconv.Atoi(validation[start:end]); err == nil {
				return num
			}
		}
	}
	return 0
}

// extractString extracts a string from a validation string like "regex:^[a-z]+$"
func extractString(validation, prefix string) string {
	if idx := strings.Index(validation, prefix); idx != -1 {
		start := idx + len(prefix)
		// Find the end of the pattern (next rule or end of string)
		end := strings.Index(validation[start:], "|")
		if end == -1 {
			return validation[start:]
		}
		return validation[start : start+end]
	}
	return ""
}