package interactive

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"
)

// APIClientInterface defines the interface needed by the interactive package
type APIClientInterface interface {
	List(endpoint string, params map[string]string) (*api.ListResponse, error)
}

// MockAPIClient provides a mock implementation of the API client for testing
type MockAPIClient struct {
	ListResponse *api.ListResponse
	ListError    error
	CallLog      []MockAPICall
}

// MockAPICall records API calls for verification
type MockAPICall struct {
	Method   string
	Endpoint string
	Params   map[string]string
}

// List implements the api.Client interface for testing
func (m *MockAPIClient) List(endpoint string, params map[string]string) (*api.ListResponse, error) {
	// Record the call
	m.CallLog = append(m.CallLog, MockAPICall{
		Method:   "LIST",
		Endpoint: endpoint,
		Params:   params,
	})

	if m.ListError != nil {
		return nil, m.ListError
	}

	if m.ListResponse != nil {
		return m.ListResponse, nil
	}

	// Default empty response
	return &api.ListResponse{
		Data: []interface{}{},
	}, nil
}

// NewMockAPIClient creates a new mock API client
func NewMockAPIClient() *MockAPIClient {
	return &MockAPIClient{
		CallLog: make([]MockAPICall, 0),
	}
}

// SetListResponse sets the response for List calls
func (m *MockAPIClient) SetListResponse(response *api.ListResponse) {
	m.ListResponse = response
}

// SetListError sets an error for List calls
func (m *MockAPIClient) SetListError(err error) {
	m.ListError = err
}

// GetLastCall returns the most recent API call
func (m *MockAPIClient) GetLastCall() *MockAPICall {
	if len(m.CallLog) == 0 {
		return nil
	}
	return &m.CallLog[len(m.CallLog)-1]
}

// ClearCallLog clears the call history
func (m *MockAPIClient) ClearCallLog() {
	m.CallLog = make([]MockAPICall, 0)
}

// TestFormDefinitionBuilder helps create form definitions for testing
type TestFormDefinitionBuilder struct {
	formDef *parser.FormDefinition
}

// NewTestFormDefinition creates a new form definition builder
func NewTestFormDefinition() *TestFormDefinitionBuilder {
	return &TestFormDefinitionBuilder{
		formDef: &parser.FormDefinition{
			Form: parser.FormInfo{
				Title: "Test Form",
			},
			Item: parser.ItemInfo{
				Title: "Test Item",
			},
			EditFields: make(map[string]parser.Field),
		},
	}
}

// WithTitle sets the form and item titles
func (b *TestFormDefinitionBuilder) WithTitle(formTitle, itemTitle string) *TestFormDefinitionBuilder {
	b.formDef.Form.Title = formTitle
	b.formDef.Item.Title = itemTitle
	return b
}

// AddField adds a field to the form definition
func (b *TestFormDefinitionBuilder) AddField(field parser.Field) *TestFormDefinitionBuilder {
	b.formDef.EditFields[field.Code] = field
	return b
}

// AddTextField adds a text field
func (b *TestFormDefinitionBuilder) AddTextField(code, title, validation string) *TestFormDefinitionBuilder {
	field := parser.Field{
		Code:       code,
		Title:      title,
		Type:       "text",
		Validation: validation,
	}
	return b.AddField(field)
}

// AddSelectField adds a select field
func (b *TestFormDefinitionBuilder) AddSelectField(code, title, validation, initFunction, initHelper string) *TestFormDefinitionBuilder {
	field := parser.Field{
		Code:         code,
		Title:        title,
		Type:         "select",
		Validation:   validation,
		InitFunction: initFunction,
		InitHelper:   initHelper,
	}
	return b.AddField(field)
}

// AddDependentSelectField adds a dependent select field
func (b *TestFormDefinitionBuilder) AddDependentSelectField(code, title, validation string) *TestFormDefinitionBuilder {
	field := parser.Field{
		Code:       code,
		Title:      title,
		Type:       "dependentselect",
		Validation: validation,
	}
	return b.AddField(field)
}

// AddCheckboxField adds a checkbox field
func (b *TestFormDefinitionBuilder) AddCheckboxField(code, title, validation string) *TestFormDefinitionBuilder {
	field := parser.Field{
		Code:       code,
		Title:      title,
		Type:       "checkbox",
		Validation: validation,
	}
	return b.AddField(field)
}

