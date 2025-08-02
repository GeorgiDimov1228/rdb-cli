package fields

import (
	"sort"
	"strings"

	"rdb-cli/pkg/parser"
)

// FieldInfo represents structured field information for documentation and help
type FieldInfo struct {
	Code       string
	Type       string
	Title      string
	Required   bool
	Validation string
}

// CategorizeFields separates fields into required and optional categories
func CategorizeFields(formDef *parser.FormDefinition) (required []FieldInfo, optional []FieldInfo) {
	fieldInfos := CollectFieldInfos(formDef)
	
	for _, field := range fieldInfos {
		if field.Required {
			required = append(required, field)
		} else {
			optional = append(optional, field)
		}
	}
	
	return required, optional
}

// CollectFieldInfos collects field information sorted alphabetically
func CollectFieldInfos(formDef *parser.FormDefinition) []FieldInfo {
	var fieldInfos []FieldInfo
	
	// Sort field codes alphabetically
	fieldCodes := make([]string, 0, len(formDef.EditFields))
	for code := range formDef.EditFields {
		fieldCodes = append(fieldCodes, code)
	}
	sort.Strings(fieldCodes)
	
	for _, code := range fieldCodes {
		field := formDef.EditFields[code]
		
		fieldInfo := FieldInfo{
			Code:       code,
			Type:       field.Type,
			Title:      field.Title,
			Required:   IsRequiredField(field),
			Validation: field.Validation,
		}
		
		fieldInfos = append(fieldInfos, fieldInfo)
	}
	
	return fieldInfos
}

// IsRequiredField determines if a field is required based on validation
func IsRequiredField(field parser.Field) bool {
	return field.Validation == "required" || strings.Contains(field.Validation, "required")
}

// FilterRequiredFields returns only required fields from a field map
func FilterRequiredFields(fields map[string]parser.Field) map[string]parser.Field {
	requiredFields := make(map[string]parser.Field)
	for code, field := range fields {
		if IsRequiredField(field) {
			requiredFields[code] = field
		}
	}
	return requiredFields
}

// GetFieldCodes returns sorted field codes from a field map
func GetFieldCodes(fields map[string]parser.Field) []string {
	codes := make([]string, 0, len(fields))
	for code := range fields {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	return codes
}

// GetRequiredFieldCodes returns sorted codes of required fields
func GetRequiredFieldCodes(fields map[string]parser.Field) []string {
	var codes []string
	for code, field := range fields {
		if IsRequiredField(field) {
			codes = append(codes, code)
		}
	}
	sort.Strings(codes)
	return codes
}

// CountFields returns the count of required and optional fields
func CountFields(formDef *parser.FormDefinition) (required int, optional int) {
	for _, field := range formDef.EditFields {
		if IsRequiredField(field) {
			required++
		} else {
			optional++
		}
	}
	return required, optional
}