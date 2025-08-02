package docs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

func TestNewTemplatedGenerator(t *testing.T) {
	apiClient := &api.Client{}
	module := rdb.NewModule(apiClient)
	
	generator := NewTemplatedGenerator(module)
	
	if generator == nil {
		t.Fatal("Expected non-nil generator")
	}
	
	if generator.Module != module {
		t.Error("Expected module to be set correctly")
	}
	
	if generator.Engine == nil {
		t.Error("Expected engine to be initialized")
	}
	
	// Verify built-in templates are loaded
	templateNames := generator.Engine.ListTemplates()
	expectedTemplates := []string{"markdown_resource", "html_resource", "markdown_index", "html_index"}
	
	for _, expected := range expectedTemplates {
		found := false
		for _, actual := range templateNames {
			if actual == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected template '%s' to be loaded", expected)
		}
	}
}

func TestGetFileExtension(t *testing.T) {
	generator := &TemplatedGenerator{}
	
	tests := []struct {
		format   string
		expected string
	}{
		{"html", ".html"},
		{"markdown", ".md"},
		{"unknown", ".md"}, // fallback to markdown
		{"", ".md"},        // empty format defaults to markdown
	}
	
	for _, test := range tests {
		result := generator.getFileExtension(test.format)
		if result != test.expected {
			t.Errorf("getFileExtension(%s) = %s, expected %s", test.format, result, test.expected)
		}
	}
}

func TestGenerateOptions_Defaults(t *testing.T) {
	apiClient := &api.Client{}
	module := rdb.NewModule(apiClient)
	generator := NewTemplatedGenerator(module)
	
	// Create a mock form definition for testing
	formDef := &parser.FormDefinition{
		EditFields: make(map[string]parser.Field),
		Actions:    make(map[string]parser.Action),
	}
	formDef.Form.Title = "Test Resource"
	formDef.Form.Code = "test"
	
	module.FormDefinitions = map[string]*parser.FormDefinition{
		"test_form": formDef,
	}
	
	opts := GenerateOptions{
		OutputDir: "", // Empty should default
		Format:    "markdown",
		Resource:  "test_form",
	}
	
	// This will fail because we don't have real form files, but we can test that
	// the output directory default is applied
	err := generator.GenerateAll(opts)
	if err == nil {
		t.Error("Expected error due to missing form files")
	}
	
	// The error should be about loading form definitions, not about output directory
	if strings.Contains(err.Error(), "output directory") {
		t.Error("Should not have output directory error when using default")
	}
}

func TestWriteFile(t *testing.T) {
	generator := &TemplatedGenerator{}
	
	// Test writing to a temporary file
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.md")
	testContent := "# Test Content\n\nThis is a test file."
	
	err := generator.writeFile(testFile, testContent)
	if err != nil {
		t.Fatalf("writeFile failed: %v", err)
	}
	
	// Verify file was created and has correct content
	content, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}
	
	if string(content) != testContent {
		t.Errorf("File content = %s, expected %s", string(content), testContent)
	}
}

func TestWriteFile_Error(t *testing.T) {
	generator := &TemplatedGenerator{}
	
	// Test writing to an invalid path (should fail)
	invalidPath := "/nonexistent/directory/test.md"
	
	err := generator.writeFile(invalidPath, "content")
	if err == nil {
		t.Error("Expected error when writing to invalid path")
	}
	
	if !strings.Contains(err.Error(), "failed to create file") {
		t.Errorf("Error should mention file creation failure, got: %v", err)
	}
}

func TestGenerateResourceDoc_ErrorHandling(t *testing.T) {
	apiClient := &api.Client{}
	module := rdb.NewModule(apiClient)
	generator := NewTemplatedGenerator(module)
	
	opts := GenerateOptions{
		OutputDir: t.TempDir(),
		Format:    "markdown",
	}
	
	// Test with non-existent resource
	err := generator.generateResourceDoc(opts, "nonexistent_resource")
	if err == nil {
		t.Error("Expected error for non-existent resource")
	}
	
	if !strings.Contains(err.Error(), "failed to get form definition") {
		t.Errorf("Error should mention form definition failure, got: %v", err)
	}
}

