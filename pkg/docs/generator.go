package docs

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

// Generator handles documentation generation
type Generator struct {
	Module *rdb.Module
}

// NewGenerator creates a new documentation generator
func NewGenerator(module *rdb.Module) *Generator {
	return &Generator{
		Module: module,
	}
}

// GenerateOptions configures documentation generation
type GenerateOptions struct {
	OutputDir    string
	Format       string // markdown, html
	Resource     string // specific resource or empty for all
	IncludeExamples bool
	IncludeActions  bool
}

// GenerateAll generates documentation for all resources
func (g *Generator) GenerateAll(opts GenerateOptions) error {
	if opts.OutputDir == "" {
		opts.OutputDir = "./docs"
	}
	
	// Create output directory
	if err := os.MkdirAll(opts.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}
	
	// Load form definitions
	if err := g.Module.LoadFormDefinitions(); err != nil {
		return fmt.Errorf("failed to load form definitions: %w", err)
	}
	
	// Generate documentation based on resource filter
	if opts.Resource != "" {
		return g.generateSingleResource(opts)
	}
	
	return g.generateAllResources(opts)
}

// generateAllResources generates documentation for all resources
func (g *Generator) generateAllResources(opts GenerateOptions) error {
	// Get all resource names
	resourceNames := g.Module.GetResourceNames()
	if len(resourceNames) == 0 {
		return fmt.Errorf("no resources found")
	}
	
	// Generate index file
	if err := g.generateIndex(opts, resourceNames); err != nil {
		return fmt.Errorf("failed to generate index: %w", err)
	}
	
	// Generate individual resource documentation
	for _, resourceName := range resourceNames {
		if err := g.generateResourceDoc(opts, resourceName); err != nil {
			fmt.Printf("Warning: Failed to generate docs for %s: %v\n", resourceName, err)
			continue
		}
	}
	
	fmt.Printf("Generated documentation for %d resources in %s\n", len(resourceNames), opts.OutputDir)
	return nil
}

// generateSingleResource generates documentation for a specific resource
func (g *Generator) generateSingleResource(opts GenerateOptions) error {
	return g.generateResourceDoc(opts, opts.Resource)
}

