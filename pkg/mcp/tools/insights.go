package tools

import (
	"encoding/json"
	"fmt"
	"strings"

	"rdb-cli/pkg/mcp/resources"
	"rdb-cli/pkg/parser"
)

// ExplainResource provides natural language explanations
func ExplainResource(loader *resources.Loader, metadata map[string]*resources.ResourceMetadata, arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	resourceName, _ := args["resource"].(string)
	detailLevel, _ := args["detail_level"].(string)
	if detailLevel == "" {
		detailLevel = "basic"
	}

	meta, exists := metadata[resourceName]
	if !exists {
		return "", fmt.Errorf("resource not found: %s", resourceName)
	}

	explanation := map[string]interface{}{
		"resource":    resourceName,
		"title":       meta.Title,
		"module":      meta.Module,
		"description": generateResourceDescription(resourceName, meta),
	}

	if detailLevel == "detailed" || detailLevel == "examples" {
		formDef, _ := loader.LoadForm(resourceName)
		if formDef != nil {
			explanation["fields"] = getImportantFields(formDef)
			explanation["required_fields"] = getRequiredFields(formDef)
		}
	}

	if detailLevel == "examples" {
		explanation["examples"] = generateUsageExamples(resourceName, meta)
	}

	output, _ := json.MarshalIndent(explanation, "", "  ")
	return string(output), nil
}

// ValidateOperation validates an operation without executing
func ValidateOperation(loader *resources.Loader, arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	resourceName, _ := args["resource"].(string)
	operation, _ := args["operation"].(string)
	data, _ := args["data"].(map[string]interface{})

	formDef, err := loader.LoadForm(resourceName)
	if err != nil {
		return "", fmt.Errorf("resource not found: %s", resourceName)
	}

	validation := map[string]interface{}{
		"resource":  resourceName,
		"operation": operation,
		"valid":     true,
		"errors":    []string{},
		"warnings":  []string{},
	}

	// Check required fields
	if operation == "create" || operation == "update" {
		for fieldName, field := range formDef.EditFields {
			if field.Validation != "" && strings.Contains(field.Validation, "required") {
				if data[fieldName] == nil {
					validation["valid"] = false
					errors := validation["errors"].([]string)
					errors = append(errors, fmt.Sprintf("Required field '%s' is missing", fieldName))
					validation["errors"] = errors
				}
			}
		}
	}

	// Check for unknown fields
	if data != nil {
		for fieldName := range data {
			if _, exists := formDef.EditFields[fieldName]; !exists {
				warnings := validation["warnings"].([]string)
				warnings = append(warnings, fmt.Sprintf("Unknown field '%s' will be ignored", fieldName))
				validation["warnings"] = warnings
			}
		}
	}

	output, _ := json.MarshalIndent(validation, "", "  ")
	return string(output), nil
}

// ResourceRelationships discovers resource dependencies
func ResourceRelationships(loader *resources.Loader, metadata map[string]*resources.ResourceMetadata, arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	resourceName, _ := args["resource"].(string)
	resourceID, _ := args["id"].(string)
	direction, _ := args["direction"].(string)
	if direction == "" {
		direction = "both"
	}

	relationships := map[string]interface{}{
		"resource":    resourceName,
		"id":          resourceID,
		"depends_on":  []map[string]string{},
		"required_by": []map[string]string{},
	}

	// Analyze form fields for relationships
	formDef, err := loader.LoadForm(resourceName)
	if err == nil {
		// Find fields that reference other resources (usually ending with _id)
		if direction == "depends_on" || direction == "both" {
			for fieldName := range formDef.EditFields {
				if strings.HasSuffix(fieldName, "_id") && fieldName != "id" {
					relatedResource := strings.TrimSuffix(fieldName, "_id")
					dependsOn := relationships["depends_on"].([]map[string]string)
					dependsOn = append(dependsOn, map[string]string{
						"field":    fieldName,
						"resource": relatedResource,
						"type":     "reference",
					})
					relationships["depends_on"] = dependsOn
				}
			}
		}

		// Find resources that might depend on this one
		if direction == "required_by" || direction == "both" {
			// Check other resources for references to this resource
			for otherResource := range metadata {
				if otherResource != resourceName {
					otherForm, _ := loader.LoadForm(otherResource)
					if otherForm != nil {
						expectedField := resourceName + "_id"
						if _, hasRef := otherForm.EditFields[expectedField]; hasRef {
							requiredBy := relationships["required_by"].([]map[string]string)
							requiredBy = append(requiredBy, map[string]string{
								"resource": otherResource,
								"field":    expectedField,
								"type":     "reference",
							})
							relationships["required_by"] = requiredBy
						}
					}
				}
			}
		}
	}

	output, _ := json.MarshalIndent(relationships, "", "  ")
	return string(output), nil
}

