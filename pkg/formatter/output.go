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
	TableFormat       OutputFormat = "table"
	JSONFormat        OutputFormat = "json"
	EnhancedJSONFormat OutputFormat = "json-enhanced"
)

// FormatList formats a list response according to the specified format
func FormatList(resp *api.ListResponse, formDef *parser.FormDefinition, format OutputFormat) error {
	switch format {
	case JSONFormat:
		return formatJSON(resp)
	case EnhancedJSONFormat:
		return formatEnhancedJSON(resp, formDef, "list")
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
	case EnhancedJSONFormat:
		return formatEnhancedJSON(resp, formDef, "single")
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
	case "json-enhanced", "enhanced":
		return EnhancedJSONFormat, nil
	default:
		return "", fmt.Errorf("invalid output format: %s (supported: table, json, json-enhanced)", format)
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

// EnhancedResource represents a resource with Ansible-friendly metadata
type EnhancedResource struct {
	ID           string                 `json:"id"`
	Type         string                 `json:"type"`
	Name         string                 `json:"name,omitempty"`
	Properties   map[string]interface{} `json:"properties"`
	Metadata     ResourceMetadata       `json:"metadata"`
	Timestamp    string                 `json:"timestamp"`
}

// ResourceMetadata contains Ansible-friendly metadata
type ResourceMetadata struct {
	// Connection information for Ansible
	AnsibleHost  string `json:"ansible_host,omitempty"`
	AnsibleUser  string `json:"ansible_user,omitempty"`
	AnsiblePort  int    `json:"ansible_port,omitempty"`
	
	// Server details
	IPAddress    string `json:"ip_address,omitempty"`
	Hostname     string `json:"hostname,omitempty"`
	
	// Grouping information
	Groups       []string          `json:"groups,omitempty"`
	Labels       map[string]string `json:"labels,omitempty"`
	
	// State information
	State        string `json:"state,omitempty"`
	Region       string `json:"region,omitempty"`
	Environment  string `json:"environment,omitempty"`
	
	// Resource relationships
	Dependencies []string `json:"dependencies,omitempty"`
}

// EnhancedResponse wraps the standard response with additional metadata
type EnhancedResponse struct {
	Resources    []EnhancedResource `json:"resources,omitempty"`
	Resource     *EnhancedResource  `json:"resource,omitempty"`
	Total        int                `json:"total,omitempty"`
	Page         int                `json:"page,omitempty"`
	TotalPages   int                `json:"total_pages,omitempty"`
	Summary      ResponseSummary    `json:"summary"`
}

// ResponseSummary provides summary information about the response
type ResponseSummary struct {
	ResourceType    string            `json:"resource_type"`
	Count           int               `json:"count"`
	GroupCounts     map[string]int    `json:"group_counts,omitempty"`
	StateDistribution map[string]int  `json:"state_distribution,omitempty"`
	ManageableCount int               `json:"manageable_count,omitempty"`
}

// formatEnhancedJSON formats responses with Ansible-friendly metadata
func formatEnhancedJSON(data interface{}, formDef *parser.FormDefinition, responseType string) error {
	var enhancedResp EnhancedResponse
	
	switch responseType {
	case "list":
		if listResp, ok := data.(*api.ListResponse); ok {
			enhancedResp = formatEnhancedListResponse(listResp, formDef)
		} else {
			return fmt.Errorf("invalid data type for list response")
		}
	case "single":
		if apiResp, ok := data.(*api.APIResponse); ok {
			enhancedResp = formatEnhancedSingleResponse(apiResp, formDef)
		} else {
			return fmt.Errorf("invalid data type for single response")
		}
	default:
		return fmt.Errorf("unsupported response type: %s", responseType)
	}
	
	jsonData, err := json.MarshalIndent(enhancedResp, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal enhanced JSON: %w", err)
	}
	
	fmt.Println(string(jsonData))
	return nil
}

// formatEnhancedListResponse formats a list response with enhanced metadata
func formatEnhancedListResponse(resp *api.ListResponse, formDef *parser.FormDefinition) EnhancedResponse {
	if resp.Data == nil {
		return EnhancedResponse{
			Resources: []EnhancedResource{},
			Summary: ResponseSummary{
				ResourceType: getResourceTypeFromForm(formDef),
				Count:        0,
			},
		}
	}
	
	// Convert response data to items
	var items []interface{}
	switch data := resp.Data.(type) {
	case []interface{}:
		items = data
	case map[string]interface{}:
		for _, item := range data {
			items = append(items, item)
		}
	default:
		return EnhancedResponse{
			Resources: []EnhancedResource{},
			Summary: ResponseSummary{
				ResourceType: getResourceTypeFromForm(formDef),
				Count:        0,
			},
		}
	}
	
	// Convert items to enhanced resources
	var resources []EnhancedResource
	groupCounts := make(map[string]int)
	stateDistribution := make(map[string]int)
	manageableCount := 0
	
	for _, item := range items {
		enhanced := convertToEnhancedResource(item, formDef)
		resources = append(resources, enhanced)
		
		// Count groups
		for _, group := range enhanced.Metadata.Groups {
			groupCounts[group]++
		}
		
		// Count states
		if enhanced.Metadata.State != "" {
			stateDistribution[enhanced.Metadata.State]++
		}
		
		// Count manageable resources (with connection info)
		if enhanced.Metadata.AnsibleHost != "" || enhanced.Metadata.IPAddress != "" {
			manageableCount++
		}
	}
	
	return EnhancedResponse{
		Resources:  resources,
		Total:      resp.Total,
		Page:       resp.Page,
		TotalPages: resp.TotalPages,
		Summary: ResponseSummary{
			ResourceType:      getResourceTypeFromForm(formDef),
			Count:             len(resources),
			GroupCounts:       groupCounts,
			StateDistribution: stateDistribution,
			ManageableCount:   manageableCount,
		},
	}
}

// formatEnhancedSingleResponse formats a single resource response with enhanced metadata
func formatEnhancedSingleResponse(resp *api.APIResponse, formDef *parser.FormDefinition) EnhancedResponse {
	if resp.Data == nil {
		return EnhancedResponse{
			Summary: ResponseSummary{
				ResourceType: getResourceTypeFromForm(formDef),
				Count:        0,
			},
		}
	}
	
	enhanced := convertToEnhancedResource(resp.Data, formDef)
	manageableCount := 0
	if enhanced.Metadata.AnsibleHost != "" || enhanced.Metadata.IPAddress != "" {
		manageableCount = 1
	}
	
	return EnhancedResponse{
		Resource: &enhanced,
		Summary: ResponseSummary{
			ResourceType:    getResourceTypeFromForm(formDef),
			Count:           1,
			ManageableCount: manageableCount,
		},
	}
}

// convertToEnhancedResource converts API data to enhanced resource with metadata
func convertToEnhancedResource(data interface{}, formDef *parser.FormDefinition) EnhancedResource {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return EnhancedResource{}
	}
	
	enhanced := EnhancedResource{
		Type:       getResourceTypeFromForm(formDef),
		Properties: dataMap,
		Metadata:   extractResourceMetadata(dataMap, formDef),
		Timestamp:  getCurrentTimestamp(),
	}
	
	// Extract basic identifying information
	if id, exists := dataMap["id"]; exists {
		enhanced.ID = fmt.Sprintf("%v", id)
	}
	
	// Determine name from various possible fields
	nameFields := []string{"name", "hostname", "title", "label"}
	for _, field := range nameFields {
		if value, exists := dataMap[field]; exists && value != nil {
			enhanced.Name = fmt.Sprintf("%v", value)
			break
		}
	}
	
	return enhanced
}

// extractResourceMetadata extracts Ansible-friendly metadata from resource data
func extractResourceMetadata(dataMap map[string]interface{}, formDef *parser.FormDefinition) ResourceMetadata {
	metadata := ResourceMetadata{
		Groups: []string{},
		Labels: make(map[string]string),
	}
	
	// Extract connection information
	if ip, exists := dataMap["ip_address"]; exists && ip != nil {
		ipStr := fmt.Sprintf("%v", ip)
		metadata.IPAddress = ipStr
		metadata.AnsibleHost = ipStr // Use IP as ansible_host
	}
	
	// Alternative IP field names
	ipFields := []string{"ip0", "ip", "primary_ip", "public_ip", "private_ip"}
	for _, field := range ipFields {
		if metadata.AnsibleHost == "" {
			if ip, exists := dataMap[field]; exists && ip != nil {
				ipStr := fmt.Sprintf("%v", ip)
				metadata.IPAddress = ipStr
				metadata.AnsibleHost = ipStr
				break
			}
		}
	}
	
	// Extract hostname
	if hostname, exists := dataMap["hostname"]; exists && hostname != nil {
		metadata.Hostname = fmt.Sprintf("%v", hostname)
		if metadata.AnsibleHost == "" {
			metadata.AnsibleHost = metadata.Hostname
		}
	}
	
	// Set default SSH user based on resource type
	resourceType := getResourceTypeFromForm(formDef)
	if isManageableResourceType(resourceType) {
		metadata.AnsibleUser = "root"
		metadata.AnsiblePort = 22
	}
	
	// Extract state information
	if state, exists := dataMap["state"]; exists && state != nil {
		metadata.State = fmt.Sprintf("%v", state)
	}
	
	// Extract region information
	regionFields := []string{"region", "location", "datacenter", "zone"}
	for _, field := range regionFields {
		if region, exists := dataMap[field]; exists && region != nil {
			metadata.Region = fmt.Sprintf("%v", region)
			break
		}
	}
	
	// Generate groups for Ansible inventory
	metadata.Groups = generateAnsibleGroups(dataMap, formDef, metadata)
	
	// Extract labels from common fields
	labelFields := []string{"environment", "tier", "application", "project"}
	for _, field := range labelFields {
		if value, exists := dataMap[field]; exists && value != nil {
			metadata.Labels[field] = fmt.Sprintf("%v", value)
		}
	}
	
	return metadata
}

// generateAnsibleGroups generates appropriate groups for Ansible inventory
func generateAnsibleGroups(dataMap map[string]interface{}, formDef *parser.FormDefinition, metadata ResourceMetadata) []string {
	var groups []string
	
	resourceType := getResourceTypeFromForm(formDef)
	
	// Add resource type group
	groups = append(groups, resourceType)
	
	// Add state-based group
	if metadata.State != "" {
		groups = append(groups, fmt.Sprintf("%s_%s", resourceType, metadata.State))
	}
	
	// Add region-based group
	if metadata.Region != "" {
		groups = append(groups, fmt.Sprintf("region_%s", metadata.Region))
	}
	
	// Add environment group if available
	if env, exists := dataMap["environment"]; exists && env != nil {
		groups = append(groups, fmt.Sprintf("env_%v", env))
	}
	
	// Add manageable group for resources that can be configured
	if metadata.AnsibleHost != "" {
		groups = append(groups, "manageable")
	}
	
	// Add OS-based groups for VMs/containers
	if strings.Contains(resourceType, "vm") || strings.Contains(resourceType, "lxc") {
		if os, exists := dataMap["os"]; exists && os != nil {
			groups = append(groups, fmt.Sprintf("os_%v", os))
		}
		
		// Add generic OS groups
		groups = append(groups, "servers")
		if strings.Contains(resourceType, "vm") {
			groups = append(groups, "virtual_machines")
		}
		if strings.Contains(resourceType, "lxc") {
			groups = append(groups, "containers")
		}
	}
	
	return groups
}

// Helper functions

// getResourceTypeFromForm extracts resource type from form definition
func getResourceTypeFromForm(formDef *parser.FormDefinition) string {
	if formDef == nil {
		return "unknown"
	}
	return formDef.Form.Code
}

// isManageableResourceType checks if a resource type can be managed with Ansible
func isManageableResourceType(resourceType string) bool {
	manageable := []string{"vm", "lxc", "database", "lb", "server"}
	for _, managedType := range manageable {
		if strings.Contains(resourceType, managedType) {
			return true
		}
	}
	return false
}

// getCurrentTimestamp returns current timestamp in ISO format
func getCurrentTimestamp() string {
	return fmt.Sprintf("%d", 1234567890) // Placeholder - would use time.Now() in real implementation
}