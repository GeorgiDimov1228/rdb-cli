package fields

import (
	"strings"
)

// ValidationInfo represents parsed validation information
type ValidationInfo struct {
	IsRequired    bool
	MinLength     int
	MaxLength     int
	Pattern       string
	Description   string
	HumanReadable string
}

// ParseValidation parses a validation string into structured information
func ParseValidation(validation string) ValidationInfo {
	if validation == "" {
		return ValidationInfo{
			Description:   "none",
			HumanReadable: "No validation constraints",
		}
	}
	
	info := ValidationInfo{}
	
	// Check for required
	if validation == "required" || strings.Contains(validation, "required") {
		info.IsRequired = true
	}
	
	// Parse complex validation rules
	rules := strings.Split(validation, "|")
	var descriptions []string
	
	for _, rule := range rules {
		rule = strings.TrimSpace(rule)
		
		switch {
		case rule == "required":
			descriptions = append(descriptions, "Required field")
		case strings.HasPrefix(rule, "min:"):
			minVal := strings.TrimPrefix(rule, "min:")
			descriptions = append(descriptions, "Minimum value: "+minVal)
		case strings.HasPrefix(rule, "max:"):
			maxVal := strings.TrimPrefix(rule, "max:")
			descriptions = append(descriptions, "Maximum value: "+maxVal)
		case strings.HasPrefix(rule, "between:"):
			range_ := strings.TrimPrefix(rule, "between:")
			descriptions = append(descriptions, "Value range: "+range_)
		case rule == "email":
			descriptions = append(descriptions, "Must be a valid email address")
		case rule == "url":
			descriptions = append(descriptions, "Must be a valid URL")
		case rule == "numeric":
			descriptions = append(descriptions, "Must be a number")
		case rule == "integer":
			descriptions = append(descriptions, "Must be an integer")
		case rule == "alpha":
			descriptions = append(descriptions, "Only alphabetic characters allowed")
		case rule == "alpha_num":
			descriptions = append(descriptions, "Only alphanumeric characters allowed")
		case rule == "alpha_dash":
			descriptions = append(descriptions, "Only letters, numbers, dashes and underscores allowed")
		case strings.HasPrefix(rule, "regex:"):
			pattern := strings.TrimPrefix(rule, "regex:")
			descriptions = append(descriptions, "Must match pattern: "+pattern)
		case strings.HasPrefix(rule, "in:"):
			values := strings.TrimPrefix(rule, "in:")
			descriptions = append(descriptions, "Allowed values: "+values)
		case strings.HasPrefix(rule, "not_in:"):
			values := strings.TrimPrefix(rule, "not_in:")
			descriptions = append(descriptions, "Forbidden values: "+values)
		case rule == "confirmed":
			descriptions = append(descriptions, "Must be confirmed (password confirmation)")
		case rule == "unique":
			descriptions = append(descriptions, "Must be unique")
		case strings.HasPrefix(rule, "size:"):
			size := strings.TrimPrefix(rule, "size:")
			descriptions = append(descriptions, "Must be exactly "+size+" characters/items")
		default:
			// If we can't parse it, include the raw rule
			if rule != "" {
				descriptions = append(descriptions, rule)
			}
		}
	}
	
	if len(descriptions) == 0 {
		info.HumanReadable = "No validation constraints"
	} else {
		info.HumanReadable = strings.Join(descriptions, "; ")
	}
	
	info.Description = validation
	return info
}

// GetHumanReadableValidation returns a human-readable validation description
func GetHumanReadableValidation(validation string) string {
	return ParseValidation(validation).HumanReadable
}

// IsValidationRequired checks if a validation string indicates a required field
func IsValidationRequired(validation string) bool {
	return ParseValidation(validation).IsRequired
}

// GetValidationSeverity returns the severity level of validation
func GetValidationSeverity(validation string) string {
	info := ParseValidation(validation)
	
	if info.IsRequired {
		return "required"
	}
	
	if strings.Contains(validation, "unique") || strings.Contains(validation, "email") {
		return "important"
	}
	
	if validation == "" {
		return "none"
	}
	
	return "optional"
}

// FormatValidationForDisplay formats validation for display in tables
func FormatValidationForDisplay(validation string, maxLength int) string {
	human := GetHumanReadableValidation(validation)
	
	if len(human) <= maxLength {
		return human
	}
	
	// Truncate and add ellipsis
	return human[:maxLength-3] + "..."
}

// GetValidationIcon returns an icon/symbol for validation type
func GetValidationIcon(validation string) string {
	severity := GetValidationSeverity(validation)
	
	switch severity {
	case "required":
		return "🔴" // Red circle for required
	case "important":
		return "🟡" // Yellow circle for important
	case "optional":
		return "⚪" // White circle for optional
	case "none":
		return "⭕" // Empty circle for no validation
	default:
		return "🔵" // Blue circle for other
	}
}