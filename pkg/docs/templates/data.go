package templates

import (
	"fmt"
	"time"

	"rdb-cli/pkg/fields"
	"rdb-cli/pkg/parser"
)

// ResourceData contains all data needed for rendering resource documentation
type ResourceData struct {
	Resource    ResourceInfo       `json:"resource"`
	Fields      FieldsData         `json:"fields"`
	Commands    CommandsData       `json:"commands"`
	Examples    ExamplesData       `json:"examples"`
	Actions     []fields.ActionInfo `json:"actions"`
	Metadata    MetadataInfo       `json:"metadata"`
}

// ResourceInfo contains basic resource information
type ResourceInfo struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	FormCode    string `json:"form_code"`
	Description string `json:"description"`
}

// FieldsData contains categorized field information
type FieldsData struct {
	Required []fields.FieldInfo `json:"required"`
	Optional []fields.FieldInfo `json:"optional"`
	Total    int                `json:"total"`
}

// CommandsData contains command information
type CommandsData struct {
	Standard []CommandInfo `json:"standard"`
	Enhanced []CommandInfo `json:"enhanced"`
	Interactive []CommandInfo `json:"interactive"`
}

// CommandInfo represents a command with description
type CommandInfo struct {
	Command     string `json:"command"`
	Description string `json:"description"`
}

// ExamplesData contains example information
type ExamplesData struct {
	Create   []ExampleInfo `json:"create"`
	List     []ExampleInfo `json:"list"`
	CRUD     []ExampleInfo `json:"crud"`
	Fields   []ExampleInfo `json:"fields"`
	Actions  []ExampleInfo `json:"actions"`
}

// ExampleInfo represents a single example
type ExampleInfo struct {
	Command     string `json:"command"`
	Comment     string `json:"comment"`
	Category    string `json:"category"`
}

// MetadataInfo contains metadata about the documentation
type MetadataInfo struct {
	GeneratedAt   time.Time `json:"generated_at"`
	Generator     string    `json:"generator"`
	Version       string    `json:"version"`
	Format        string    `json:"format"`
}

// IndexData contains data for the index/overview page
type IndexData struct {
	Title       string            `json:"title"`
	Resources   []ResourceSummary `json:"resources"`
	Stats       StatsInfo         `json:"stats"`
	QuickStart  QuickStartInfo    `json:"quick_start"`
	Metadata    MetadataInfo      `json:"metadata"`
}

