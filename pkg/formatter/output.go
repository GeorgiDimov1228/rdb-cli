package formatter

import (
	"encoding/json"
	"fmt"
	"strings"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"
)

// OutputFormat represents the output format type
type OutputFormat string

const (
	TableFormat OutputFormat = "table"
	JSONFormat  OutputFormat = "json"
)

// FormatList formats a list response according to the specified format
func FormatList(resp *api.ListResponse, formDef *parser.FormDefinition, format OutputFormat) error {
	switch format {
	case JSONFormat:
		return formatJSON(resp)
	case TableFormat:
		return formatListTable(resp, formDef)
	default:
		return fmt.Errorf("unsupported output format: %s", format)
	}
}

// FormatSingle formats a single resource response according to the specified format
func FormatSingle(resp *api.APIResponse, formDef *parser.FormDefinition, format OutputFormat) error {
	switch format {
	case JSONFormat:
		return formatJSON(resp)
	case TableFormat:
		return formatSingleTable(resp, formDef)
	default:
		return fmt.Errorf("unsupported output format: %s", format)
	}
}

// formatJSON outputs the response as JSON
func formatJSON(data interface{}) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}
	
	fmt.Println(string(jsonData))
	return nil
}

// formatListTable formats a list response as a simple table
func formatListTable(resp *api.ListResponse, formDef *parser.FormDefinition) error {
	// Convert response data to a slice of items
	var items []interface{}
	
	switch data := resp.Data.(type) {
	case []interface{}:
		items = data
	case map[string]interface{}:
		// Convert map to slice of values
		for _, item := range data {
			items = append(items, item)
		}
	default:
		fmt.Println("No data found")
		return nil
	}
	
	if len(items) == 0 {
		fmt.Println("No data found")
		return nil
	}

	// Get headers from form definition list fields
	var headers []string
	var fieldCodes []string
	
	// Ensure resource ID is always included and displayed first
	headers, fieldCodes = ensureResourceIdFirst(items, formDef, headers, fieldCodes)
	
	// Use list fields if available, otherwise use a default set
	if len(formDef.ListFields) > 0 {
		// Define preferred order for common fields (excluding id since it's handled above)
		preferredOrder := []string{"hostname", "name", "active", "ram", "cpu", "disk", "ip0", "created_at"}
		
		// Add fields in preferred order first
		for _, code := range preferredOrder {
			if field, exists := formDef.ListFields[code]; exists {
				// Skip if already added (like id)
				found := false
				for _, existing := range fieldCodes {
					if existing == code {
						found = true
						break
					}
				}
				if !found {
					headers = append(headers, field.Title)
					fieldCodes = append(fieldCodes, code)
				}
			}
		}
		
		// Add any remaining fields
		for code, field := range formDef.ListFields {
			found := false
			for _, existing := range fieldCodes {
				if existing == code {
					found = true
					break
				}
			}
			if !found {
				headers = append(headers, field.Title)
				fieldCodes = append(fieldCodes, code)
			}
		}
	} else {
		// Default fields for VMs and other resources (excluding id since it's handled above)
		defaultFields := []string{"hostname", "name", "active", "created_at"}
		for _, field := range defaultFields {
			headers = append(headers, strings.Title(strings.Replace(field, "_", " ", -1)))
			fieldCodes = append(fieldCodes, field)
		}
	}
	
	// Collect all rows first to calculate column widths
	var allRows [][]string
	allRows = append(allRows, headers) // Add header as first row
	
	// Add data rows
	for _, item := range items {
		row := make([]string, len(fieldCodes))
		
		if itemMap, ok := item.(map[string]interface{}); ok {
			for i, code := range fieldCodes {
				if value, exists := itemMap[code]; exists {
					row[i] = formatValueForField(value, code, formDef)
				} else {
					row[i] = "-"
				}
			}
		}
		
		allRows = append(allRows, row)
	}
	
	// Print formatted table
	printTable(allRows)
	
	// Print summary
	fmt.Printf("\nTotal: %d items", resp.Total)
	if resp.TotalPages > 1 {
		fmt.Printf(" (Page %d of %d)", resp.Page, resp.TotalPages)
	}
	fmt.Println()
	
	return nil
}

// formatSingleTable formats a single resource response as a simple table
func formatSingleTable(resp *api.APIResponse, formDef *parser.FormDefinition) error {
	if resp.Data == nil {
		fmt.Println("No data found")
		return nil
	}

	fmt.Printf("Field\tValue\n")

	if itemMap, ok := resp.Data.(map[string]interface{}); ok {
		// Use view fields if available, otherwise use edit fields
		fields := formDef.ViewFields
		if len(fields) == 0 {
			fields = formDef.EditFields
		}
		
		for code, field := range fields {
			if value, exists := itemMap[code]; exists {
				fmt.Printf("%s\t%s\n", field.Title, formatValue(value))
			}
		}
	}

	return nil
}

