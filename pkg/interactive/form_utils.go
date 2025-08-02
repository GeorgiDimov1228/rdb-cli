package interactive

import (
	"fmt"
	"sort"
	"strings"

	"rdb-cli/pkg/parser"
)

// askYesNo prompts for a yes/no question
func (p *Prompter) askYesNo(question string) bool {
	for {
		fmt.Printf("%s [y/N]: ", question)
		input, err := p.reader.ReadString('\n')
		if err != nil {
			return false
		}

		input = strings.TrimSpace(strings.ToLower(input))

		switch input {
		case "", "n", "no":
			return false
		case "y", "yes":
			return true
		default:
			fmt.Println("Please enter 'y' for yes or 'n' for no.")
		}
	}
}

// GetRequiredFields returns sorted list of required fields with dependency-aware ordering (exported for testing)
func (p *Prompter) GetRequiredFields(formDef *parser.FormDefinition) []parser.Field {
	return p.getRequiredFields(formDef)
}

// getRequiredFields returns sorted list of required fields with dependency-aware ordering
func (p *Prompter) getRequiredFields(formDef *parser.FormDefinition) []parser.Field {
	var fields []parser.Field

	for _, field := range formDef.EditFields {
		if field.Validation == "required" || strings.Contains(field.Validation, "required") {
			fields = append(fields, field)
		}
	}

	// Sort fields respecting dependencies, then alphabetically
	return p.sortFieldsByDependencies(fields, formDef)
}

// getOptionalFields returns sorted list of optional fields
func (p *Prompter) getOptionalFields(formDef *parser.FormDefinition) []parser.Field {
	var fields []parser.Field

	for _, field := range formDef.EditFields {
		if field.Validation != "required" && !strings.Contains(field.Validation, "required") {
			fields = append(fields, field)
		}
	}

	// Sort alphabetically by code for consistent experience
	sort.Slice(fields, func(i, j int) bool {
		return fields[i].Code < fields[j].Code
	})

	return fields
}

// sortFieldsByDependencies sorts fields respecting parent-child dependencies
func (p *Prompter) sortFieldsByDependencies(fields []parser.Field, formDef *parser.FormDefinition) []parser.Field {
	// Create a map for quick field lookup
	fieldMap := make(map[string]parser.Field)
	for _, field := range fields {
		fieldMap[field.Code] = field
	}
	
	// Build dependency map: child -> immediate parent
	dependencies := make(map[string]string)
	
	// Scan all fields to build proper dependency chain
	for _, field := range formDef.EditFields {
		// Only consider fields that are in our required fields list
		if _, exists := fieldMap[field.Code]; !exists {
			continue
		}
		
		// If this field is a dependentselect, find its immediate parent
		if field.Type == "dependentselect" {
			// Find the field that declares this field as a dependent
			for _, parentField := range formDef.EditFields {
				// Check if parentField declares this field as dependent
				if parentField.DependentCode == field.Code {
					// This field depends on parentField
					if _, parentExists := fieldMap[parentField.Code]; parentExists {
						dependencies[field.Code] = parentField.Code
						break
					}
				} else if parentField.DependentCode2 == field.Code {
					// Check if there's a more immediate parent via DependentCode
					immediateParent := parentField.DependentCode
					if immediateParent != "" {
						// Check if the immediate parent is in our fields list
						if _, immediateExists := fieldMap[immediateParent]; immediateExists {
							dependencies[field.Code] = immediateParent
							break
						}
					}
					// Fallback to the parent field itself
					if _, parentExists := fieldMap[parentField.Code]; parentExists {
						dependencies[field.Code] = parentField.Code
						break
					}
				}
			}
		}
	}
	
	// Topological sort to respect dependencies
	var result []parser.Field
	visited := make(map[string]bool)
	visiting := make(map[string]bool)
	
	var visit func(string) bool
	visit = func(fieldCode string) bool {
		if visiting[fieldCode] {
			// Circular dependency - skip this dependency
			return false
		}
		if visited[fieldCode] {
			return true
		}
		
		field, exists := fieldMap[fieldCode]
		if !exists {
			return true
		}
		
		visiting[fieldCode] = true
		
		// Visit parent first if it exists and is in our field list
		if parentCode, hasParent := dependencies[fieldCode]; hasParent {
			if _, parentInList := fieldMap[parentCode]; parentInList {
				if !visit(parentCode) {
					// Circular dependency detected, ignore this dependency
					delete(dependencies, fieldCode)
				}
			}
		}
		
		visiting[fieldCode] = false
		visited[fieldCode] = true
		result = append(result, field)
		return true
	}
	
	// Visit all fields
	for _, field := range fields {
		visit(field.Code)
	}
	
	// If result length doesn't match input (shouldn't happen), fall back to alphabetical
	if len(result) != len(fields) {
		sort.Slice(fields, func(i, j int) bool {
			return fields[i].Code < fields[j].Code
		})
		return fields
	}
	
	return result
}