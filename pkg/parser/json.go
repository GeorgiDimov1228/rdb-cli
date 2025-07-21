package parser

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
)

// LoadFormDefinition loads a form definition from a JSON file
func LoadFormDefinition(filePath string) (*FormDefinition, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	var formDef FormDefinition
	if err := json.Unmarshal(data, &formDef); err != nil {
		return nil, fmt.Errorf("failed to parse JSON from %s: %w", filePath, err)
	}

	return &formDef, nil
}

// LoadAllFormDefinitions loads all form definitions from a directory
func LoadAllFormDefinitions(formsDir string) (map[string]*FormDefinition, error) {
	forms := make(map[string]*FormDefinition)

	// Check if directory exists
	if _, err := os.Stat(formsDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("forms directory does not exist: %s", formsDir)
	}

	// Walk through all JSON files in the directory
	err := filepath.Walk(formsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories and non-JSON files
		if info.IsDir() || !strings.HasSuffix(info.Name(), ".json") {
			return nil
		}

		// Load the form definition
		formDef, err := LoadFormDefinition(path)
		if err != nil {
			return fmt.Errorf("failed to load form definition from %s: %w", path, err)
		}

		// Use the filename (without extension) as the key
		key := strings.TrimSuffix(info.Name(), ".json")
		forms[key] = formDef

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to load form definitions: %w", err)
	}

	// Apply inheritance for client forms (client_vms inherits from vms, etc.)
	forms = applyFormInheritance(forms)

	return forms, nil
}

// GetResourceName extracts the resource name from form definition
func (f *FormDefinition) GetResourceName() string {
	if f.Item.Code != "" {
		return f.Item.Code
	}
	return f.Form.Code
}

// GetResourceNamePlural extracts the plural resource name from form definition
func (f *FormDefinition) GetResourceNamePlural() string {
	return f.Form.Code
}

// GetAPIBase returns the base API URL for this resource
func (f *FormDefinition) GetAPIBase() string {
	return f.URLs.Base
}

// GetRequiredFields returns fields that are required for creation
func (f *FormDefinition) GetRequiredFields() []string {
	var required []string

	for _, field := range f.EditFields {
		if field.Validation == "required" {
			required = append(required, field.Code)
		}
	}

	return required
}

// GetFieldByCode returns a field by its code from edit fields
func (f *FormDefinition) GetFieldByCode(code string) (*Field, bool) {
	field, exists := f.EditFields[code]
	return &field, exists
}

// GetActions returns all available actions for this resource
func (f *FormDefinition) GetActions() map[string]Action {
	actions := make(map[string]Action)

	switch v := f.Actions.(type) {
	case map[string]interface{}:
		// Convert map[string]interface{} to map[string]Action
		for key, value := range v {
			if actionData, ok := value.(map[string]interface{}); ok {
				var action Action
				// Simple conversion - you might want to use proper JSON unmarshaling
				if code, ok := actionData["code"].(string); ok {
					action.Code = code
				}
				if title, ok := actionData["title"].(string); ok {
					action.Title = title
				}
				if titleBg, ok := actionData["title_bg"].(string); ok {
					action.TitleBg = titleBg
				}
				if actionType, ok := actionData["type"].(string); ok {
					action.Type = actionType
				}
				if apiFunction, ok := actionData["api_function"].(string); ok {
					action.APIFunction = apiFunction
				}
				if confirmString, ok := actionData["confirm_string"].(string); ok {
					action.ConfirmString = confirmString
				}
				actions[key] = action
			}
		}
	case []interface{}:
		// Empty array case - just return empty map
		return actions
	}

	return actions
}

// IsValidField checks if a field code is valid for this form
func (f *FormDefinition) IsValidField(code string) bool {
	_, exists := f.EditFields[code]
	return exists
}

// applyFormInheritance applies inheritance for client forms
// client_vms inherits from vms, client_databases inherits from databases, etc.
func applyFormInheritance(forms map[string]*FormDefinition) map[string]*FormDefinition {
	// Define inheritance mappings
	inheritanceMap := map[string]string{
		"client_vms":           "vms",
		"client_databases":     "databases",
		"client_lxcs":          "lxcs",
		"client_nets":          "nets",
		"client_kube_clusters": "kube_clusters",
		"client_kube_nodes":    "kube_nodes",
		"client_ceph_pools":    "ceph_pools",
		"client_nfs_storages":  "nfs_storages",
		"client_lbs":           "lbs",
		"client_lb_targets":    "lb_targets",
		"client_vm_templates":  "vm_templates",
		"external_vms":         "vms",
	}

	// Apply inheritance
	for clientForm, parentForm := range inheritanceMap {
		if client, exists := forms[clientForm]; exists {
			if parent, parentExists := forms[parentForm]; parentExists {
				// Merge parent form into client form
				inherited := mergeFormDefinitions(parent, client)
				forms[clientForm] = inherited
			}
		}
	}

	return forms
}