// ResourceSummary contains summary information for the index
type ResourceSummary struct {
	Name         string `json:"name"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	FieldCount   int    `json:"field_count"`
	ActionCount  int    `json:"action_count"`
	RequiredFields int  `json:"required_fields"`
}

// StatsInfo contains overall statistics
type StatsInfo struct {
	TotalResources int `json:"total_resources"`
	TotalFields    int `json:"total_fields"`
	TotalActions   int `json:"total_actions"`
}

// QuickStartInfo contains quick start information
type QuickStartInfo struct {
	HelpExamples      []ExampleInfo `json:"help_examples"`
	FieldExamples     []ExampleInfo `json:"field_examples"`
	InteractiveExamples []ExampleInfo `json:"interactive_examples"`
}

// BuildResourceData creates ResourceData from a form definition
func BuildResourceData(formDef *parser.FormDefinition, resourceName string, format string) *ResourceData {
	requiredFields, optionalFields := fields.CategorizeFields(formDef)
	actionInfos := fields.GetActionInfos(formDef)
	
	data := &ResourceData{
		Resource: ResourceInfo{
			Name:        resourceName,
			Title:       formDef.Form.Title,
			FormCode:    formDef.Form.Code,
			Description: fmt.Sprintf("This document describes all available fields and operations for %s resources.", formDef.Form.Title),
		},
		Fields: FieldsData{
			Required: requiredFields,
			Optional: optionalFields,
			Total:    len(requiredFields) + len(optionalFields),
		},
		Commands: buildCommandsData(resourceName),
		Examples: buildExamplesData(formDef, resourceName),
		Actions:  actionInfos,
		Metadata: MetadataInfo{
			GeneratedAt: time.Now(),
			Generator:   "rdb-cli docs generator",
			Version:     "1.0.0",
			Format:      format,
		},
	}
	
	return data
}

// buildCommandsData creates commands data
func buildCommandsData(resourceName string) CommandsData {
	return CommandsData{
		Standard: []CommandInfo{
			{fmt.Sprintf("rdb %s list", resourceName), "List all resources"},
			{fmt.Sprintf("rdb %s view <id>", resourceName), "View resource details"},
			{fmt.Sprintf("rdb %s create", resourceName), "Create new resource"},
			{fmt.Sprintf("rdb %s update <id>", resourceName), "Update resource"},
			{fmt.Sprintf("rdb %s delete <id>", resourceName), "Delete resource"},
			{fmt.Sprintf("rdb %s fields", resourceName), "Show field information"},
		},
		Enhanced: []CommandInfo{
			{fmt.Sprintf("rdb %s --help", resourceName), "Standard help"},
			{fmt.Sprintf("rdb %s --verbose --help", resourceName), "Show all fields"},
			{fmt.Sprintf("rdb %s --fields --help", resourceName), "Fields only"},
			{fmt.Sprintf("rdb %s --examples --help", resourceName), "Comprehensive examples"},
		},
		Interactive: []CommandInfo{
			{fmt.Sprintf("rdb %s create --interactive", resourceName), "Interactive creation"},
		},
	}
}

// buildExamplesData creates examples data
func buildExamplesData(formDef *parser.FormDefinition, resourceName string) ExamplesData {
	requiredFields := fields.GetRequiredFieldCodes(formDef.EditFields)
	
	// Build create examples with ALL required fields
	createExamples := []ExampleInfo{}
	if len(requiredFields) > 0 {
		command := fmt.Sprintf("rdb %s create", resourceName)
		// Add each required field with backslash continuation for readability
		for _, fieldCode := range requiredFields {
			field := formDef.EditFields[fieldCode]
			example := fields.GenerateExampleValue(fieldCode, field)
			if fieldCode == "hostname" {
				// Hostname needs quotes since it's a string
				command += fmt.Sprintf(" \\\n      --%s \"%s\"", fieldCode, example)
			} else {
				command += fmt.Sprintf(" \\\n      --%s %s", fieldCode, example)
			}
		}
		createExamples = append(createExamples, ExampleInfo{
			Command: command,
			Comment: "Basic creation with ALL required fields",
			Category: "create",
		})
	}
	
	createExamples = append(createExamples, ExampleInfo{
		Command: fmt.Sprintf("rdb %s create --interactive", resourceName),
		Comment: "Interactive creation with guided prompts",
		Category: "interactive",
	})
	
	return ExamplesData{
		Create: createExamples,
		List: []ExampleInfo{
			{fmt.Sprintf("rdb %s list", resourceName), fmt.Sprintf("List all %s", formDef.Form.Title), "list"},
			{fmt.Sprintf("rdb %s list --page 1 --limit 50", resourceName), "Advanced filtering options", "list"},
			{fmt.Sprintf("rdb %s list --output json", resourceName), "JSON output format", "list"},
		},
		CRUD: []ExampleInfo{
			{fmt.Sprintf("rdb %s view 123", resourceName), "View resource details", "read"},
			{fmt.Sprintf("rdb %s update 123 --field value", resourceName), "Update resource", "update"},
			{fmt.Sprintf("rdb %s delete 123", resourceName), "Delete resource", "delete"},
		},
		Fields: []ExampleInfo{
			{fmt.Sprintf("rdb %s fields", resourceName), "Show all fields with details", "fields"},
			{fmt.Sprintf("rdb %s fields --required", resourceName), "Show only required fields", "fields"},
			{fmt.Sprintf("rdb %s fields --format json", resourceName), "Export field information as JSON", "fields"},
		},
	}
}