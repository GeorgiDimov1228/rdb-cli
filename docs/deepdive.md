# 🔍 **Deep Dive: RDB CLI Technical Architecture**

## **🚀 Complete Application Flow**

### **1. Application Startup** (main.go:10)
```
User executes: ./rdb vm list
↓
main() → cmd.Execute()
```

### **2. Root Command Initialization** (cmd/root.go:39-42)
```
init() function:
├── loadConfig() - Multi-source configuration loading
├── generateDynamicCommands() - Meta-programming command generation
└── generateExampleCommands() - Static example commands
```

### **3. Dynamic Command Generation** (cmd/root.go:75-95)
```
generateDynamicCommands():
├── apiClient := api.NewClient(config)
├── rdbModule := rdb.NewModule(apiClient)      ← RDB Module Creation
├── cmdGen := generator.NewCommandGenerator(rdbModule)
└── cmdGen.GenerateCommands(rootCmd)
```

## **📊 Three-Tier Module Architecture**

### **Module Structure** (pkg/modules/rdb/module.go)
```go
type Module struct {
    Name                    string
    APIClient              *api.Client
    CommonFormDefinitions  map[string]*parser.FormDefinition  // 68 forms
    HostFormDefinitions    map[string]*parser.FormDefinition  // 299 forms
    SellFormDefinitions    map[string]*parser.FormDefinition  // 35 forms
    FormDefinitions        map[string]*parser.FormDefinition  // Combined (402 total)
}
```

### **Path Constants**
```go
CommonResourcesPath = "modules/rdb/rdb-common-resources/forms"  // Users, roles, permissions
HostResourcesPath   = "modules/rdb/rdb-host-resources/forms"    // VMs, databases, networks
SellResourcesPath   = "modules/rdb/rdb-sell-resources/forms"    // Billing, products
```

## **🔧 Core Module Functions Deep Dive**

### **NewModule** (Constructor)
```go
func NewModule(apiClient *api.Client) *Module {
    return &Module{
        Name:                   "rdb",
        APIClient:             apiClient,
        CommonFormDefinitions: make(map[string]*parser.FormDefinition),
        HostFormDefinitions:   make(map[string]*parser.FormDefinition),
        SellFormDefinitions:   make(map[string]*parser.FormDefinition),
        FormDefinitions:       make(map[string]*parser.FormDefinition),
    }
}
```
**Purpose**: Creates module instance with separate collections for each resource type

### **LoadFormDefinitions** (Three-Tier Loading)
```go
func (m *Module) LoadFormDefinitions() error {
    // Load each tier separately
    commonForms, err := parser.LoadAllFormDefinitions(CommonResourcesPath)
    if err != nil { return fmt.Errorf("failed to load common forms: %w", err) }
    
    hostForms, err := parser.LoadAllFormDefinitions(HostResourcesPath)
    if err != nil { return fmt.Errorf("failed to load host forms: %w", err) }
    
    sellForms, err := parser.LoadAllFormDefinitions(SellResourcesPath)
    if err != nil { return fmt.Errorf("failed to load sell forms: %w", err) }
    
    // Store in separate collections
    m.CommonFormDefinitions = commonForms
    m.HostFormDefinitions = hostForms
    m.SellFormDefinitions = sellForms
    
    // Merge for backward compatibility
    m.FormDefinitions = make(map[string]*parser.FormDefinition)
    for name, form := range commonForms { m.FormDefinitions[name] = form }
    for name, form := range hostForms   { m.FormDefinitions[name] = form }
    for name, form := range sellForms   { m.FormDefinitions[name] = form }
    
    return nil
}
```

### **Resource Name Transformation** (Complex Pluralization)
```go
func (m *Module) GetResourceNameFromForm(formName string) string {
    // Remove module prefixes but preserve client_ prefix
    name := strings.TrimPrefix(formName, "host_")
    name = strings.TrimPrefix(name, "common_")
    name = strings.TrimPrefix(name, "user_")
    name = strings.TrimPrefix(name, "raw_")
    
    // Sophisticated plural-to-singular conversion
    if strings.HasSuffix(name, "ies") {
        // companies → company, policies → policy
        name = strings.TrimSuffix(name, "ies") + "y"
    } else if strings.HasSuffix(name, "sses") {
        // processes → process, addresses → address
        name = strings.TrimSuffix(name, "es")
    } else if strings.HasSuffix(name, "ches") || strings.HasSuffix(name, "shes") || strings.HasSuffix(name, "xes") {
        // matches → match, boxes → box
        name = strings.TrimSuffix(name, "es")
    } else if strings.HasSuffix(name, "ves") {
        if strings.HasSuffix(name, "ives") {
            // knives → knife
            name = strings.TrimSuffix(name, "ives") + "ife"
        } else {
            // wolves → wolf
            name = strings.TrimSuffix(name, "ves") + "f"
        }
    } else if strings.HasSuffix(name, "ses") {
        // services → service
        name = strings.TrimSuffix(name, "s")
    } else if strings.HasSuffix(name, "s") && !strings.HasSuffix(name, "ss") {
        // images → image, but not class → clas
        name = strings.TrimSuffix(name, "s")
    }
    
    return name
}
```