// mergeFormDefinitions merges parent form definition into child form definition
// Similar to PHP's array_replace_recursive followed by removeNulls
func mergeFormDefinitions(parent, child *FormDefinition) *FormDefinition {
	// Create a deep copy of parent as base
	result := &FormDefinition{
		Form:         parent.Form,
		Item:         parent.Item,
		Templates:    parent.Templates,
		URLs:         parent.URLs,
		Model:        parent.Model,
		FilterFields: make(map[string]Field),
		ListFields:   make(map[string]Field),
		EditFields:   make(map[string]Field),
		ViewFields:   make(map[string]Field),
		Actions:      parent.Actions,
		QuickFields:  make(map[string]QuickField),
		FormPage:     parent.FormPage,
		FormLimit:    parent.FormLimit,
	}

	// Copy parent fields
	for k, v := range parent.FilterFields {
		result.FilterFields[k] = v
	}
	for k, v := range parent.ListFields {
		result.ListFields[k] = v
	}
	for k, v := range parent.EditFields {
		result.EditFields[k] = v
	}
	for k, v := range parent.ViewFields {
		result.ViewFields[k] = v
	}
	for k, v := range parent.QuickFields {
		result.QuickFields[k] = v
	}

	// Override with child values (non-null only)
	if child.Form.Code != "" {
		result.Form = child.Form
	}
	if child.Item.Code != "" {
		result.Item = child.Item
	}
	if child.Templates.Form != "" {
		result.Templates = child.Templates
	}
	if child.URLs.Base != "" {
		result.URLs = child.URLs
	}
	if child.Model.ModelName != "" {
		result.Model = child.Model
	}

	// Merge field maps using proper PHP array_replace_recursive behavior
	// Only override parent fields if child field is not null/empty, otherwise remove field
	for k, v := range child.FilterFields {
		if !isFieldNull(v) {
			result.FilterFields[k] = v
		} else {
			// If child field is null, remove from result (PHP removeNulls behavior)
			delete(result.FilterFields, k)
		}
	}
	for k, v := range child.ListFields {
		if !isFieldNull(v) {
			result.ListFields[k] = v
		} else {
			// If child field is null, remove from result (PHP removeNulls behavior)
			delete(result.ListFields, k)
		}
	}
	for k, v := range child.EditFields {
		if !isFieldNull(v) {
			// If child field is not null, merge it with parent field
			if parentField, exists := result.EditFields[k]; exists {
				// Merge parent field with child field (child overrides parent)
				mergedField := parentField
				if v.Code != "" {
					mergedField.Code = v.Code
				}
				if v.Title != "" {
					mergedField.Title = v.Title
				}
				if v.TitleBg != "" {
					mergedField.TitleBg = v.TitleBg
				}
				if v.Type != "" {
					mergedField.Type = v.Type
				}
				if v.Validation != "" {
					mergedField.Validation = v.Validation
				}
				if v.CreateOnly != 0 {
					mergedField.CreateOnly = v.CreateOnly
				}
				if v.DefaultValue != nil {
					mergedField.DefaultValue = v.DefaultValue
				}
				// Add other field properties as needed
				result.EditFields[k] = mergedField
			} else {
				// Field doesn't exist in parent, just add the child field
				result.EditFields[k] = v
			}
		} else {
			// If child field is null, remove from result (PHP removeNulls behavior)
			delete(result.EditFields, k)
		}
	}
	for k, v := range child.ViewFields {
		if !isFieldNull(v) {
			result.ViewFields[k] = v
		} else {
			// If child field is null, remove from result (PHP removeNulls behavior)
			delete(result.ViewFields, k)
		}
	}
	for k, v := range child.QuickFields {
		if !isQuickFieldNull(v) {
			result.QuickFields[k] = v
		} else {
			// If child field is null, remove from result (PHP removeNulls behavior)
			delete(result.QuickFields, k)
		}
	}

	// Merge actions properly instead of replacing
	if child.Actions != nil {
		// Convert to map for processing
		childActionsMap, ok := child.Actions.(map[string]interface{})
		if ok {
			// Start with parent actions
			if result.Actions == nil {
				result.Actions = make(map[string]interface{})
			}
			resultActionsMap, ok := result.Actions.(map[string]interface{})
			if !ok {
				resultActionsMap = make(map[string]interface{})
			}

			// Merge child actions (including nulls)
			for k, v := range childActionsMap {
				resultActionsMap[k] = v
			}

			// Remove null actions
			for k, v := range resultActionsMap {
				if v == nil {
					delete(resultActionsMap, k)
				}
			}

			result.Actions = resultActionsMap
		} else {
			// Fallback to old behavior if not a map
			result.Actions = child.Actions
		}
	}
	if child.FormPage != 0 {
		result.FormPage = child.FormPage
	}
	if child.FormLimit != 0 {
		result.FormLimit = child.FormLimit
	}

	return result
}

// isFieldNull checks if a field is considered null (empty/default values)
func isFieldNull(field Field) bool {
	// If field has any non-zero values, it's not null
	if field.Code != "" || field.Title != "" || field.Type != "" || field.Validation != "" ||
		field.CreateOnly != 0 || field.DefaultValue != nil {
		return false
	}
	return true
}

// isQuickFieldNull checks if a quick field is considered null (empty/default values)
func isQuickFieldNull(field QuickField) bool {
	return field.Code == "" && field.DefaultValue == nil
}
