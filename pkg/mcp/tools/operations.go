package tools

import (
	"encoding/json"
	"fmt"

	"rdb-cli/pkg/mcp/executor"
	"rdb-cli/pkg/mcp/resources"
	"rdb-cli/pkg/parser"
)

// ResourceOperation performs CRUD operations with lazy loading
func ResourceOperation(loader *resources.Loader, exec *executor.Executor, arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	resourceName, _ := args["resource"].(string)
	operation, _ := args["operation"].(string)

	// Load form definition only when needed
	formDef, err := loader.LoadForm(resourceName)
	if err != nil {
		return "", err
	}

	// Execute the operation
	switch operation {
	case "list":
		filters, _ := args["filters"].(map[string]interface{})
		return exec.List(formDef, filters)
	case "create":
		data, _ := args["data"].(map[string]interface{})
		return exec.Create(formDef, data)
	case "view":
		id, _ := args["id"].(string)
		return exec.View(formDef, map[string]interface{}{"id": id})
	case "update":
		id, _ := args["id"].(string)
		data, _ := args["data"].(map[string]interface{})
		data["id"] = id
		return exec.Update(formDef, data)
	case "delete":
		id, _ := args["id"].(string)
		return exec.Delete(formDef, map[string]interface{}{"id": id})
	default:
		return "", fmt.Errorf("unknown operation: %s", operation)
	}
}

// BatchOperation performs multiple operations
func BatchOperation(loader *resources.Loader, exec *executor.Executor, arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	operations, ok := args["operations"].([]interface{})
	if !ok {
		return "", fmt.Errorf("operations array required")
	}

	results := []map[string]interface{}{}

	for i, op := range operations {
		opMap, ok := op.(map[string]interface{})
		if !ok {
			results = append(results, map[string]interface{}{
				"index": i,
				"error": "Invalid operation format",
			})
			continue
		}

		result, err := ResourceOperation(loader, exec, opMap)
		if err != nil {
			results = append(results, map[string]interface{}{
				"index": i,
				"error": err.Error(),
			})
		} else {
			results = append(results, map[string]interface{}{
				"index":  i,
				"result": result,
			})
		}
	}

	output, _ := json.MarshalIndent(results, "", "  ")
	return string(output), nil
}

// GetResourceSchema returns schema without loading full form definition
func GetResourceSchema(loader *resources.Loader, arguments interface{}) (string, error) {
	args, _ := arguments.(map[string]interface{})
	resourceName, _ := args["resource"].(string)
	operation, _ := args["operation"].(string)

	// Load form definition
	formDef, err := loader.LoadForm(resourceName)
	if err != nil {
		return "", fmt.Errorf("resource not found: %s", resourceName)
	}

	schema := map[string]interface{}{
		"resource":  resourceName,
		"title":     formDef.Form.Title,
		"operation": operation,
	}

	// Return relevant fields based on operation
	switch operation {
	case "create", "update":
		schema["fields"] = extractFieldSchema(formDef.EditFields)
	case "view":
		schema["fields"] = extractFieldSchema(formDef.ViewFields)
	case "list":
		schema["filters"] = extractFieldSchema(formDef.FilterFields)
	default:
		schema["fields"] = extractFieldSchema(formDef.EditFields)
	}

	output, _ := json.MarshalIndent(schema, "", "  ")
	return string(output), nil
}

func extractFieldSchema(fields map[string]parser.Field) []map[string]interface{} {
	result := []map[string]interface{}{}
	for name, field := range fields {
		result = append(result, map[string]interface{}{
			"name":       name,
			"title":      field.Title,
			"type":       field.Type,
			"validation": field.Validation,
		})
	}
	return result
}