// printTable prints a formatted table with proper column alignment
func printTable(rows [][]string) {
	if len(rows) == 0 {
		return
	}
	
	// Calculate column widths
	columnWidths := make([]int, len(rows[0]))
	for _, row := range rows {
		for i, cell := range row {
			if len(cell) > columnWidths[i] {
				columnWidths[i] = len(cell)
			}
		}
	}
	
	// Print header row (first row)
	if len(rows) > 0 {
		header := rows[0]
		for i, cell := range header {
			if i > 0 {
				fmt.Print("  ")
			}
			fmt.Printf("%-*s", columnWidths[i], cell)
		}
		fmt.Println()
		
		// Print separator line
		for i := range header {
			if i > 0 {
				fmt.Print("  ")
			}
			fmt.Print(strings.Repeat("-", columnWidths[i]))
		}
		fmt.Println()
	}
	
	// Print data rows
	for _, row := range rows[1:] {
		for i, cell := range row {
			if i > 0 {
				fmt.Print("  ")
			}
			fmt.Printf("%-*s", columnWidths[i], cell)
		}
		fmt.Println()
	}
}

// formatValueForField converts a value to a string representation based on field context
func formatValueForField(value interface{}, fieldCode string, formDef *parser.FormDefinition) string {
	// Check if this is a boolean field
	if field, exists := formDef.ListFields[fieldCode]; exists {
		if field.Type == "checkbox" || isBooleanField(fieldCode) {
			return formatBooleanValue(value)
		}
	}
	
	return formatValue(value)
}

// isBooleanField checks if a field name suggests it's a boolean
func isBooleanField(fieldCode string) bool {
	booleanFields := []string{"active", "installed", "trial", "external", "firewall", "template", "dedicated", "bare_metal", "v2"}
	for _, boolField := range booleanFields {
		if fieldCode == boolField || strings.HasPrefix(fieldCode, "is_") || strings.HasPrefix(fieldCode, "has_") || strings.HasPrefix(fieldCode, "can_") {
			return true
		}
	}
	return false
}

// formatBooleanValue specifically formats boolean values
func formatBooleanValue(value interface{}) string {
	switch v := value.(type) {
	case bool:
		if v {
			return "Yes"
		}
		return "No"
	case int, int32, int64:
		if fmt.Sprintf("%d", v) == "1" {
			return "Yes"
		}
		return "No"
	case float64:
		if v == 1.0 {
			return "Yes"
		}
		return "No"
	case string:
		if v == "1" || strings.ToLower(v) == "true" {
			return "Yes"
		}
		return "No"
	default:
		return fmt.Sprintf("%v", v)
	}
}

// formatValue converts a value to a string representation
func formatValue(value interface{}) string {
	if value == nil {
		return "-"
	}
	
	switch v := value.(type) {
	case string:
		if v == "" {
			return "-"
		}
		return v
	case bool:
		if v {
			return "Yes"
		}
		return "No"
	case float64:
		// Handle integer values disguised as floats
		if v == float64(int64(v)) {
			return fmt.Sprintf("%.0f", v)
		}
		return fmt.Sprintf("%.2f", v)
	case int, int32, int64:
		return fmt.Sprintf("%d", v)
	default:
		// For complex types, use JSON representation
		if jsonBytes, err := json.Marshal(v); err == nil {
			return string(jsonBytes)
		}
		return fmt.Sprintf("%v", v)
	}
}

// ValidateFormat checks if the provided format is valid
func ValidateFormat(format string) (OutputFormat, error) {
	switch strings.ToLower(format) {
	case "table":
		return TableFormat, nil
	case "json":
		return JSONFormat, nil
	default:
		return "", fmt.Errorf("invalid output format: %s (supported: table, json)", format)
	}
}

// ensureResourceIdFirst ensures the resource ID field is always displayed as the first column
func ensureResourceIdFirst(items []interface{}, formDef *parser.FormDefinition, headers []string, fieldCodes []string) ([]string, []string) {
	// Check if any item has an 'id' field
	hasIdField := false
	if len(items) > 0 {
		if itemMap, ok := items[0].(map[string]interface{}); ok {
			if _, exists := itemMap["id"]; exists {
				hasIdField = true
			}
		}
	}
	
	// If data has 'id' field, ensure it's displayed first
	if hasIdField {
		// Check if 'id' is already in form definition
		if field, exists := formDef.ListFields["id"]; exists {
			// Use form definition title
			headers = append([]string{field.Title}, headers...)
			fieldCodes = append([]string{"id"}, fieldCodes...)
		} else if field, exists := formDef.ViewFields["id"]; exists {
			// Fall back to view fields if list fields don't have it
			headers = append([]string{field.Title}, headers...)
			fieldCodes = append([]string{"id"}, fieldCodes...)
		} else {
			// Create a default ID header if not in form definition
			headers = append([]string{"ID"}, headers...)
			fieldCodes = append([]string{"id"}, fieldCodes...)
		}
	}
	
	return headers, fieldCodes
}