func TestBuildIndexData_EmptyResources(t *testing.T) {
	apiClient := &api.Client{}
	module := rdb.NewModule(apiClient)
	generator := NewTemplatedGenerator(module)
	
	// Test with empty resource list
	indexData := generator.buildIndexData([]string{}, "markdown")
	
	if indexData == nil {
		t.Fatal("Expected non-nil index data")
	}
	
	if indexData.Title != "RDB CLI Documentation" {
		t.Errorf("Expected title 'RDB CLI Documentation', got '%s'", indexData.Title)
	}
	
	if len(indexData.Resources) != 0 {
		t.Errorf("Expected 0 resources, got %d", len(indexData.Resources))
	}
	
	if indexData.Stats.TotalResources != 0 {
		t.Errorf("Expected 0 total resources, got %d", indexData.Stats.TotalResources)
	}
	
	if indexData.Metadata.Format != "markdown" {
		t.Errorf("Expected format 'markdown', got '%s'", indexData.Metadata.Format)
	}
	
	// Verify quick start examples are present
	if len(indexData.QuickStart.HelpExamples) == 0 {
		t.Error("Expected help examples to be present")
	}
	
	if len(indexData.QuickStart.FieldExamples) == 0 {
		t.Error("Expected field examples to be present")
	}
	
	if len(indexData.QuickStart.InteractiveExamples) == 0 {
		t.Error("Expected interactive examples to be present")
	}
}

func TestGenerateAllErrorHandling(t *testing.T) {
	apiClient := &api.Client{}
	module := rdb.NewModule(apiClient)
	generator := NewTemplatedGenerator(module)
	
	// Test with invalid output dir (write-protected)
	opts := GenerateOptions{
		OutputDir: "/root/forbidden",
		Format:    "markdown",
		Resource:  "",
	}
	
	err := generator.GenerateAll(opts)
	if err == nil {
		t.Error("Expected error for invalid output directory")
	}
	
	// Should contain error about creating output directory
	if !strings.Contains(err.Error(), "failed to create output directory") {
		t.Errorf("Error should mention output directory creation, got: %v", err)
	}
}

func TestGenerateAllDefaultOptions(t *testing.T) {
	apiClient := &api.Client{}
	module := rdb.NewModule(apiClient)
	generator := NewTemplatedGenerator(module)
	
	// Create a temporary directory for output
	tempDir := t.TempDir()
	
	opts := GenerateOptions{
		OutputDir: tempDir,
		Format:    "markdown",
	}
	
	// This will fail because we don't have real form definitions, but we can test that
	// the default output directory behavior would work
	err := generator.GenerateAll(opts)
	if err == nil {
		t.Error("Expected error due to missing form definitions")
	}
	
	// The error should be about loading form definitions, not about output directory
	if strings.Contains(err.Error(), "output directory") {
		t.Error("Should not have output directory error when using valid temp dir")
	}
}

func TestGenerateAllWithSpecificResource(t *testing.T) {
	apiClient := &api.Client{}
	module := rdb.NewModule(apiClient)
	generator := NewTemplatedGenerator(module)
	
	tempDir := t.TempDir()
	
	opts := GenerateOptions{
		OutputDir: tempDir,
		Format:    "markdown",
		Resource:  "vm", // Specific resource
	}
	
	err := generator.GenerateAll(opts)
	if err == nil {
		t.Error("Expected error due to missing form definitions")
	}
	
	// Should try to load form definitions first
	if !strings.Contains(err.Error(), "failed to load form definitions") {
		t.Errorf("Error should mention form definitions loading, got: %v", err)
	}
}

