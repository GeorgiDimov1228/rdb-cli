package export

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"
)

// TerraformExporter implements Exporter interface for Terraform format
type TerraformExporter struct {
	FormDefinitions map[string]*parser.FormDefinition
}

// NewTerraformExporter creates a new Terraform exporter
func NewTerraformExporter(formDefs map[string]*parser.FormDefinition) *TerraformExporter {
	return &TerraformExporter{
		FormDefinitions: formDefs,
	}
}

// Export generates Terraform configuration files from RDB resources
func (te *TerraformExporter) Export(resources []ResourceExport, options ExportOptions) (*ExportResult, error) {
	startTime := time.Now()
	
	result := &ExportResult{
		Format:    TerraformFormat,
		Resources: resources,
		Files:     []string{},
		Summary: ExportSummary{
			TotalResources:  len(resources),
			ResourcesByType: make(map[string]int),
		},
	}

	if len(resources) == 0 {
		return result, nil
	}

	// Group resources by type for organized output
	resourcesByType := make(map[string][]ResourceExport)
	for _, resource := range resources {
		resourcesByType[resource.Type] = append(resourcesByType[resource.Type], resource)
		result.Summary.ResourcesByType[resource.Type]++
	}

	// Generate Terraform files
	outputDir := options.OutputDir
	if outputDir == "" {
		outputDir = "terraform"
	}

	if options.GroupByType {
		// Generate separate files for each resource type
		for resourceType, typeResources := range resourcesByType {
			filename := fmt.Sprintf("%s.tf", strings.ReplaceAll(resourceType, "_", "-"))
			filepath := filepath.Join(outputDir, filename)
			
			if err := te.generateTerraformFile(typeResources, filepath, options.DryRun); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("Failed to generate %s: %v", filepath, err))
				continue
			}
			
			result.Files = append(result.Files, filepath)
			result.Summary.FilesGenerated++
		}
		
		// Generate provider configuration
		providerFile := filepath.Join(outputDir, "provider.tf")
		if err := te.generateProviderFile(providerFile, options.DryRun); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to generate provider.tf: %v", err))
		} else {
			result.Files = append(result.Files, providerFile)
			result.Summary.FilesGenerated++
		}
		
		// Generate variables file
		variablesFile := filepath.Join(outputDir, "variables.tf")
		if err := te.generateVariablesFile(resources, variablesFile, options.DryRun); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to generate variables.tf: %v", err))
		} else {
			result.Files = append(result.Files, variablesFile)
			result.Summary.FilesGenerated++
		}
		
	} else {
		// Generate single main.tf file
		mainFile := filepath.Join(outputDir, "main.tf")
		if err := te.generateMainTerraformFile(resources, mainFile, options.DryRun); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to generate main.tf: %v", err))
		} else {
			result.Files = append(result.Files, mainFile)
			result.Summary.FilesGenerated++
		}
	}

	result.Summary.Duration = time.Since(startTime).String()
	return result, nil
}

// Validate checks if resources can be exported to Terraform
func (te *TerraformExporter) Validate(resources []ResourceExport) error {
	for _, resource := range resources {
		if _, exists := te.FormDefinitions[resource.Type]; !exists {
			return fmt.Errorf("unknown resource type: %s", resource.Type)
		}
		
		if resource.ID == "" {
			return fmt.Errorf("resource %s is missing ID", resource.Type)
		}
		
		if resource.Name == "" {
			return fmt.Errorf("resource %s (ID: %s) is missing name", resource.Type, resource.ID)
		}
	}
	return nil
}

// GetSupportedResourceTypes returns list of resource types that can be exported to Terraform
func (te *TerraformExporter) GetSupportedResourceTypes() []string {
	var types []string
	for resourceType := range te.FormDefinitions {
		types = append(types, resourceType)
	}
	sort.Strings(types)
	return types
}

// generateMainTerraformFile generates a single main.tf file with all resources
func (te *TerraformExporter) generateMainTerraformFile(resources []ResourceExport, filepath string, dryRun bool) error {
	var content strings.Builder
	
	// Add provider configuration
	content.WriteString(te.generateProviderConfig())
	content.WriteString("\n")
	
	// Add resources grouped by type
	resourcesByType := make(map[string][]ResourceExport)
	for _, resource := range resources {
		resourcesByType[resource.Type] = append(resourcesByType[resource.Type], resource)
	}
	
	for resourceType, typeResources := range resourcesByType {
		content.WriteString(fmt.Sprintf("# %s Resources\n", strings.Title(strings.ReplaceAll(resourceType, "_", " "))))
		for _, resource := range typeResources {
			content.WriteString(te.generateResourceBlock(resource))
			content.WriteString("\n")
		}
		content.WriteString("\n")
	}
	
	return te.writeFile(filepath, content.String(), dryRun)
}

