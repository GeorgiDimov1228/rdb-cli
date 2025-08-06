package export

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

// StateManagerImpl implements StateManager interface
type StateManagerImpl struct {
	APIClient *api.Client
	Module    *rdb.Module
	Converter *ResourceConverter
}

// NewStateManager creates a new StateManager instance
func NewStateManager(apiClient *api.Client, module *rdb.Module) *StateManagerImpl {
	converter := NewResourceConverter(getAllFormDefinitions(module))
	return &StateManagerImpl{
		APIClient: apiClient,
		Module:    module,
		Converter: converter,
	}
}

// GetCurrentState retrieves current state of all RDB resources
func (sm *StateManagerImpl) GetCurrentState(resourceTypes []string) ([]ResourceExport, error) {
	var allResources []ResourceExport

	// If no specific types requested, get all available types
	if len(resourceTypes) == 0 {
		resourceTypes = sm.getAllAvailableResourceTypes()
	}

	for _, resourceType := range resourceTypes {
		resources, err := sm.getResourcesOfType(resourceType)
		if err != nil {
			// Log warning but continue with other resources
			fmt.Printf("Warning: failed to retrieve %s resources: %v\n", resourceType, err)
			continue
		}
		allResources = append(allResources, resources...)
	}

	return allResources, nil
}

// CompareState compares RDB state with external tool state
func (sm *StateManagerImpl) CompareState(rdbResources []ResourceExport, externalStatePath string) (*StateComparison, error) {
	externalResources, err := sm.loadExternalState(externalStatePath)
	if err != nil {
		return nil, fmt.Errorf("failed to load external state: %w", err)
	}

	comparison := &StateComparison{
		InRDBOnly:      []ResourceExport{},
		InExternalOnly: []ResourceExport{},
		Different:      []StateDiff{},
		Identical:      []ResourceExport{},
	}

	// Create maps for efficient lookup
	rdbMap := make(map[string]ResourceExport)
	externalMap := make(map[string]ResourceExport)

	for _, resource := range rdbResources {
		key := fmt.Sprintf("%s.%s", resource.Type, resource.ID)
		rdbMap[key] = resource
	}

	for _, resource := range externalResources {
		key := fmt.Sprintf("%s.%s", resource.Type, resource.ID)
		externalMap[key] = resource
	}

	// Compare resources
	for key, rdbResource := range rdbMap {
		if externalResource, exists := externalMap[key]; exists {
			// Resource exists in both, compare properties
			if diffs := sm.compareResourceProperties(rdbResource, externalResource); len(diffs) > 0 {
				comparison.Different = append(comparison.Different, StateDiff{
					Resource:   rdbResource,
					FieldDiffs: diffs,
				})
			} else {
				comparison.Identical = append(comparison.Identical, rdbResource)
			}
		} else {
			// Resource only exists in RDB
			comparison.InRDBOnly = append(comparison.InRDBOnly, rdbResource)
		}
	}

	// Find resources that only exist in external state
	for key, externalResource := range externalMap {
		if _, exists := rdbMap[key]; !exists {
			comparison.InExternalOnly = append(comparison.InExternalOnly, externalResource)
		}
	}

	// Generate summary
	comparison.Summary = ComparisonSummary{
		TotalResources:        len(rdbResources) + len(comparison.InExternalOnly),
		IdenticalResources:    len(comparison.Identical),
		DifferentResources:    len(comparison.Different),
		RDBOnlyResources:      len(comparison.InRDBOnly),
		ExternalOnlyResources: len(comparison.InExternalOnly),
	}

	return comparison, nil
}

// ImportState imports external state into RDB format
func (sm *StateManagerImpl) ImportState(externalStatePath string, options ExportOptions) ([]ResourceExport, error) {
	// Determine format from file extension or options
	format := options.Format
	if format == "" {
		ext := strings.ToLower(filepath.Ext(externalStatePath))
		switch ext {
		case ".tf", ".tfstate":
			format = TerraformFormat
		case ".yml", ".yaml":
			format = AnsibleFormat
		case ".json":
			format = JSONFormat
		default:
			return nil, fmt.Errorf("cannot determine format from file extension: %s", ext)
		}
	}

	switch format {
	case TerraformFormat:
		return sm.importTerraformState(externalStatePath)
	case AnsibleFormat:
		return sm.importAnsibleState(externalStatePath)
	case JSONFormat:
		return sm.importJSONState(externalStatePath)
	default:
		return nil, fmt.Errorf("unsupported import format: %s", format)
	}
}

// ExportState exports RDB state to external format
func (sm *StateManagerImpl) ExportState(resources []ResourceExport, options ExportOptions) error {
	outputPath := options.OutputFile
	if outputPath == "" {
		outputPath = fmt.Sprintf("rdb-state-%s.%s", 
			time.Now().Format("20060102-150405"),
			sm.getFileExtension(options.Format))
	}

	if options.OutputDir != "" {
		outputPath = filepath.Join(options.OutputDir, outputPath)
	}

	switch options.Format {
	case JSONFormat:
		return sm.exportJSONState(resources, outputPath, options.DryRun)
	case YAMLFormat:
		return sm.exportYAMLState(resources, outputPath, options.DryRun)
	default:
		return fmt.Errorf("unsupported export format for state: %s", options.Format)
	}
}