// AddNumberField adds a number field
func (b *TestFormDefinitionBuilder) AddNumberField(code, title, validation string) *TestFormDefinitionBuilder {
	field := parser.Field{
		Code:       code,
		Title:      title,
		Type:       "number",
		Validation: validation,
	}
	return b.AddField(field)
}

// WithDependency adds dependency relationship between fields
func (b *TestFormDefinitionBuilder) WithDependency(parentCode, dependentCode, dependentFunction, dependentHelper string) *TestFormDefinitionBuilder {
	if field, exists := b.formDef.EditFields[parentCode]; exists {
		field.DependentCode = dependentCode
		field.DependentFunction = dependentFunction
		field.DependentHelper = dependentHelper
		b.formDef.EditFields[parentCode] = field
	}
	return b
}

// WithDependency2 adds secondary dependency relationship
func (b *TestFormDefinitionBuilder) WithDependency2(parentCode, dependentCode2, dependentFunction2, dependentHelper2 string) *TestFormDefinitionBuilder {
	if field, exists := b.formDef.EditFields[parentCode]; exists {
		field.DependentCode2 = dependentCode2
		field.DependentFunction2 = dependentFunction2
		field.DependentHelper2 = dependentHelper2
		b.formDef.EditFields[parentCode] = field
	}
	return b
}

// Build returns the constructed form definition
func (b *TestFormDefinitionBuilder) Build() *parser.FormDefinition {
	return b.formDef
}

// NewMockPrompter creates a prompter with mock API client and simulated input  
func NewMockPrompter(mockClient *MockAPIClient, inputString string) *Prompter {
	// We'll manually create the prompter and inject the mock afterward
	prompter := &Prompter{
		reader: bufio.NewReader(strings.NewReader(inputString)),
	}
	
	// Manually set the mock options fetcher (will be used in tests directly)
	return prompter
}

// MockOptionsFetcher provides a mock implementation of options fetching
type MockOptionsFetcher struct {
	mockClient *MockAPIClient
}

// FetchOptions implements the same logic as OptionsFetcher but uses mock client
func (m *MockOptionsFetcher) FetchOptions(field parser.Field) ([]Option, error) {
	if field.InitFunction == "" || field.InitHelper == "" {
		return nil, fmt.Errorf("field %s does not have init configuration", field.Code)
	}

	endpoint := m.buildEndpoint(field.InitFunction, field.InitHelper)
	if endpoint == "" {
		return nil, fmt.Errorf("could not determine endpoint for function %s, helper %s", field.InitFunction, field.InitHelper)
	}

	params := map[string]string{
		"limit": "0",
		"raw":   "1",
	}

	resp, err := m.mockClient.List(endpoint, params)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch options from %s: %w", endpoint, err)
	}

	data, ok := resp.Data.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected data format from API")
	}
	return m.parseAPIResponse(data)
}

// buildEndpoint replicates the same logic as the real OptionsFetcher
func (m *MockOptionsFetcher) buildEndpoint(initFunction, initHelper string) string {
	var basePath string
	switch initHelper {
	case "host":
		basePath = "/host"
	case "common":
		basePath = "/common"
	case "sell":
		basePath = "/sell"
	default:
		return ""
	}

	resourceName := m.extractResourceName(initFunction)
	if resourceName == "" {
		return ""
	}

	return basePath + "/" + resourceName
}

// extractResourceName replicates the same logic as the real OptionsFetcher
func (m *MockOptionsFetcher) extractResourceName(initFunction string) string {
	if !strings.HasPrefix(initFunction, "load") || !strings.HasSuffix(initFunction, "Options") {
		return ""
	}

	middle := strings.TrimPrefix(initFunction, "load")
	middle = strings.TrimSuffix(middle, "Options")

	// If middle is empty, it's invalid (like "loadOptions")
	if middle == "" {
		return ""
	}

	snakeCased := m.camelToSnake(middle)

	// Additional validation - must not result in invalid resource names
	if snakeCased == "" || strings.Contains(snakeCased, "without") {
		return ""
	}

	if strings.HasSuffix(snakeCased, "y") && !strings.HasSuffix(snakeCased, "ey") {
		return strings.TrimSuffix(snakeCased, "y") + "ies"
	} else if strings.HasSuffix(snakeCased, "s") || strings.HasSuffix(snakeCased, "x") || strings.HasSuffix(snakeCased, "ch") || strings.HasSuffix(snakeCased, "sh") {
		return snakeCased + "es"
	} else {
		return snakeCased + "s"
	}
}