// generateIndex generates an index file with all resources
func (g *Generator) generateIndex(opts GenerateOptions, resourceNames []string) error {
	var content strings.Builder
	
	// Header
	content.WriteString("# RDB CLI Documentation\n\n")
	content.WriteString(fmt.Sprintf("Generated on: %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	content.WriteString("This documentation covers all available resources in the RDB CLI.\n\n")
	
	// Table of contents
	content.WriteString("## Available Resources\n\n")
	
	// Sort resources alphabetically
	sort.Strings(resourceNames)
	
	for _, resourceName := range resourceNames {
		formName := g.Module.GetFormNameFromResource(resourceName)
		if formDef, err := g.Module.GetFormDefinition(formName); err == nil {
			content.WriteString(fmt.Sprintf("- [%s](./%s.md) - %s\n", 
				formDef.Form.Title, resourceName, formDef.Form.Title))
		} else {
			content.WriteString(fmt.Sprintf("- [%s](./%s.md)\n", resourceName, resourceName))
		}
	}
	
	// Usage examples
	content.WriteString("\n## Quick Start\n\n")
	content.WriteString("### Enhanced Help System\n\n")
	content.WriteString("```bash\n")
	content.WriteString("# Standard help (shows 10 optional fields)\n")
	content.WriteString("./rdb vm --help\n\n")
	content.WriteString("# Verbose help (shows all fields)\n")
	content.WriteString("./rdb vm --verbose --help\n\n")
	content.WriteString("# Fields only (no examples)\n")
	content.WriteString("./rdb vm --fields --help\n\n")
	content.WriteString("# Comprehensive examples\n")
	content.WriteString("./rdb vm --examples --help\n")
	content.WriteString("```\n\n")
	
	content.WriteString("### Field Information\n\n")
	content.WriteString("```bash\n")
	content.WriteString("# Show all fields with types and validation\n")
	content.WriteString("./rdb vm fields\n\n")
	content.WriteString("# Show only required fields\n")
	content.WriteString("./rdb vm fields --required\n\n")
	content.WriteString("# Export field information as JSON\n")
	content.WriteString("./rdb vm fields --format json\n")
	content.WriteString("```\n\n")
	
	content.WriteString("### Interactive Mode\n\n")
	content.WriteString("```bash\n")
	content.WriteString("# Interactive creation with guided prompts\n")
	content.WriteString("./rdb vm create --interactive\n\n")
	content.WriteString("# Interactive creation for any resource\n")
	content.WriteString("./rdb database create --interactive\n")
	content.WriteString("```\n\n")
	
	// Write to file
	filename := filepath.Join(opts.OutputDir, "README.md")
	return g.writeFile(filename, content.String())
}

// generateResourceDoc generates documentation for a specific resource
func (g *Generator) generateResourceDoc(opts GenerateOptions, resourceName string) error {
	formName := g.Module.GetFormNameFromResource(resourceName)
	formDef, err := g.Module.GetFormDefinition(formName)
	if err != nil {
		return fmt.Errorf("failed to get form definition for %s: %w", resourceName, err)
	}
	
	var content strings.Builder
	
	// Header
	content.WriteString(fmt.Sprintf("# %s\n\n", formDef.Form.Title))
	content.WriteString(fmt.Sprintf("Resource: `%s`\n\n", resourceName))
	
	// Overview
	content.WriteString("## Overview\n\n")
	content.WriteString(fmt.Sprintf("This document describes all available fields and operations for %s resources.\n\n", formDef.Form.Title))
	
	// Fields section
	if err := g.generateFieldsSection(&content, formDef, opts); err != nil {
		return fmt.Errorf("failed to generate fields section: %w", err)
	}
	
	// Commands section
	if err := g.generateCommandsSection(&content, formDef, resourceName, opts); err != nil {
		return fmt.Errorf("failed to generate commands section: %w", err)
	}
	
	// Examples section
	if opts.IncludeExamples {
		if err := g.generateExamplesSection(&content, formDef, resourceName); err != nil {
			return fmt.Errorf("failed to generate examples section: %w", err)
		}
	}
	
	// Actions section
	if opts.IncludeActions {
		if err := g.generateActionsSection(&content, formDef, resourceName); err != nil {
			return fmt.Errorf("failed to generate actions section: %w", err)
		}
	}
	
	// Write to file
	filename := filepath.Join(opts.OutputDir, fmt.Sprintf("%s.md", resourceName))
	return g.writeFile(filename, content.String())
}

// generateFieldsSection generates the fields documentation section
func (g *Generator) generateFieldsSection(content *strings.Builder, formDef *parser.FormDefinition, opts GenerateOptions) error {
	content.WriteString("## Fields\n\n")
	
	// Collect and sort fields
	fieldInfos := g.collectFieldInfos(formDef)
	
	// Required fields
	requiredFields := []FieldInfo{}
	optionalFields := []FieldInfo{}
	
	for _, field := range fieldInfos {
		if field.Required {
			requiredFields = append(requiredFields, field)
		} else {
			optionalFields = append(optionalFields, field)
		}
	}
	
	// Required fields table
	if len(requiredFields) > 0 {
		content.WriteString(fmt.Sprintf("### Required Fields (%d)\n\n", len(requiredFields)))
		content.WriteString("| Field | Type | Title | Validation |\n")
		content.WriteString("|-------|------|-------|------------|\n")
		
		for _, field := range requiredFields {
			content.WriteString(fmt.Sprintf("| `%s` | %s | %s | %s |\n", 
				field.Code, field.Type, field.Title, field.Validation))
		}
		content.WriteString("\n")
	}
	
	// Optional fields table
	if len(optionalFields) > 0 {
		content.WriteString(fmt.Sprintf("### Optional Fields (%d)\n\n", len(optionalFields)))
		content.WriteString("| Field | Type | Title | Validation |\n")
		content.WriteString("|-------|------|-------|------------|\n")
		
		for _, field := range optionalFields {
			validation := field.Validation
			if validation == "" {
				validation = "none"
			}
			content.WriteString(fmt.Sprintf("| `%s` | %s | %s | %s |\n", 
				field.Code, field.Type, field.Title, validation))
		}
		content.WriteString("\n")
	}
	
	content.WriteString(fmt.Sprintf("**Total Fields:** %d (%d required, %d optional)\n\n", 
		len(fieldInfos), len(requiredFields), len(optionalFields)))
	
	return nil
}

// generateCommandsSection generates the commands documentation section
func (g *Generator) generateCommandsSection(content *strings.Builder, formDef *parser.FormDefinition, resourceName string, opts GenerateOptions) error {
	content.WriteString("## Commands\n\n")
	content.WriteString("### Standard Operations\n\n")
	
	// Standard CRUD operations
	commands := []struct {
		Command string
		Description string
	}{
		{fmt.Sprintf("rdb %s list", resourceName), "List all resources"},
		{fmt.Sprintf("rdb %s view <id>", resourceName), "View resource details"},
		{fmt.Sprintf("rdb %s create", resourceName), "Create new resource"},
		{fmt.Sprintf("rdb %s update <id>", resourceName), "Update resource"},
		{fmt.Sprintf("rdb %s delete <id>", resourceName), "Delete resource"},
		{fmt.Sprintf("rdb %s fields", resourceName), "Show field information"},
	}
	
	for _, cmd := range commands {
		content.WriteString(fmt.Sprintf("- `%s` - %s\n", cmd.Command, cmd.Description))
	}
	
	content.WriteString("\n")
	
	// Enhanced help commands
	content.WriteString("### Enhanced Help\n\n")
	content.WriteString(fmt.Sprintf("- `rdb %s --help` - Standard help\n", resourceName))
	content.WriteString(fmt.Sprintf("- `rdb %s --verbose --help` - Show all fields\n", resourceName))
	content.WriteString(fmt.Sprintf("- `rdb %s --fields --help` - Fields only\n", resourceName))
	content.WriteString(fmt.Sprintf("- `rdb %s --examples --help` - Comprehensive examples\n", resourceName))
	content.WriteString("\n")
	
	// Interactive mode
	content.WriteString("### Interactive Mode\n\n")
	content.WriteString(fmt.Sprintf("- `rdb %s create --interactive` - Interactive creation\n", resourceName))
	content.WriteString("\n")
	
	return nil
}

// generateExamplesSection generates the examples documentation section
func (g *Generator) generateExamplesSection(content *strings.Builder, formDef *parser.FormDefinition, resourceName string) error {
	content.WriteString("## Examples\n\n")
	
	// Create example
	content.WriteString("### Create Resource\n\n")
	content.WriteString("```bash\n")
	content.WriteString("# Standard creation\n")
	content.WriteString(fmt.Sprintf("rdb %s create", resourceName))
	
	// Add required fields example
	requiredFields := []string{}
	for _, field := range formDef.EditFields {
		if field.Validation == "required" || strings.Contains(field.Validation, "required") {
			requiredFields = append(requiredFields, field.Code)
		}
	}
	sort.Strings(requiredFields)
	
	for i, field := range requiredFields {
		if i >= 3 { // Limit to 3 fields for readability
			break
		}
		content.WriteString(fmt.Sprintf(" --%s <value>", field))
	}
	content.WriteString("\n\n")
	
	// Interactive creation
	content.WriteString("# Interactive creation\n")
	content.WriteString(fmt.Sprintf("rdb %s create --interactive\n", resourceName))
	content.WriteString("```\n\n")
	
	// List examples
	content.WriteString("### List Resources\n\n")
	content.WriteString("```bash\n")
	content.WriteString(fmt.Sprintf("# List all %s\n", formDef.Form.Title))
	content.WriteString(fmt.Sprintf("rdb %s list\n\n", resourceName))
	content.WriteString("# List with pagination\n")
	content.WriteString(fmt.Sprintf("rdb %s list --page 2 --limit 20\n\n", resourceName))
	content.WriteString("# List with JSON output\n")
	content.WriteString(fmt.Sprintf("rdb %s list --output json\n", resourceName))
	content.WriteString("```\n\n")
	
	// Field information
	content.WriteString("### Field Information\n\n")
	content.WriteString("```bash\n")
	content.WriteString("# Show all fields\n")
	content.WriteString(fmt.Sprintf("rdb %s fields\n\n", resourceName))
	content.WriteString("# Show only required fields\n")
	content.WriteString(fmt.Sprintf("rdb %s fields --required\n\n", resourceName))
	content.WriteString("# Export as JSON\n")
	content.WriteString(fmt.Sprintf("rdb %s fields --format json\n", resourceName))
	content.WriteString("```\n\n")
	
	return nil
}

// generateActionsSection generates the actions documentation section
func (g *Generator) generateActionsSection(content *strings.Builder, formDef *parser.FormDefinition, resourceName string) error {
	actions := formDef.GetActions()
	if len(actions) == 0 {
		return nil
	}
	
	content.WriteString("## Actions\n\n")
	content.WriteString("Additional operations available for this resource:\n\n")
	
	// Sort actions alphabetically
	actionCodes := make([]string, 0, len(actions))
	for actionCode := range actions {
		actionCodes = append(actionCodes, actionCode)
	}
	sort.Strings(actionCodes)
	
	for _, actionCode := range actionCodes {
		action := actions[actionCode]
		
		// Skip form-type actions
		if action.Type == "form" {
			continue
		}
		
		content.WriteString(fmt.Sprintf("- `rdb %s %s <id>` - %s", resourceName, actionCode, action.Title))
		
		// Add confirmation requirement info
		if action.Type == "confirm_api" && action.ConfirmString != "" {
			content.WriteString(fmt.Sprintf(" (requires typing '%s' to confirm)", action.ConfirmString))
		}
		
		content.WriteString("\n")
	}
	
	content.WriteString("\n")
	return nil
}

// FieldInfo represents field information for documentation
type FieldInfo struct {
	Code       string
	Type       string
	Title      string
	Required   bool
	Validation string
}

// collectFieldInfos collects field information sorted alphabetically
func (g *Generator) collectFieldInfos(formDef *parser.FormDefinition) []FieldInfo {
	var fieldInfos []FieldInfo
	
	// Sort field codes alphabetically
	fieldCodes := make([]string, 0, len(formDef.EditFields))
	for code := range formDef.EditFields {
		fieldCodes = append(fieldCodes, code)
	}
	sort.Strings(fieldCodes)
	
	for _, code := range fieldCodes {
		field := formDef.EditFields[code]
		
		isRequired := field.Validation == "required" || strings.Contains(field.Validation, "required")
		
		fieldInfo := FieldInfo{
			Code:       code,
			Type:       field.Type,
			Title:      field.Title,
			Required:   isRequired,
			Validation: field.Validation,
		}
		
		fieldInfos = append(fieldInfos, fieldInfo)
	}
	
	return fieldInfos
}

// writeFile writes content to a file
func (g *Generator) writeFile(filename, content string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", filename, err)
	}
	defer file.Close()
	
	_, err = file.WriteString(content)
	if err != nil {
		return fmt.Errorf("failed to write to file %s: %w", filename, err)
	}
	
	return nil
}