func TestBuildIndexDataWithMetadata(t *testing.T) {
	apiClient := &api.Client{}
	module := rdb.NewModule(apiClient)
	generator := NewTemplatedGenerator(module)
	
	indexData := generator.buildIndexData([]string{}, "html")
	
	// Test metadata
	if indexData.Metadata.Generator != "rdb-cli templated generator" {
		t.Errorf("Expected generator 'rdb-cli templated generator', got '%s'", indexData.Metadata.Generator)
	}
	
	if indexData.Metadata.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got '%s'", indexData.Metadata.Version)
	}
	
	if indexData.Metadata.Format != "html" {
		t.Errorf("Expected format 'html', got '%s'", indexData.Metadata.Format)
	}
	
	// Test that generated timestamp is recent (within last minute)
	if time.Since(indexData.Metadata.GeneratedAt) > time.Minute {
		t.Error("Generated timestamp should be recent")
	}
}

func TestBuildIndexDataQuickStartExamples(t *testing.T) {
	apiClient := &api.Client{}
	module := rdb.NewModule(apiClient)
	generator := NewTemplatedGenerator(module)
	
	indexData := generator.buildIndexData([]string{}, "markdown")
	
	// Test help examples
	helpExamples := indexData.QuickStart.HelpExamples
	if len(helpExamples) < 3 {
		t.Errorf("Expected at least 3 help examples, got %d", len(helpExamples))
	}
	
	// Check specific help examples
	expectedHelpCommands := []string{
		"./rdb vm --help",
		"./rdb vm --verbose --help", 
		"./rdb vm --examples --help",
	}
	
	for _, expected := range expectedHelpCommands {
		found := false
		for _, example := range helpExamples {
			if example.Command == expected {
				found = true
				if example.Category != "help" {
					t.Errorf("Help example should have category 'help', got '%s'", example.Category)
				}
				break
			}
		}
		if !found {
			t.Errorf("Expected help command '%s' not found", expected)
		}
	}
	
	// Test field examples
	fieldExamples := indexData.QuickStart.FieldExamples
	if len(fieldExamples) < 3 {
		t.Errorf("Expected at least 3 field examples, got %d", len(fieldExamples))
	}
	
	// Test interactive examples
	interactiveExamples := indexData.QuickStart.InteractiveExamples
	if len(interactiveExamples) < 2 {
		t.Errorf("Expected at least 2 interactive examples, got %d", len(interactiveExamples))
	}
	
	// Verify all examples have required fields
	allExamples := append(helpExamples, fieldExamples...)
	allExamples = append(allExamples, interactiveExamples...)
	
	for i, example := range allExamples {
		if example.Command == "" {
			t.Errorf("Example %d should have a command", i)
		}
		if example.Comment == "" {
			t.Errorf("Example %d should have a comment", i)
		}
		if example.Category == "" {
			t.Errorf("Example %d should have a category", i)
		}
	}
}

func TestGenerateOptionsStructure(t *testing.T) {
	opts := GenerateOptions{
		OutputDir:       "./test-docs",
		Format:          "html",
		Resource:        "vm",
		IncludeExamples: true,
		IncludeActions:  false,
	}
	
	// Test that all fields are set correctly
	if opts.OutputDir != "./test-docs" {
		t.Errorf("Expected OutputDir './test-docs', got %s", opts.OutputDir)
	}
	if opts.Format != "html" {
		t.Errorf("Expected Format 'html', got %s", opts.Format)
	}
	if opts.Resource != "vm" {
		t.Errorf("Expected Resource 'vm', got %s", opts.Resource)
	}
	if !opts.IncludeExamples {
		t.Error("Expected IncludeExamples to be true")
	}
	if opts.IncludeActions {
		t.Error("Expected IncludeActions to be false")
	}
}

func TestTemplatedGeneratorStructure(t *testing.T) {
	apiClient := &api.Client{}
	module := rdb.NewModule(apiClient)
	generator := NewTemplatedGenerator(module)
	
	// Test that generator is properly initialized
	if generator.Module != module {
		t.Error("Expected Module to be set correctly")
	}
	
	if generator.Engine == nil {
		t.Error("Expected Engine to be initialized")
	}
	
	// Test that templates are loaded
	templateNames := generator.Engine.ListTemplates()
	if len(templateNames) == 0 {
		t.Error("Expected built-in templates to be loaded")
	}
}