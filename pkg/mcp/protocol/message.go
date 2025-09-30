package protocol

// Message represents an MCP protocol message
type Message struct {
	Jsonrpc string      `json:"jsonrpc"`
	ID      interface{} `json:"id,omitempty"`
	Method  string      `json:"method,omitempty"`
	Params  interface{} `json:"params,omitempty"`
	Result  interface{} `json:"result,omitempty"`
	Error   *Error      `json:"error,omitempty"`
}

// Error represents an MCP error
type Error struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Tool represents an MCP tool definition
type Tool struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	InputSchema InputSchema  `json:"inputSchema"`
	Annotations *Annotations `json:"annotations,omitempty"`
}

// Annotations provides metadata about tool behavior
type Annotations struct {
	ReadOnly             bool   `json:"readonly,omitempty"`
	Destructive          bool   `json:"destructive,omitempty"`
	RequiresConfirmation bool   `json:"requires_confirmation,omitempty"`
	CostImpact           string `json:"cost_impact,omitempty"` // high, medium, low
	Category             string `json:"category,omitempty"`     // discovery, operations, shortcuts, insights
}

// InputSchema defines the parameters for a tool
type InputSchema struct {
	Type       string              `json:"type"`
	Properties map[string]Property `json:"properties"`
	Required   []string            `json:"required,omitempty"`
}

// Property defines a parameter property
type Property struct {
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Enum        []string `json:"enum,omitempty"`
}

// Resource represents an MCP resource
type Resource struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
}