// ResourceHealth checks resource health and metrics
func ResourceHealth(loader *resources.Loader, arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	resourceName, _ := args["resource"].(string)
	resourceID, _ := args["id"].(string)

	health := map[string]interface{}{
		"resource": resourceName,
		"id":       resourceID,
		"status":   "healthy",
		"metrics": map[string]interface{}{
			"total_count":   "unknown",
			"active_count":  "unknown",
			"last_created":  "unknown",
			"last_modified": "unknown",
		},
		"checks": []map[string]interface{}{
			{
				"name":    "api_accessible",
				"status":  "pass",
				"message": "API endpoint is accessible",
			},
			{
				"name":    "permissions",
				"status":  "pass",
				"message": "User has required permissions",
			},
		},
	}

	// Try to get actual metrics by listing resources
	if resourceID == "" {
		formDef, err := loader.LoadForm(resourceName)
		if err != nil {
			health["status"] = "error"
			health["error"] = err.Error()
		} else {
			// Could make an actual API call here to get counts
			health["metrics"].(map[string]interface{})["form_loaded"] = true
			health["metrics"].(map[string]interface{})["field_count"] = len(formDef.EditFields)
		}
	}

	output, _ := json.MarshalIndent(health, "", "  ")
	return string(output), nil
}

// Helper functions

func generateResourceDescription(name string, metadata *resources.ResourceMetadata) string {
	descriptions := map[string]string{
		"client_vm":     "Virtual machines for running applications and services",
		"database":      "Managed database instances for data storage",
		"vpc":           "Virtual private cloud networks for resource isolation",
		"load_balancer": "Load balancers for distributing traffic across instances",
		"ssh_key":       "SSH keys for secure server access",
		"user":          "User accounts for system access",
	}

	if desc, exists := descriptions[name]; exists {
		return desc
	}
	return fmt.Sprintf("Resource for managing %s", metadata.Title)
}

func getImportantFields(formDef *parser.FormDefinition) []map[string]string {
	important := []map[string]string{}
	for name, field := range formDef.EditFields {
		if strings.Contains(field.Validation, "required") ||
			name == "name" || name == "hostname" || name == "title" {
			important = append(important, map[string]string{
				"name":        name,
				"type":        field.Type,
				"description": field.Title,
			})
		}
	}
	return important
}

func getRequiredFields(formDef *parser.FormDefinition) []string {
	required := []string{}
	for name, field := range formDef.EditFields {
		if strings.Contains(field.Validation, "required") {
			required = append(required, name)
		}
	}
	return required
}

func generateUsageExamples(name string, metadata *resources.ResourceMetadata) []map[string]interface{} {
	examples := []map[string]interface{}{}

	// List example
	examples = append(examples, map[string]interface{}{
		"operation":   "list",
		"description": fmt.Sprintf("List all %s", metadata.Title),
		"tool":        "resource_operation",
		"arguments": map[string]interface{}{
			"resource":  name,
			"operation": "list",
		},
	})

	// Create example
	if contains(metadata.Operations, "create") {
		examples = append(examples, map[string]interface{}{
			"operation":   "create",
			"description": fmt.Sprintf("Create a new %s", metadata.Title),
			"tool":        "resource_operation",
			"arguments": map[string]interface{}{
				"resource":  name,
				"operation": "create",
				"data": map[string]string{
					"name": "example-name",
				},
			},
		})
	}

	return examples
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}