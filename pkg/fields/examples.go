package fields

import (
	"strings"

	"rdb-cli/pkg/parser"
)

// GenerateExampleValue creates contextual example values based on field code and type
func GenerateExampleValue(code string, field parser.Field) string {
	switch field.Type {
	case "text", "textarea":
		return GenerateTextExample(code, field)
	case "email":
		return "user@example.com"
	case "url":
		return "https://example.com"
	case "number":
		return GenerateNumberExample(code, field)
	case "select", "dependentselect":
		return GenerateSelectExample(code, field)
	case "checkbox":
		return "" // Checkbox fields don't need values in CLI examples
	case "date":
		return "2024-01-01"
	case "time":
		return "10:30"
	case "datetime":
		return "2024-01-01T10:30:00"
	default:
		return "example"
	}
}

// GenerateDocumentationValue creates example values for documentation (with brackets)
func GenerateDocumentationValue(code string, field parser.Field) string {
	value := GenerateExampleValue(code, field)
	if value == "" {
		return "" // For checkbox fields
	}
	return "<" + value + ">"
}

// GenerateTextExample creates contextual text examples based on field names
func GenerateTextExample(code string, field parser.Field) string {
	switch {
	case strings.Contains(code, "hostname"):
		return "server-01"
	case strings.Contains(code, "username"):
		return "username"
	case strings.Contains(code, "password"):
		return "secure123"
	case strings.Contains(code, "description"):
		return "Brief description"
	case strings.Contains(code, "title"):
		return "Sample Title"
	case strings.Contains(code, "ip"):
		return "192.168.1.100"
	case strings.Contains(code, "name"): // Keep this after more specific patterns
		return "John Doe"
	case strings.Contains(code, "user"):
		return "username"
	case strings.Contains(code, "tag"):
		return "production"
	case strings.Contains(code, "label"):
		return "primary"
	case strings.Contains(code, "comment"):
		return "Additional notes"
	case strings.Contains(code, "note"):
		return "Important note"
	default:
		return "example"
	}
}

// GenerateNumberExample creates contextual number examples
func GenerateNumberExample(code string, field parser.Field) string {
	switch {
	case strings.Contains(code, "port"):
		return "8080"
	case strings.Contains(code, "storage"):
		return "100"
	case strings.Contains(code, "disk"):
		return "100"
	case strings.Contains(code, "ram") || strings.Contains(code, "memory"):
		return "8192"
	case strings.Contains(code, "cpu"):
		return "4"
	case strings.Contains(code, "count") || strings.Contains(code, "limit"):
		return "10"
	case strings.Contains(code, "price") || strings.Contains(code, "cost"):
		return "99.99"
	case strings.Contains(code, "age"): // Keep after storage to avoid conflict
		return "25"
	case strings.Contains(code, "timeout"):
		return "30"
	case strings.Contains(code, "retry"):
		return "3"
	case strings.Contains(code, "weight"):
		return "100"
	case strings.Contains(code, "priority"):
		return "5"
	default:
		return "100"
	}
}

// GenerateSelectExample creates select field examples
func GenerateSelectExample(code string, field parser.Field) string {
	switch {
	case strings.Contains(code, "status"):
		return "active"
	case strings.Contains(code, "role"):
		return "admin"
	case strings.Contains(code, "type"):
		return "standard"
	case strings.Contains(code, "category"):
		return "general"
	case strings.Contains(code, "product_id"):
		return "1"
	case strings.Contains(code, "ssh_key_id"):
		return "1"
	case strings.Contains(code, "vm_image_id"):
		return "1"
	case strings.Contains(code, "dc_id"):
		return "1"
	case strings.Contains(code, "net0_id"):
		return "1"
	case strings.Contains(code, "vm_group_id"):
		return "1"
	case strings.Contains(code, "cloud_provider_id"):
		return "1"
	case strings.Contains(code, "queue_slot_id"):
		return "1"
	case strings.Contains(code, "_id"):
		return "1"
	case strings.Contains(code, "state"):
		return "enabled"
	case strings.Contains(code, "mode"):
		return "auto"
	case strings.Contains(code, "level"):
		return "high"
	default:
		return "1"
	}
}

// GetSmartFieldSelection returns a limited set of the most important fields for examples
func GetSmartFieldSelection(fields map[string]parser.Field, maxFields int) []string {
	requiredFields := GetRequiredFieldCodes(fields)
	
	// If we have few enough required fields, return them all
	if len(requiredFields) <= maxFields {
		return requiredFields
	}
	
	// Otherwise, prioritize the most important fields
	priorityFields := []string{}
	commonImportantFields := []string{"hostname", "name", "title", "product_id", "type", "status"}
	
	// Add priority fields that exist and are required
	for _, priority := range commonImportantFields {
		for _, required := range requiredFields {
			if (required == priority || strings.Contains(required, priority)) && len(priorityFields) < maxFields {
				// Check if already added to avoid duplicates
				found := false
				for _, existing := range priorityFields {
					if existing == required {
						found = true
						break
					}
				}
				if !found {
					priorityFields = append(priorityFields, required)
				}
				break
			}
		}
	}
	
	// Fill remaining slots with other required fields
	for _, required := range requiredFields {
		if len(priorityFields) >= maxFields {
			break
		}
		// Check if this field is already included
		found := false
		for _, existing := range priorityFields {
			if existing == required {
				found = true
				break
			}
		}
		if !found {
			priorityFields = append(priorityFields, required)
		}
	}
	
	return priorityFields
}