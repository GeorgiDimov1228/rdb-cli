package templates

import (
	"strings"
	"testing"

	"rdb-cli/pkg/fields"
	"rdb-cli/pkg/parser"
)


func TestNewEngine(t *testing.T) {
	engine := NewEngine()
	
	if engine == nil {
		t.Fatal("Expected non-nil engine")
	}
	
	if engine.templates == nil {
		t.Error("Expected templates map to be initialized")
	}
	
	if engine.funcs == nil {
		t.Error("Expected funcs map to be initialized")
	}
	
	// Check that helper functions are registered
	expectedFuncs := []string{
		"isRequired", "getActionConfirmation", "formatValidation",
		"formatValidationIcon", "getValidationSeverity", "truncate",
		"join", "lower", "upper", "title",
	}
	
	for _, funcName := range expectedFuncs {
		if _, exists := engine.funcs[funcName]; !exists {
			t.Errorf("Expected function '%s' to be registered", funcName)
		}
	}
}

func TestLoadTemplate(t *testing.T) {
	engine := NewEngine()
	
	// Test successful template loading
	templateContent := `Hello {{.Name}}!`
	err := engine.LoadTemplate("greeting", templateContent)
	if err != nil {
		t.Fatalf("LoadTemplate failed: %v", err)
	}
	
	// Verify template was loaded
	if !engine.HasTemplate("greeting") {
		t.Error("Template should be loaded and available")
	}
	
	// Test invalid template syntax
	invalidTemplate := `{{.Invalid syntax}`
	err = engine.LoadTemplate("invalid", invalidTemplate)
	if err == nil {
		t.Error("Expected error for invalid template syntax")
	}
	
	if !strings.Contains(err.Error(), "failed to parse template") {
		t.Errorf("Error should mention parsing failure, got: %v", err)
	}
}