// generateTerraformFile generates a Terraform file for specific resource type
func (te *TerraformExporter) generateTerraformFile(resources []ResourceExport, filepath string, dryRun bool) error {
	if len(resources) == 0 {
		return nil
	}
	
	var content strings.Builder
	resourceType := resources[0].Type
	
	content.WriteString(fmt.Sprintf("# %s Resources\n", strings.Title(strings.ReplaceAll(resourceType, "_", " "))))
	content.WriteString(fmt.Sprintf("# Generated from RDB CLI on %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	
	for _, resource := range resources {
		content.WriteString(te.generateResourceBlock(resource))
		content.WriteString("\n")
	}
	
	return te.writeFile(filepath, content.String(), dryRun)
}

// generateProviderFile generates provider.tf file
func (te *TerraformExporter) generateProviderFile(filepath string, dryRun bool) error {
	content := te.generateProviderConfig()
	return te.writeFile(filepath, content, dryRun)
}

// generateVariablesFile generates variables.tf file
func (te *TerraformExporter) generateVariablesFile(resources []ResourceExport, filepath string, dryRun bool) error {
	var content strings.Builder
	
	content.WriteString("# Variables for RDB resources\n")
	content.WriteString(fmt.Sprintf("# Generated from RDB CLI on %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	
	// Add common variables
	content.WriteString(`variable "rdb_api_base_url" {
  description = "RDB API base URL"
  type        = string
  default     = "https://box.radibase.com/api"
}

variable "rdb_api_bearer_token" {
  description = "RDB API bearer token"
  type        = string
  sensitive   = true
}

variable "environment" {
  description = "Environment name"
  type        = string
  default     = "production"
}

`)
	
	return te.writeFile(filepath, content.String(), dryRun)
}

// generateProviderConfig generates provider configuration block
func (te *TerraformExporter) generateProviderConfig() string {
	return fmt.Sprintf(`# RDB Provider Configuration
# This will be replaced with actual RDB Terraform provider when available
terraform {
  required_providers {
    rdb = {
      source  = "radibase/rdb"
      version = "~> 1.0"
    }
  }
}

provider "rdb" {
  api_base_url    = var.rdb_api_base_url
  bearer_token    = var.rdb_api_bearer_token
}

`)
}

// generateResourceBlock generates a Terraform resource block
func (te *TerraformExporter) generateResourceBlock(resource ResourceExport) string {
	var content strings.Builder
	
	// Generate resource name (sanitize for Terraform)
	resourceName := te.sanitizeTerraformName(resource.Name)
	if resourceName == "" {
		resourceName = fmt.Sprintf("resource_%s", resource.ID)
	}
	
	content.WriteString(fmt.Sprintf("resource \"rdb_%s\" \"%s\" {\n", resource.Type, resourceName))
	
	// Add resource properties
	formDef := te.FormDefinitions[resource.Type]
	if formDef != nil {
		// Use form definition to order and format properties
		te.addFormattedProperties(&content, resource.Properties, formDef)
	} else {
		// Fallback to simple property listing
		te.addSimpleProperties(&content, resource.Properties)
	}
	
	// Add metadata as comments if useful for Ansible integration
	if resource.Metadata.IPAddress != "" || resource.Metadata.Hostname != "" {
		content.WriteString("\n  # Metadata for Ansible integration\n")
		if resource.Metadata.IPAddress != "" {
			content.WriteString(fmt.Sprintf("  # ip_address = \"%s\"\n", resource.Metadata.IPAddress))
		}
		if resource.Metadata.Hostname != "" {
			content.WriteString(fmt.Sprintf("  # hostname = \"%s\"\n", resource.Metadata.Hostname))
		}
		if len(resource.Metadata.Groups) > 0 {
			content.WriteString(fmt.Sprintf("  # ansible_groups = %s\n", te.formatStringList(resource.Metadata.Groups)))
		}
	}
	
	content.WriteString("}\n")
	
	return content.String()
}

// addFormattedProperties adds properties using form definition for proper formatting
func (te *TerraformExporter) addFormattedProperties(content *strings.Builder, properties map[string]interface{}, formDef *parser.FormDefinition) {
	// Get fields in preferred order
	fields := te.getOrderedFields(formDef)
	
	for _, fieldCode := range fields {
		if value, exists := properties[fieldCode]; exists && value != nil {
			field := te.getFieldDefinition(fieldCode, formDef)
			content.WriteString(te.formatTerraformProperty(fieldCode, value, field))
		}
	}
	
	// Add any remaining properties not in form definition
	for key, value := range properties {
		if !te.isFieldInForm(key, formDef) && value != nil {
			content.WriteString(te.formatTerraformProperty(key, value, nil))
		}
	}
}

// addSimpleProperties adds all properties without form definition guidance
func (te *TerraformExporter) addSimpleProperties(content *strings.Builder, properties map[string]interface{}) {
	// Sort keys for consistent output
	var keys []string
	for key := range properties {
		if properties[key] != nil {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	
	for _, key := range keys {
		content.WriteString(te.formatTerraformProperty(key, properties[key], nil))
	}
}

// formatTerraformProperty formats a single property for Terraform
func (te *TerraformExporter) formatTerraformProperty(key string, value interface{}, field *parser.Field) string {
	switch v := value.(type) {
	case string:
		if v == "" {
			return ""
		}
		return fmt.Sprintf("  %s = \"%s\"\n", key, te.escapeTerraformString(v))
	case bool:
		return fmt.Sprintf("  %s = %t\n", key, v)
	case int, int32, int64, float32, float64:
		return fmt.Sprintf("  %s = %v\n", key, v)
	case []interface{}:
		if len(v) == 0 {
			return ""
		}
		return fmt.Sprintf("  %s = %s\n", key, te.formatTerraformList(v))
	case map[string]interface{}:
		if len(v) == 0 {
			return ""
		}
		return fmt.Sprintf("  %s = %s\n", key, te.formatTerraformMap(v))
	default:
		// Try to marshal as JSON for complex types
		if jsonBytes, err := json.Marshal(v); err == nil {
			return fmt.Sprintf("  %s = %s\n", key, string(jsonBytes))
		}
		return fmt.Sprintf("  # %s = %v  # (unsupported type)\n", key, v)
	}
}

// Helper methods

func (te *TerraformExporter) sanitizeTerraformName(name string) string {
	// Replace invalid characters with underscores
	result := strings.ReplaceAll(name, "-", "_")
	result = strings.ReplaceAll(result, ".", "_")
	result = strings.ReplaceAll(result, " ", "_")
	result = strings.ToLower(result)
	
	// Ensure it starts with a letter or underscore
	if len(result) > 0 && !((result[0] >= 'a' && result[0] <= 'z') || result[0] == '_') {
		result = "_" + result
	}
	
	return result
}

func (te *TerraformExporter) escapeTerraformString(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return s
}

func (te *TerraformExporter) formatTerraformList(list []interface{}) string {
	var items []string
	for _, item := range list {
		switch v := item.(type) {
		case string:
			items = append(items, fmt.Sprintf("\"%s\"", te.escapeTerraformString(v)))
		case int, int32, int64, float32, float64, bool:
			items = append(items, fmt.Sprintf("%v", v))
		default:
			if jsonBytes, err := json.Marshal(v); err == nil {
				items = append(items, string(jsonBytes))
			}
		}
	}
	return "[" + strings.Join(items, ", ") + "]"
}

func (te *TerraformExporter) formatTerraformMap(m map[string]interface{}) string {
	var pairs []string
	for key, value := range m {
		switch v := value.(type) {
		case string:
			pairs = append(pairs, fmt.Sprintf("%s = \"%s\"", key, te.escapeTerraformString(v)))
		case int, int32, int64, float32, float64, bool:
			pairs = append(pairs, fmt.Sprintf("%s = %v", key, v))
		default:
			if jsonBytes, err := json.Marshal(v); err == nil {
				pairs = append(pairs, fmt.Sprintf("%s = %s", key, string(jsonBytes)))
			}
		}
	}
	return "{" + strings.Join(pairs, ", ") + "}"
}

func (te *TerraformExporter) formatStringList(list []string) string {
	var quoted []string
	for _, item := range list {
		quoted = append(quoted, fmt.Sprintf("\"%s\"", item))
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

func (te *TerraformExporter) getOrderedFields(formDef *parser.FormDefinition) []string {
	// Prefer edit fields, fall back to view fields
	fields := formDef.EditFields
	if len(fields) == 0 {
		fields = formDef.ViewFields
	}
	
	var ordered []string
	
	// Add important fields first
	importantFields := []string{"id", "name", "hostname", "title"}
	for _, field := range importantFields {
		if _, exists := fields[field]; exists {
			ordered = append(ordered, field)
		}
	}
	
	// Add remaining fields
	for fieldCode := range fields {
		found := false
		for _, existing := range ordered {
			if existing == fieldCode {
				found = true
				break
			}
		}
		if !found {
			ordered = append(ordered, fieldCode)
		}
	}
	
	return ordered
}

func (te *TerraformExporter) getFieldDefinition(fieldCode string, formDef *parser.FormDefinition) *parser.Field {
	if field, exists := formDef.EditFields[fieldCode]; exists {
		return &field
	}
	if field, exists := formDef.ViewFields[fieldCode]; exists {
		return &field
	}
	return nil
}

func (te *TerraformExporter) isFieldInForm(fieldCode string, formDef *parser.FormDefinition) bool {
	_, inEdit := formDef.EditFields[fieldCode]
	_, inView := formDef.ViewFields[fieldCode]
	return inEdit || inView
}

func (te *TerraformExporter) writeFile(filePath, content string, dryRun bool) error {
	if dryRun {
		fmt.Printf("Would write to %s:\n%s\n", filePath, content)
		return nil
	}
	
	// Ensure directory exists
	if dir := filepath.Dir(filePath); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	}
	
	return os.WriteFile(filePath, []byte(content), 0644)
}

// ConvertAPIResponse implementation for ResourceConverter
func (rc *ResourceConverter) ConvertAPIResponse(resourceType string, apiResp *api.APIResponse) (*ResourceExport, error) {
	if apiResp.Data == nil {
		return nil, fmt.Errorf("no data in API response")
	}
	
	dataMap, ok := apiResp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("API response data is not a map")
	}
	
	// Extract basic resource information
	id := ""
	name := ""
	if idValue, exists := dataMap["id"]; exists {
		id = fmt.Sprintf("%v", idValue)
	}
	if nameValue, exists := dataMap["name"]; exists {
		name = fmt.Sprintf("%v", nameValue)
	} else if hostnameValue, exists := dataMap["hostname"]; exists {
		name = fmt.Sprintf("%v", hostnameValue)
	} else if titleValue, exists := dataMap["title"]; exists {
		name = fmt.Sprintf("%v", titleValue)
	}
	
	// Extract metadata for Ansible compatibility
	metadata := ResourceMetadata{}
	if ipValue, exists := dataMap["ip_address"]; exists {
		metadata.IPAddress = fmt.Sprintf("%v", ipValue)
	}
	if hostnameValue, exists := dataMap["hostname"]; exists {
		metadata.Hostname = fmt.Sprintf("%v", hostnameValue)
	}
	if stateValue, exists := dataMap["state"]; exists {
		metadata.State = fmt.Sprintf("%v", stateValue)
	}
	
	// Set default SSH user based on resource type
	if strings.Contains(resourceType, "vm") || strings.Contains(resourceType, "lxc") {
		metadata.SSHUser = "root"
		metadata.SSHPort = 22
	}
	
	// Determine groups for Ansible
	groups := []string{resourceType}
	if metadata.State != "" {
		groups = append(groups, fmt.Sprintf("%s_%s", resourceType, metadata.State))
	}
	metadata.Groups = groups
	
	return &ResourceExport{
		ID:         id,
		Type:       resourceType,
		Name:       name,
		Properties: dataMap,
		Metadata:   metadata,
	}, nil
}

// ConvertListResponse implementation for ResourceConverter
func (rc *ResourceConverter) ConvertListResponse(resourceType string, listResp *api.ListResponse) ([]ResourceExport, error) {
	if listResp.Data == nil {
		return []ResourceExport{}, nil
	}
	
	var items []interface{}
	switch data := listResp.Data.(type) {
	case []interface{}:
		items = data
	case map[string]interface{}:
		for _, item := range data {
			items = append(items, item)
		}
	default:
		return nil, fmt.Errorf("unexpected data type in list response")
	}
	
	var resources []ResourceExport
	for _, item := range items {
		// Create a mock API response for each item
		apiResp := &api.APIResponse{Data: item}
		resource, err := rc.ConvertAPIResponse(resourceType, apiResp)
		if err != nil {
			// Log warning but continue with other resources
			fmt.Printf("Warning: failed to convert resource: %v\n", err)
			continue
		}
		resources = append(resources, *resource)
	}
	
	return resources, nil
}