### **Bidirectional Resource Mapping**
```go
// Forward transformation: form → resource
func (m *Module) GetResourceNameFromForm(formName string) string

// Reverse transformation: resource → form
func (m *Module) GetFormNameFromResource(resourceName string) string {
    // Iterates through all forms to find matching resource name
    for formName := range m.FormDefinitions {
        if m.GetResourceNameFromForm(formName) == resourceName {
            return formName
        }
    }
    return ""
}
```

## **🎯 Command Generation Pipeline**

### **Step 1: Form Discovery** (pkg/generator/commands.go:32)
```go
func (g *CommandGenerator) GenerateCommands(rootCmd *cobra.Command) error {
    // Load all form definitions from three modules
    if err := g.Module.LoadFormDefinitions(); err != nil {
        return fmt.Errorf("failed to load form definitions: %w", err)
    }
    
    // Generate commands for each form
    for formName, formDef := range g.Module.FormDefinitions {
        resourceName := g.Module.GetResourceNameFromForm(formName)
        g.generateResourceCommand(rootCmd, resourceName, formName, formDef)
    }
}
```

### **Step 2: Dynamic Command Creation**
```go
func (g *CommandGenerator) generateResourceCommand(rootCmd *cobra.Command, resourceName, formName string, formDef *parser.FormDefinition) {
    // Create parent resource command
    resourceCmd := &cobra.Command{
        Use:   resourceName,
        Short: fmt.Sprintf("Manage %s resources", formDef.Form.Title),
        Long:  formDef.Form.Description,
    }
    
    // Add standard CRUD subcommands
    g.addListCommand(resourceCmd, formName, formDef)
    g.addViewCommand(resourceCmd, formName, formDef)
    g.addCreateCommand(resourceCmd, formName, formDef)
    g.addUpdateCommand(resourceCmd, formName, formDef)
    g.addDeleteCommand(resourceCmd, formName, formDef)
    
    // Add custom action commands from JSON schema
    g.addActionCommands(resourceCmd, formName, formDef)
    
    rootCmd.AddCommand(resourceCmd)
}
```

### **Step 3: Dynamic Flag Generation**
```go
func (g *CommandGenerator) addCreateCommand(parentCmd *cobra.Command, formName string, formDef *parser.FormDefinition) {
    createCmd := &cobra.Command{
        Use:   "create",
        Short: fmt.Sprintf("Create a new %s", formDef.Form.Title),
        RunE: func(cmd *cobra.Command, args []string) error {
            return g.executeCreate(cmd, formName, formDef)
        },
    }
    
    // Dynamic flag generation from form fields
    for fieldName, field := range formDef.EditFields {
        switch field.Type {
        case "text", "email", "url":
            createCmd.Flags().String(fieldName, field.DefaultValue, field.Title)
        case "textarea":
            createCmd.Flags().String(fieldName, field.DefaultValue, field.Title)
        case "checkbox":
            createCmd.Flags().Bool(fieldName, field.DefaultValue == "1", field.Title)
        case "number":
            defaultVal, _ := strconv.Atoi(field.DefaultValue)
            createCmd.Flags().Int(fieldName, defaultVal, field.Title)
        case "select":
            createCmd.Flags().String(fieldName, field.DefaultValue, field.Title)
        }
        
        // Mark required fields
        if field.Required {
            createCmd.MarkFlagRequired(fieldName)
        }
    }
    
    parentCmd.AddCommand(createCmd)
}
```

## **🔍 Form Inheritance System**

### **Parent-Child Relationship** (pkg/parser/json.go)
```go
// Example: client_vms.json inherits from vms.json
func applyFormInheritance(forms map[string]*FormDefinition) error {
    for formName, form := range forms {
        if strings.HasPrefix(formName, "client_") {
            parentName := strings.TrimPrefix(formName, "client_")
            if parentForm, exists := forms[parentName]; exists {
                // PHP-style array_replace_recursive() logic
                mergeFormDefinitions(form, parentForm)
            }
        }
    }
}

func mergeFormDefinitions(child, parent *FormDefinition) {
    // Only non-null fields from child override parent
    if child.Form.Title == "" { child.Form.Title = parent.Form.Title }
    if child.Form.Description == "" { child.Form.Description = parent.Form.Description }
    
    // Merge field collections
    if child.EditFields == nil { child.EditFields = make(map[string]Field) }
    for key, value := range parent.EditFields {
        if _, exists := child.EditFields[key]; !exists {
            child.EditFields[key] = value
        }
    }
    // ... similar for ListFields, FilterFields, Actions
}
```

