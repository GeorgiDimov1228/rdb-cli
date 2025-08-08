package templates

import (
	"bytes"
	"fmt"
	"text/template"
	"strings"

	"rdb-cli/pkg/fields"
	"rdb-cli/pkg/parser"
)

// Engine handles template rendering for different output formats
type Engine struct {
	templates map[string]*template.Template
	funcs     template.FuncMap
}

// NewEngine creates a new template engine
func NewEngine() *Engine {
	engine := &Engine{
		templates: make(map[string]*template.Template),
		funcs:     make(template.FuncMap),
	}
	
	// Register helper functions
	engine.registerFunctions()
	
	return engine
}

// registerFunctions registers template helper functions
func (e *Engine) registerFunctions() {
	
	e.funcs["isRequired"] = func(field parser.Field) bool {
		return fields.IsRequiredField(field)
	}
	
	e.funcs["getActionConfirmation"] = func(action fields.ActionInfo) string {
		return fields.GetActionConfirmationText(action)
	}
	
	e.funcs["formatValidation"] = func(validation string) string {
		return fields.GetHumanReadableValidation(validation)
	}
	
	e.funcs["formatValidationIcon"] = func(validation string) string {
		return fields.GetValidationIcon(validation)
	}
	
	e.funcs["getValidationSeverity"] = func(validation string) string {
		return fields.GetValidationSeverity(validation)
	}
	
	e.funcs["truncate"] = func(s string, length int) string {
		if len(s) <= length {
			return s
		}
		return s[:length] + "..."
	}
	
	e.funcs["join"] = strings.Join
	
	e.funcs["lower"] = strings.ToLower
	e.funcs["upper"] = strings.ToUpper
	e.funcs["title"] = func(s string) string {
		if len(s) == 0 {
			return s
		}
		// Simple title case implementation for basic cases
		words := strings.Fields(s)
		for i, word := range words {
			if len(word) > 0 {
				words[i] = strings.ToUpper(word[:1]) + word[1:]
			}
		}
		return strings.Join(words, " ")
	}
}

// LoadTemplate loads a template from embedded files or file system
func (e *Engine) LoadTemplate(name string, content string) error {
	tmpl, err := template.New(name).Funcs(e.funcs).Parse(content)
	if err != nil {
		return fmt.Errorf("failed to parse template %s: %w", name, err)
	}
	
	e.templates[name] = tmpl
	return nil
}


// Render renders a template with the given data
func (e *Engine) Render(templateName string, data interface{}) (string, error) {
	tmpl, exists := e.templates[templateName]
	if !exists {
		return "", fmt.Errorf("template %s not found", templateName)
	}
	
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template %s: %w", templateName, err)
	}
	
	return buf.String(), nil
}

// HasTemplate checks if a template exists
func (e *Engine) HasTemplate(name string) bool {
	_, exists := e.templates[name]
	return exists
}

