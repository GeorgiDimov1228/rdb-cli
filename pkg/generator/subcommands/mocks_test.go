package subcommands

import (
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"
	"rdb-cli/pkg/validation"
)

// MockAPIClient implements the API client interface for testing
type MockAPIClient struct {
	// Method call tracking
	ListCalls   []ListCall
	GetCalls    []GetCall
	CreateCalls []CreateCall
	UpdateCalls []UpdateCall
	DeleteCalls []DeleteCall
	ActionCalls []ActionCall

	// Response configuration
	ListResponse   *api.ListResponse
	ListError      error
	GetResponse    *api.APIResponse
	GetError       error
	CreateResponse *api.APIResponse
	CreateError    error
	UpdateResponse *api.APIResponse
	UpdateError    error
	DeleteResponse *api.APIResponse
	DeleteError    error
	ActionResponse *api.APIResponse
	ActionError    error
}

type ListCall struct {
	Endpoint string
	Params   map[string]string
}

type GetCall struct {
	Endpoint string
	ID       string
}

type CreateCall struct {
	Endpoint string
	Data     map[string]interface{}
}

type UpdateCall struct {
	Endpoint string
	ID       string
	Data     map[string]interface{}
}

type DeleteCall struct {
	Endpoint string
	ID       string
}

type ActionCall struct {
	Endpoint string
	ID       string
	Action   string
	Data     map[string]interface{}
}

// API client methods
func (m *MockAPIClient) List(endpoint string, params map[string]string) (*api.ListResponse, error) {
	m.ListCalls = append(m.ListCalls, ListCall{Endpoint: endpoint, Params: params})
	return m.ListResponse, m.ListError
}

func (m *MockAPIClient) Get(endpoint string, id string) (*api.APIResponse, error) {
	m.GetCalls = append(m.GetCalls, GetCall{Endpoint: endpoint, ID: id})
	return m.GetResponse, m.GetError
}

func (m *MockAPIClient) Create(endpoint string, data map[string]interface{}) (*api.APIResponse, error) {
	m.CreateCalls = append(m.CreateCalls, CreateCall{Endpoint: endpoint, Data: data})
	return m.CreateResponse, m.CreateError
}

func (m *MockAPIClient) Update(endpoint string, id string, data map[string]interface{}) (*api.APIResponse, error) {
	m.UpdateCalls = append(m.UpdateCalls, UpdateCall{Endpoint: endpoint, ID: id, Data: data})
	return m.UpdateResponse, m.UpdateError
}

func (m *MockAPIClient) Delete(endpoint string, id string) (*api.APIResponse, error) {
	m.DeleteCalls = append(m.DeleteCalls, DeleteCall{Endpoint: endpoint, ID: id})
	return m.DeleteResponse, m.DeleteError
}

func (m *MockAPIClient) Action(endpoint string, id string, action string, data map[string]interface{}) (*api.APIResponse, error) {
	m.ActionCalls = append(m.ActionCalls, ActionCall{Endpoint: endpoint, ID: id, Action: action, Data: data})
	return m.ActionResponse, m.ActionError
}

func (m *MockAPIClient) PostRequest(endpoint string, data map[string]interface{}) (*api.APIResponse, error) {
	// For simplicity, treat PostRequest as a Create call
	return m.Create(endpoint, data)
}

// MockValidator implements validation interface for testing
type MockValidator struct {
	ValidateResult *validation.ValidationResult
	ValidateError  error
	ValidateCalls  []ValidateCall
}

type ValidateCall struct {
	Data map[string]interface{}
}

func (m *MockValidator) Validate(data map[string]interface{}) (*validation.ValidationResult, error) {
	m.ValidateCalls = append(m.ValidateCalls, ValidateCall{Data: data})
	return m.ValidateResult, m.ValidateError
}

func (m *MockValidator) ValidateCreateData(data map[string]interface{}) *validation.ValidationResult {
	m.ValidateCalls = append(m.ValidateCalls, ValidateCall{Data: data})
	if m.ValidateResult != nil {
		return m.ValidateResult
	}
	return createValidValidationResult()
}

// MockFormatter implements formatting interface for testing
type MockFormatter struct {
	FormatListCalls   []FormatListCall
	FormatSingleCalls []FormatSingleCall
	FormatListError   error
	FormatSingleError error
}

type FormatListCall struct {
	Response *api.ListResponse
	FormDef  *parser.FormDefinition
	Format   string
}

type FormatSingleCall struct {
	Response *api.APIResponse
	FormDef  *parser.FormDefinition
	Format   string
}