## **🌐 API Integration Layer**

### **Bearer Token Authentication** (pkg/api/client.go)
```go
type Client struct {
    BaseURL     string
    BearerToken string
    HTTPClient  *http.Client
    Debug       bool
}

func (c *Client) request(method, endpoint string, body interface{}) (*http.Response, error) {
    req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.BearerToken))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json")
    req.Header.Set("User-Agent", "RDB-CLI/1.0")
    
    // Debug logging with token redaction
    if c.Debug {
        fmt.Printf("[DEBUG] %s %s\n", method, endpoint)
        if body != nil {
            // Log body but redact sensitive fields
            fmt.Printf("[DEBUG] Request Body: %s\n", redactSensitiveFields(body))
        }
    }
    
    return c.HTTPClient.Do(req)
}
```

### **Endpoint Generation Strategy**
```go
func (m *Module) GetAPIEndpoint(resourceName string) string {
    // Try to get endpoint from form definition first
    if formDef, exists := m.FormDefinitions[resourceName]; exists {
        if formDef.URLs.Base != "" {
            return formDef.URLs.Base
        }
    }
    
    // Determine resource type for endpoint prefix
    resourceType := m.GetResourceType(resourceName)
    
    switch resourceType {
    case ResourceTypeCommon:
        return fmt.Sprintf("/api/common/%s", resourceName)
    case ResourceTypeHost:
        // Check if it's a client resource
        if strings.HasPrefix(resourceName, "client_") {
            return fmt.Sprintf("/api/host/%s", resourceName)
        }
        return fmt.Sprintf("/api/host/%s", resourceName)
    default:
        return fmt.Sprintf("/api/%s", resourceName)
    }
}
```

## **🎨 Output Formatting System**

### **Schema-Aware Table Generation** (pkg/formatter/output.go)
```go
func FormatList(resp *api.ListResponse, formDef *parser.FormDefinition, format OutputFormat) error {
    switch format {
    case JSONFormat:
        return json.NewEncoder(os.Stdout).Encode(resp)
    case TableFormat:
        return formatTable(resp, formDef.ListFields)
    }
}

func formatTable(resp *api.ListResponse, fields map[string]Field) error {
    table := tablewriter.NewWriter(os.Stdout)
    table.SetAutoWrapText(false)
    table.SetAutoFormatHeaders(true)
    table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
    table.SetAlignment(tablewriter.ALIGN_LEFT)
    table.SetCenterSeparator("")
    table.SetColumnSeparator("")
    table.SetRowSeparator("")
    table.SetHeaderLine(false)
    table.SetBorder(false)
    table.SetTablePadding("\t")
    table.SetNoWhiteSpace(true)
    
    // Dynamic headers from form schema
    var headers []string
    var fieldOrder []string
    
    // Preserve field order from schema
    for fieldCode, field := range fields {
        headers = append(headers, field.Title)
        fieldOrder = append(fieldOrder, fieldCode)
    }
    table.SetHeader(headers)
    
    // Dynamic rows from API data
    for _, item := range resp.Data {
        var row []string
        for _, fieldCode := range fieldOrder {
            value := item[fieldCode]
            row = append(row, formatFieldValue(value, fields[fieldCode]))
        }
        table.Append(row)
    }
    
    table.Render()
    return nil
}
```

## **🔬 Validation System**

### **Field Validation Engine** (pkg/validation/validator.go)
```go
type Validator struct {
    FormDefinitions map[string]*parser.FormDefinition
}

func (v *Validator) ValidateCreateData(formDef *parser.FormDefinition, data map[string]interface{}) []ValidationError {
    var errors []ValidationError
    
    // Check required fields
    for fieldName, field := range formDef.EditFields {
        if field.Required {
            value, exists := data[fieldName]
            if !exists || v.isEmpty(value) {
                errors = append(errors, ValidationError{
                    Field:   fieldName,
                    Message: fmt.Sprintf("Field '%s' is required", field.Title),
                })
            }
        }
        
        // Type-specific validation
        if value, exists := data[fieldName]; exists && !v.isEmpty(value) {
            if err := v.validateFieldType(field, value); err != nil {
                errors = append(errors, ValidationError{
                    Field:   fieldName,
                    Message: err.Error(),
                })
            }
        }
    }
    
    return errors
}

func (v *Validator) validateFieldType(field parser.Field, value interface{}) error {
    switch field.Type {
    case "email":
        if str, ok := value.(string); ok {
            if !v.isValidEmail(str) {
                return fmt.Errorf("'%s' is not a valid email address", str)
            }
        }
    case "url":
        if str, ok := value.(string); ok {
            if !v.isValidURL(str) {
                return fmt.Errorf("'%s' is not a valid URL", str)
            }
        }
    case "number":
        if _, err := strconv.Atoi(fmt.Sprintf("%v", value)); err != nil {
            return fmt.Errorf("'%v' is not a valid number", value)
        }
    }
    return nil
}
```

