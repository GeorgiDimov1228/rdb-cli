package export

import (
	"rdb-cli/pkg/parser"
)

// ExportFormat represents the target format for export
type ExportFormat string

const (
	TerraformFormat ExportFormat = "terraform"
	AnsibleFormat   ExportFormat = "ansible"
	JSONFormat      ExportFormat = "json"
	YAMLFormat      ExportFormat = "yaml"
)

// ExportOptions contains configuration for export operations
type ExportOptions struct {
	Format      ExportFormat `json:"format"`
	OutputDir   string       `json:"output_dir,omitempty"`
	OutputFile  string       `json:"output_file,omitempty"`
	IncludeAll  bool         `json:"include_all"`
	DryRun      bool         `json:"dry_run"`
	GroupByType bool         `json:"group_by_type"`
}

// ResourceExport represents a resource prepared for export
type ResourceExport struct {
	ID           string                 `json:"id"`
	Type         string                 `json:"type"`
	Name         string                 `json:"name"`
	Properties   map[string]interface{} `json:"properties"`
	Dependencies []string               `json:"dependencies,omitempty"`
	Metadata     ResourceMetadata       `json:"metadata"`
}

// ResourceMetadata contains additional information useful for automation tools
type ResourceMetadata struct {
	// Connection information for Ansible
	IPAddress    string `json:"ip_address,omitempty"`
	Hostname     string `json:"hostname,omitempty"`
	SSHUser      string `json:"ssh_user,omitempty"`
	SSHPort      int    `json:"ssh_port,omitempty"`
	
	// Grouping information
	Groups       []string          `json:"groups,omitempty"`
	Labels       map[string]string `json:"labels,omitempty"`
	
	// State information
	State        string `json:"state,omitempty"`
	Region       string `json:"region,omitempty"`
	Environment  string `json:"environment,omitempty"`
	
	// Resource relationships
	ParentID     string   `json:"parent_id,omitempty"`
	ChildIDs     []string `json:"child_ids,omitempty"`
}

// ExportResult contains the results of an export operation
type ExportResult struct {
	Format      ExportFormat      `json:"format"`
	Resources   []ResourceExport  `json:"resources"`
	Files       []string          `json:"files_created,omitempty"`
	Summary     ExportSummary     `json:"summary"`
	Errors      []string          `json:"errors,omitempty"`
}

// ExportSummary provides statistics about the export operation
type ExportSummary struct {
	TotalResources   int                    `json:"total_resources"`
	ResourcesByType  map[string]int         `json:"resources_by_type"`
	FilesGenerated   int                    `json:"files_generated"`
	Duration         string                 `json:"duration"`
}

// StateComparison represents differences between RDB and external tool state
type StateComparison struct {
	InRDBOnly      []ResourceExport `json:"in_rdb_only"`
	InExternalOnly []ResourceExport `json:"in_external_only"`
	Different      []StateDiff      `json:"different"`
	Identical      []ResourceExport `json:"identical"`
	Summary        ComparisonSummary `json:"summary"`
}

// StateDiff represents differences in a single resource
type StateDiff struct {
	Resource       ResourceExport         `json:"resource"`
	FieldDiffs     map[string]FieldDiff   `json:"field_diffs"`
}

// FieldDiff represents a difference in a single field
type FieldDiff struct {
	RDBValue      interface{} `json:"rdb_value"`
	ExternalValue interface{} `json:"external_value"`
}

// ComparisonSummary provides statistics about state comparison
type ComparisonSummary struct {
	TotalResources     int `json:"total_resources"`
	IdenticalResources int `json:"identical_resources"`  
	DifferentResources int `json:"different_resources"`
	RDBOnlyResources   int `json:"rdb_only_resources"`
	ExternalOnlyResources int `json:"external_only_resources"`
}

// Exporter interface defines the contract for different export formats
type Exporter interface {
	Export(resources []ResourceExport, options ExportOptions) (*ExportResult, error)
	Validate(resources []ResourceExport) error
	GetSupportedResourceTypes() []string
}

// StateManager interface defines operations for state management
type StateManager interface {
	CompareState(rdbResources []ResourceExport, externalStatePath string) (*StateComparison, error)
	ImportState(externalStatePath string, options ExportOptions) ([]ResourceExport, error)
	ExportState(resources []ResourceExport, options ExportOptions) error
}

// ResourceConverter converts API responses to ResourceExport format
type ResourceConverter struct {
	FormDefinitions map[string]*parser.FormDefinition
}

// NewResourceConverter creates a new ResourceConverter
func NewResourceConverter(formDefs map[string]*parser.FormDefinition) *ResourceConverter {
	return &ResourceConverter{
		FormDefinitions: formDefs,
	}
}

// ConvertAPIResponse converts an API response to ResourceExport
// Implementation is provided in terraform.go
// func (rc *ResourceConverter) ConvertAPIResponse(resourceType string, apiResp *api.APIResponse) (*ResourceExport, error)

// ConvertListResponse converts a list API response to ResourceExport slice  
// Implementation is provided in terraform.go
// func (rc *ResourceConverter) ConvertListResponse(resourceType string, listResp *api.ListResponse) ([]ResourceExport, error)