func (m *MockFormatter) FormatList(resp *api.ListResponse, formDef *parser.FormDefinition, format string) error {
	m.FormatListCalls = append(m.FormatListCalls, FormatListCall{Response: resp, FormDef: formDef, Format: format})
	return m.FormatListError
}

func (m *MockFormatter) FormatSingle(resp *api.APIResponse, formDef *parser.FormDefinition, format string) error {
	m.FormatSingleCalls = append(m.FormatSingleCalls, FormatSingleCall{Response: resp, FormDef: formDef, Format: format})
	return m.FormatSingleError
}

// MockModule implements module interface for testing
type MockModule struct {
	EndpointResponse string
	EndpointCalls    []EndpointCall
}

type EndpointCall struct {
	FormName string
}

func (m *MockModule) GetAPIEndpoint(formName string) string {
	m.EndpointCalls = append(m.EndpointCalls, EndpointCall{FormName: formName})
	return m.EndpointResponse
}

// Create interface wrappers for testing
type APIClientInterface interface {
	Create(endpoint string, data map[string]interface{}) (*api.APIResponse, error)
	List(endpoint string, params map[string]string) (*api.ListResponse, error)
	Get(endpoint string, id string) (*api.APIResponse, error)
	Update(endpoint string, id string, data map[string]interface{}) (*api.APIResponse, error)
	Delete(endpoint string, id string) (*api.APIResponse, error)
	Action(endpoint string, id string, action string, data map[string]interface{}) (*api.APIResponse, error)
}

type ModuleInterface interface {
	GetAPIEndpoint(formName string) string
}

// MockBaseGenerator for testing - contains mock dependencies
type MockBaseGenerator struct {
	MockAPIClient *MockAPIClient
	MockModule    *MockModule
	MockValidator *MockValidator
}

func NewMockBaseGenerator() *MockBaseGenerator {
	return &MockBaseGenerator{
		MockAPIClient: &MockAPIClient{},
		MockModule:    &MockModule{},
		MockValidator: &MockValidator{},
	}
}

// Test helpers
func createMockFormDefinition() *parser.FormDefinition {
	return &parser.FormDefinition{
		Form: parser.FormInfo{
			Code: "test_resource",
		},
		Item: parser.ItemInfo{
			Code: "test_resource",
		},
		EditFields: map[string]parser.Field{
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
			"description": {
				Code:  "description",
				Title: "Description",
				Type:  "text",
			},
			"status": {
				Code:  "status",
				Title: "Status",
				Type:  "select",
			},
		},
		ListFields: map[string]parser.Field{
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
			"status": {
				Code:  "status",
				Title: "Status",
				Type:  "select",
			},
		},
		ViewFields: map[string]parser.Field{
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
			"description": {
				Code:  "description",
				Title: "Description",
				Type:  "text",
			},
			"status": {
				Code:  "status",
				Title: "Status",
				Type:  "select",
			},
		},
		FilterFields: map[string]parser.Field{
			"name": {
				Code:  "name",
				Title: "Name",
				Type:  "text",
			},
			"status": {
				Code:  "status",
				Title: "Status",
				Type:  "select",
			},
		},
		Actions: map[string]parser.Action{
			"start": {
				Code:  "start",
				Title: "Start",
				Type:  "action",
			},
			"stop": {
				Code:  "stop",
				Title: "Stop",
				Type:  "action",
			},
		},
	}
}

func createSuccessAPIResponse() *api.APIResponse {
	return &api.APIResponse{
		Data: map[string]interface{}{
			"id":          "123",
			"name":        "test-resource",
			"description": "Test description",
			"status":      "active",
		},
		Message: "Success",
	}
}

func createSuccessListResponse() *api.ListResponse {
	return &api.ListResponse{
		Data: []interface{}{
			map[string]interface{}{
				"id":          "123",
				"name":        "test-resource-1",
				"description": "Test description 1",
				"status":      "active",
			},
			map[string]interface{}{
				"id":          "124",
				"name":        "test-resource-2",
				"description": "Test description 2",
				"status":      "inactive",
			},
		},
		Total:      2,
		Page:       1,
		PerPage:    10,
		TotalPages: 1,
		Message:    "Success",
	}
}

func createValidValidationResult() *validation.ValidationResult {
	return &validation.ValidationResult{
		Valid:  true,
		Errors: []validation.ValidationError{},
	}
}

func createInvalidValidationResult() *validation.ValidationResult {
	return &validation.ValidationResult{
		Valid: false,
		Errors: []validation.ValidationError{
			{Field: "name", Message: "Name is required", Value: ""},
		},
	}
}