// camelToSnake converts CamelCase to snake_case
func (m *MockOptionsFetcher) camelToSnake(str string) string {
	var result []rune

	for i, r := range str {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result = append(result, '_')
		}
		result = append(result, r)
	}

	return strings.ToLower(string(result))
}

// parseAPIResponse replicates the same logic as the real OptionsFetcher
func (m *MockOptionsFetcher) parseAPIResponse(data []interface{}) ([]Option, error) {
	var options []Option

	for _, item := range data {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		option := Option{}

		if id, exists := itemMap["id"]; exists {
			option.ID = fmt.Sprintf("%v", id)
		}

		if code, exists := itemMap["code"]; exists {
			option.Code = fmt.Sprintf("%v", code)
		}

		if title, exists := itemMap["title"]; exists {
			option.Name = fmt.Sprintf("%v", title)
		} else if name, exists := itemMap["name"]; exists {
			option.Name = fmt.Sprintf("%v", name)
		}

		if option.ID != "" {
			options = append(options, option)
		}
	}

	return options, nil
}

// resolveUserInput replicates the same logic as the real OptionsFetcher
func (m *MockOptionsFetcher) resolveUserInput(input string, options []Option) *Option {
	// Try parsing as number (1-based index)
	if num, err := strconv.Atoi(input); err == nil {
		if num >= 1 && num <= len(options) {
			return &options[num-1]
		}
	}
	
	inputLower := strings.ToLower(input)
	
	// Try exact match with Code only (no longer accept ID)
	for _, option := range options {
		if strings.EqualFold(option.Code, input) {
			return &option
		}
	}
	
	// Try exact match with name
	for _, option := range options {
		if strings.EqualFold(option.Name, input) {
			return &option
		}
	}
	
	// Try partial match with name
	for _, option := range options {
		if strings.Contains(strings.ToLower(option.Name), inputLower) {
			return &option
		}
	}
	
	// No match found
	return nil
}

// CreateTestAPIResponse creates a test API response with the given data
func CreateTestAPIResponse(data []interface{}) *api.ListResponse {
	return &api.ListResponse{
		Data: data,
	}
}

// CreateTestOption creates a test option for API responses
func CreateTestOption(id interface{}, code, title string) map[string]interface{} {
	return map[string]interface{}{
		"id":    id,
		"code":  code,
		"title": title,
	}
}

// CreateVMFormDefinition creates a realistic VM form definition for testing
func CreateVMFormDefinition() *parser.FormDefinition {
	return NewTestFormDefinition().
		WithTitle("Virtual Machines", "Virtual Machine").
		AddTextField("hostname", "Host Name", "required").
		AddSelectField("ssh_key_id", "SSH Key", "required", "loadSshKeyOptions", "host").
		AddSelectField("cloud_provider_id", "Cloud Provider", "required", "loadCloudProviderOptions", "host").
		AddDependentSelectField("cloud_region_id", "Cloud Region", "required").
		AddDependentSelectField("dc_id", "Data Center", "required").
		AddSelectField("vm_image_id", "VM Image", "required", "loadVmImageOptions", "host").
		AddSelectField("product_group_id", "Product Group", "required", "loadProductGroupOptions", "sell").
		AddDependentSelectField("product_id", "Product", "required").
		AddCheckboxField("active", "Active", "").
		AddNumberField("ram", "RAM", "").
		WithDependency("cloud_provider_id", "cloud_region_id", "loadCloudRegionOptions", "host").
		WithDependency2("cloud_provider_id", "dc_id", "loadDcOptions", "host").
		WithDependency("cloud_region_id", "dc_id", "loadDcOptions", "host").
		WithDependency("product_group_id", "product_id", "loadProductOptions", "sell").
		Build()
}