func TestRender(t *testing.T) {
	engine := NewEngine()
	
	// Load a simple template
	templateContent := `Hello {{.Name}}! You have {{.Count}} messages.`
	err := engine.LoadTemplate("message", templateContent)
	if err != nil {
		t.Fatalf("Failed to load template: %v", err)
	}
	
	// Test successful rendering
	data := map[string]interface{}{
		"Name":  "Alice",
		"Count": 5,
	}
	
	result, err := engine.Render("message", data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	
	expected := "Hello Alice! You have 5 messages."
	if result != expected {
		t.Errorf("Render result = %s, expected %s", result, expected)
	}
	
	// Test rendering non-existent template
	_, err = engine.Render("nonexistent", data)
	if err == nil {
		t.Error("Expected error for non-existent template")
	}
	
	if !strings.Contains(err.Error(), "template nonexistent not found") {
		t.Errorf("Error should mention template not found, got: %v", err)
	}
	
	// Test template execution error
	invalidData := "not a struct"
	_, err = engine.Render("message", invalidData)
	if err == nil {
		t.Error("Expected error for invalid template data")
	}
	
	if !strings.Contains(err.Error(), "failed to execute template") {
		t.Errorf("Error should mention execution failure, got: %v", err)
	}
}

func TestTemplateHelperFunctions(t *testing.T) {
	engine := NewEngine()
	
	// Test isRequired function
	templateContent := `{{if isRequired .Field}}Required{{else}}Optional{{end}}`
	err := engine.LoadTemplate("required_test", templateContent)
	if err != nil {
		t.Fatalf("Failed to load template: %v", err)
	}
	
	// Test with required field
	requiredField := parser.Field{Validation: "required"}
	result, err := engine.Render("required_test", map[string]interface{}{
		"Field": requiredField,
	})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if result != "Required" {
		t.Errorf("Expected 'Required', got '%s'", result)
	}
	
	// Test truncate function
	truncateTemplate := `{{truncate .Text 5}}`
	err = engine.LoadTemplate("truncate_test", truncateTemplate)
	if err != nil {
		t.Fatalf("Failed to load template: %v", err)
	}
	
	result, err = engine.Render("truncate_test", map[string]interface{}{
		"Text": "This is a long text",
	})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if result != "This ..." {
		t.Errorf("Expected 'This ...', got '%s'", result)
	}
	
	// Test string functions
	stringTemplate := `{{lower .Upper}} {{upper .Lower}} {{title .Text}}`
	err = engine.LoadTemplate("string_test", stringTemplate)
	if err != nil {
		t.Fatalf("Failed to load template: %v", err)
	}
	
	result, err = engine.Render("string_test", map[string]interface{}{
		"Upper": "HELLO",
		"Lower": "world",
		"Text":  "hello world",
	})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if result != "hello WORLD Hello World" {
		t.Errorf("Expected 'hello WORLD Hello World', got '%s'", result)
	}
	
	// Test join function
	joinTemplate := `{{join .Items ", "}}`
	err = engine.LoadTemplate("join_test", joinTemplate)
	if err != nil {
		t.Fatalf("Failed to load template: %v", err)
	}
	
	result, err = engine.Render("join_test", map[string]interface{}{
		"Items": []string{"apple", "banana", "cherry"},
	})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if result != "apple, banana, cherry" {
		t.Errorf("Expected 'apple, banana, cherry', got '%s'", result)
	}
}

func TestHasTemplate(t *testing.T) {
	engine := NewEngine()
	
	// Test non-existent template
	if engine.HasTemplate("nonexistent") {
		t.Error("Should return false for non-existent template")
	}
	
	// Load a template
	err := engine.LoadTemplate("test", "Hello {{.Name}}")
	if err != nil {
		t.Fatalf("Failed to load template: %v", err)
	}
	
	// Test existing template
	if !engine.HasTemplate("test") {
		t.Error("Should return true for existing template")
	}
}

func TestListTemplates(t *testing.T) {
	engine := NewEngine()
	
	// Test with no templates
	templates := engine.ListTemplates()
	if len(templates) != 0 {
		t.Errorf("Expected 0 templates, got %d", len(templates))
	}
	
	// Load some templates
	templateNames := []string{"template1", "template2", "template3"}
	for _, name := range templateNames {
		err := engine.LoadTemplate(name, "Hello {{.Name}}")
		if err != nil {
			t.Fatalf("Failed to load template %s: %v", name, err)
		}
	}
	
	// Check listed templates
	listedTemplates := engine.ListTemplates()
	if len(listedTemplates) != len(templateNames) {
		t.Errorf("Expected %d templates, got %d", len(templateNames), len(listedTemplates))
	}
	
	// Verify all templates are listed (order doesn't matter)
	templateMap := make(map[string]bool)
	for _, name := range listedTemplates {
		templateMap[name] = true
	}
	
	for _, expected := range templateNames {
		if !templateMap[expected] {
			t.Errorf("Expected template '%s' to be listed", expected)
		}
	}
}

func TestTemplateWithFieldsHelpers(t *testing.T) {
	engine := NewEngine()
	
	// Template that uses fields package functions
	templateContent := `
{{range .Actions}}
Confirmation: {{getActionConfirmation .}}
{{end}}
{{if .Field.Validation}}
Validation: {{formatValidation .Field.Validation}}
Icon: {{formatValidationIcon .Field.Validation}}
Severity: {{getValidationSeverity .Field.Validation}}
{{end}}
`
	
	err := engine.LoadTemplate("fields_test", templateContent)
	if err != nil {
		t.Fatalf("Failed to load template: %v", err)
	}
	
	// Create test data
	actions := []fields.ActionInfo{
		{Code: "delete", ConfirmString: "Are you sure you want to delete this resource?"},
	}
	
	field := parser.Field{
		Type:       "text",
		Validation: "required|min:3",
	}
	
	data := map[string]interface{}{
		"Actions": actions,
		"Field":   field,
	}
	
	result, err := engine.Render("fields_test", data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	
	// Just verify it renders without error and contains expected content
	if !strings.Contains(result, "Confirmation:") {
		t.Error("Result should contain confirmation text")
	}
	
	if !strings.Contains(result, "Validation:") {
		t.Error("Result should contain validation text")
	}
}

func TestTruncateEdgeCases(t *testing.T) {
	engine := NewEngine()
	
	templateContent := `{{truncate .Text .Length}}`
	err := engine.LoadTemplate("truncate_edge", templateContent)
	if err != nil {
		t.Fatalf("Failed to load template: %v", err)
	}
	
	tests := []struct {
		text     string
		length   int
		expected string
		desc     string
	}{
		{"hello", 10, "hello", "text shorter than length"},
		{"hello", 5, "hello", "text exactly the length"},
		{"hello", 3, "hel...", "text longer than length"},
		{"", 5, "", "empty text"},
		{"test", 0, "...", "zero length"},
	}
	
	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			result, err := engine.Render("truncate_edge", map[string]interface{}{
				"Text":   test.text,
				"Length": test.length,
			})
			if err != nil {
				t.Fatalf("Render failed: %v", err)
			}
			if result != test.expected {
				t.Errorf("truncate(%q, %d) = %q, expected %q", test.text, test.length, result, test.expected)
			}
		})
	}
}