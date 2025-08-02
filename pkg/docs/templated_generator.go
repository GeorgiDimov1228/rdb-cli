package docs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"rdb-cli/pkg/docs/templates"
	"rdb-cli/pkg/fields"
	"rdb-cli/pkg/modules/rdb"
)

// GenerateOptions configures documentation generation
type GenerateOptions struct {
	OutputDir       string
	Format          string // markdown, html
	Resource        string // specific resource or empty for all
	IncludeExamples bool
	IncludeActions  bool
}

// TemplatedGenerator uses templates for multi-format documentation generation
type TemplatedGenerator struct {
	Module   *rdb.Module
	Engine   *templates.Engine
}

// NewTemplatedGenerator creates a new templated documentation generator
func NewTemplatedGenerator(module *rdb.Module) *TemplatedGenerator {
	engine := templates.NewEngine()
	
	// Load built-in templates
	for name, content := range templates.BuiltinTemplates {
		if err := engine.LoadTemplate(name, content); err != nil {
			fmt.Printf("Warning: Failed to load built-in template %s: %v\n", name, err)
		}
	}
	
	return &TemplatedGenerator{
		Module: module,
		Engine: engine,
	}
}

// GenerateAll generates documentation using templates
func (g *TemplatedGenerator) GenerateAll(opts GenerateOptions) error {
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
func (g *TemplatedGenerator) generateAllResources(opts GenerateOptions) error {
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
	successCount := 0
	for _, resourceName := range resourceNames {
		if err := g.generateResourceDoc(opts, resourceName); err != nil {
			fmt.Printf("Warning: Failed to generate docs for %s: %v\n", resourceName, err)
			continue
		}
		successCount++
	}
	
	fmt.Printf("Generated %s documentation for %d/%d resources in %s\n", 
		opts.Format, successCount, len(resourceNames), opts.OutputDir)
	return nil
}

// generateSingleResource generates documentation for a specific resource
func (g *TemplatedGenerator) generateSingleResource(opts GenerateOptions) error {
	return g.generateResourceDoc(opts, opts.Resource)
}

// generateIndex generates an index file with all resources
func (g *TemplatedGenerator) generateIndex(opts GenerateOptions, resourceNames []string) error {
	// Build index data
	indexData := g.buildIndexData(resourceNames, opts.Format)
	
	// Determine template and file extension
	templateName := fmt.Sprintf("%s_index", opts.Format)
	fileExt := g.getFileExtension(opts.Format)
	
	// Check if template exists
	if !g.Engine.HasTemplate(templateName) {
		return fmt.Errorf("template %s not found for format %s", templateName, opts.Format)
	}
	
	// Render template
	content, err := g.Engine.Render(templateName, indexData)
	if err != nil {
		return fmt.Errorf("failed to render index template: %w", err)
	}
	
	// Write to file
	filename := filepath.Join(opts.OutputDir, fmt.Sprintf("README%s", fileExt))
	return g.writeFile(filename, content)
}

// generateResourceDoc generates documentation for a specific resource
func (g *TemplatedGenerator) generateResourceDoc(opts GenerateOptions, resourceName string) error {
	formName := g.Module.GetFormNameFromResource(resourceName)
	formDef, err := g.Module.GetFormDefinition(formName)
	if err != nil {
		return fmt.Errorf("failed to get form definition for %s: %w", resourceName, err)
	}
	
	// Build resource data
	resourceData := templates.BuildResourceData(formDef, resourceName, opts.Format)
	
	// Apply options
	if !opts.IncludeExamples {
		resourceData.Examples = templates.ExamplesData{}
	}
	if !opts.IncludeActions {
		resourceData.Actions = []fields.ActionInfo{}
	}
	
	// Determine template and file extension
	templateName := fmt.Sprintf("%s_resource", opts.Format)
	fileExt := g.getFileExtension(opts.Format)
	
	// Check if template exists
	if !g.Engine.HasTemplate(templateName) {
		return fmt.Errorf("template %s not found for format %s", templateName, opts.Format)
	}
	
	// Render template
	content, err := g.Engine.Render(templateName, resourceData)
	if err != nil {
		return fmt.Errorf("failed to render resource template: %w", err)
	}
	
	// Write to file
	filename := filepath.Join(opts.OutputDir, fmt.Sprintf("%s%s", resourceName, fileExt))
	return g.writeFile(filename, content)
}

// buildIndexData creates index data from resource names
func (g *TemplatedGenerator) buildIndexData(resourceNames []string, format string) *templates.IndexData {
	resources := make([]templates.ResourceSummary, 0, len(resourceNames))
	totalFields := 0
	totalActions := 0
	
	for _, resourceName := range resourceNames {
		formName := g.Module.GetFormNameFromResource(resourceName)
		formDef, err := g.Module.GetFormDefinition(formName)
		if err != nil {
			continue
		}
		
		requiredCount, optionalCount := fields.CountFields(formDef)
		fieldCount := requiredCount + optionalCount
		actionCount := len(fields.GetActionInfos(formDef))
		
		resources = append(resources, templates.ResourceSummary{
			Name:           resourceName,
			Title:          formDef.Form.Title,
			Description:    fmt.Sprintf("Manage %s resources", strings.ToLower(formDef.Form.Title)),
			FieldCount:     fieldCount,
			ActionCount:    actionCount,
			RequiredFields: requiredCount,
		})
		
		totalFields += fieldCount
		totalActions += actionCount
	}
	
	return &templates.IndexData{
		Title: "RDB CLI Documentation",
		Resources: resources,
		Stats: templates.StatsInfo{
			TotalResources: len(resources),
			TotalFields:    totalFields,
			TotalActions:   totalActions,
		},
		QuickStart: templates.QuickStartInfo{
			HelpExamples: []templates.ExampleInfo{
				{Command: "./rdb vm --help", Comment: "Standard help (shows 10 optional fields)", Category: "help"},
				{Command: "./rdb vm --verbose --help", Comment: "Verbose help (shows all fields)", Category: "help"},
				{Command: "./rdb vm --examples --help", Comment: "Comprehensive examples", Category: "help"},
			},
			FieldExamples: []templates.ExampleInfo{
				{Command: "./rdb vm fields", Comment: "Show all fields with types and validation", Category: "fields"},
				{Command: "./rdb vm fields --required", Comment: "Show only required fields", Category: "fields"},
				{Command: "./rdb vm fields --format json", Comment: "Export field information as JSON", Category: "fields"},
			},
			InteractiveExamples: []templates.ExampleInfo{
				{Command: "./rdb vm create --interactive", Comment: "Interactive creation with guided prompts", Category: "interactive"},
				{Command: "./rdb database create --interactive", Comment: "Interactive creation for any resource", Category: "interactive"},
			},
		},
		Metadata: templates.MetadataInfo{
			GeneratedAt: time.Now(),
			Generator:   "rdb-cli templated generator",
			Version:     "1.0.0",
			Format:      format,
		},
	}
}

// getFileExtension returns the appropriate file extension for a format
func (g *TemplatedGenerator) getFileExtension(format string) string {
	switch format {
	case "html":
		return ".html"
	case "markdown":
		return ".md"
	default:
		return ".md"
	}
}

// writeFile writes content to a file
func (g *TemplatedGenerator) writeFile(filename, content string) error {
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