// Helper methods

func (sm *StateManagerImpl) getAllAvailableResourceTypes() []string {
	var types []string
	
	// Collect from all form definitions
	allForms := getAllFormDefinitions(sm.Module)
	for formCode := range allForms {
		types = append(types, formCode)
	}
	
	return types
}

func (sm *StateManagerImpl) getResourcesOfType(resourceType string) ([]ResourceExport, error) {
	formDef, exists := getAllFormDefinitions(sm.Module)[resourceType]
	if !exists {
		return nil, fmt.Errorf("unknown resource type: %s", resourceType)
	}

	// Get list of resources from API
	endpoint := formDef.URLs.Base
	if endpoint == "" {
		return nil, fmt.Errorf("no base URL defined for resource type: %s", resourceType)
	}

	listResp, err := sm.APIClient.List(endpoint, map[string]string{})
	if err != nil {
		return nil, fmt.Errorf("failed to list %s resources: %w", resourceType, err)
	}

	return sm.Converter.ConvertListResponse(resourceType, listResp)
}

func (sm *StateManagerImpl) loadExternalState(statePath string) ([]ResourceExport, error) {
	data, err := os.ReadFile(statePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var resources []ResourceExport
	if err := json.Unmarshal(data, &resources); err != nil {
		return nil, fmt.Errorf("failed to parse state file: %w", err)
	}

	return resources, nil
}

func (sm *StateManagerImpl) compareResourceProperties(rdb, external ResourceExport) map[string]FieldDiff {
	diffs := make(map[string]FieldDiff)

	// Compare all properties
	for key, rdbValue := range rdb.Properties {
		if externalValue, exists := external.Properties[key]; exists {
			if !reflect.DeepEqual(rdbValue, externalValue) {
				diffs[key] = FieldDiff{
					RDBValue:      rdbValue,
					ExternalValue: externalValue,
				}
			}
		} else {
			diffs[key] = FieldDiff{
				RDBValue:      rdbValue,
				ExternalValue: nil,
			}
		}
	}

	// Check for properties that exist in external but not RDB
	for key, externalValue := range external.Properties {
		if _, exists := rdb.Properties[key]; !exists {
			diffs[key] = FieldDiff{
				RDBValue:      nil,
				ExternalValue: externalValue,
			}
		}
	}

	return diffs
}

func (sm *StateManagerImpl) importTerraformState(statePath string) ([]ResourceExport, error) {
	// TODO: Implement Terraform state import
	return nil, fmt.Errorf("Terraform state import not yet implemented")
}

func (sm *StateManagerImpl) importAnsibleState(statePath string) ([]ResourceExport, error) {
	// TODO: Implement Ansible state import
	return nil, fmt.Errorf("Ansible state import not yet implemented")
}

func (sm *StateManagerImpl) importJSONState(statePath string) ([]ResourceExport, error) {
	return sm.loadExternalState(statePath)
}

func (sm *StateManagerImpl) exportJSONState(resources []ResourceExport, outputPath string, dryRun bool) error {
	data, err := json.MarshalIndent(resources, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal resources: %w", err)
	}

	if dryRun {
		fmt.Printf("Would write JSON state to: %s\n", outputPath)
		fmt.Printf("Content:\n%s\n", string(data))
		return nil
	}

	// Ensure output directory exists
	if dir := filepath.Dir(outputPath); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create output directory: %w", err)
		}
	}

	return os.WriteFile(outputPath, data, 0644)
}

func (sm *StateManagerImpl) exportYAMLState(resources []ResourceExport, outputPath string, dryRun bool) error {
	// TODO: Implement YAML export when needed
	return fmt.Errorf("YAML state export not yet implemented")
}

func (sm *StateManagerImpl) getFileExtension(format ExportFormat) string {
	switch format {
	case JSONFormat:
		return "json"
	case YAMLFormat:
		return "yaml"
	case TerraformFormat:
		return "tf"
	case AnsibleFormat:
		return "yml"
	default:
		return "txt"
	}
}

// getAllFormDefinitions aggregates form definitions from all modules
func getAllFormDefinitions(module *rdb.Module) map[string]*parser.FormDefinition {
	allForms := make(map[string]*parser.FormDefinition)
	
	// Add forms from all modules
	for code, form := range module.CommonFormDefinitions {
		allForms[code] = form
	}
	for code, form := range module.HostFormDefinitions {
		allForms[code] = form
	}
	for code, form := range module.SellFormDefinitions {
		allForms[code] = form
	}
	
	return allForms
}

// GetAllFormDefinitions is the public version of getAllFormDefinitions
func GetAllFormDefinitions(module *rdb.Module) map[string]*parser.FormDefinition {
	return getAllFormDefinitions(module)
}