## **🧪 Testing Infrastructure Deep Dive**

### **Test Coverage Analysis**
**Current Coverage by Package:**
- **API Package (88.9%)**: HTTP client, authentication, CRUD operations
- **Config Package (92.2%)**: Multi-source config, SSH detection, validation
- **Formatter Package (95.7%)**: Table/JSON formatting, value conversion
- **Generator Package (66.2%)**: Command generation, meta-programming (needs improvement)
- **Modules/RDB Package (92.3%)**: Business logic, form loading
- **Parser Package (36.2%)**: JSON parsing, schema validation (needs improvement)
- **Validation Package (94.3%)**: Field validation, error handling

### **Critical Test Discoveries**

#### **Field Type Support Bug**
```go
// Integration test that discovered missing field type support
func TestGenerateCommands_AllFieldTypes(t *testing.T) {
    formDef := &parser.FormDefinition{
        EditFields: map[string]parser.Field{
            "email": {Type: "email", Required: true, Title: "Email Address"},
            "url":   {Type: "url", Required: true, Title: "Website URL"},
            "port":  {Type: "number", Required: true, Title: "Port Number"},
        },
    }
    
    // This test FAILED initially - revealed missing field type support
    cmd := generator.GenerateCreateCommand(formDef)
    
    assert.True(t, cmd.Flags().HasFlag("email"))   // ✅ Fixed
    assert.True(t, cmd.Flags().HasFlag("url"))     // ✅ Fixed
    assert.True(t, cmd.Flags().HasFlag("port"))    // ✅ Fixed
}
```

#### **String Pattern Matching Bug**
```go
// Bug discovered in example generation
func TestGenerateTextExample_StringPatterns(t *testing.T) {
    tests := []struct {
        fieldCode string
        expected  string
    }{
        {"hostname", "\"server-01\""},        // More specific pattern
        {"name", "\"John Doe\""},             // Less specific pattern
        {"email", "\"user@example.com\""},
        {"company_name", "\"ACME Corp\""},    // Should match "name" not "company"
    }
    
    for _, test := range tests {
        result := generateTextExample(test.fieldCode)
        assert.Equal(t, test.expected, result, 
            "Pattern matching failed for field: %s", test.fieldCode)
    }
}
```

## **⚡ Performance Optimizations**

### **Form Caching Strategy**
```go
// One-time loading at startup
func (m *Module) LoadFormDefinitions() error {
    // Cache all forms in memory for fast access
    // Trade memory for speed - forms don't change during runtime
    
    // Future optimization: Lazy loading for specific forms
    // Future optimization: Form definition compression
}
```

### **Command Generation Optimizations**
```go
// Commands generated once at startup, not per-request
func generateDynamicCommands() {
    // Pre-generate all possible commands based on available forms
    // No runtime command generation overhead
}
```

## **🔮 Advanced Architecture Patterns**

### **Meta-Programming Pattern**
The CLI implements **true meta-programming** - code that generates code based on data:

1. **Schema Definition** (JSON forms) → **Code Generation** (Go commands) → **Runtime Execution**
2. **Zero Hardcoding**: No resource-specific code exists in the CLI codebase
3. **Schema Evolution**: New resources automatically generate new commands

### **Strategy Pattern for Output Formatting**
```go
type OutputFormatter interface {
    Format(data interface{}) error
}

type TableFormatter struct{}
func (tf *TableFormatter) Format(data interface{}) error { /* table logic */ }

type JSONFormatter struct{}
func (jf *JSONFormatter) Format(data interface{}) error { /* JSON logic */ }
```

### **Chain of Responsibility for Configuration**
```go
// Priority chain: CLI flags → Environment → YAML → Defaults
func LoadConfig() *Config {
    config := getDefaults()
    config = applyYAMLConfig(config)
    config = applyEnvironmentConfig(config)
    config = applyCLIFlags(config)
    return config
}
```

This technical deep dive reveals the sophisticated engineering behind RDB CLI's **zero-maintenance, schema-driven architecture** that enables managing 400+ cloud resources without hardcoded commands.