package rdb

import (
	"fmt"
	"strings"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/parser"
)

// Resource type constants
const (
	ResourceTypeCommon = "common"
	ResourceTypeHost   = "host"
)

// Resource paths
const (
	CommonResourcesPath = "modules/rdb/rdb-common-resources/forms"
	HostResourcesPath   = "modules/rdb/rdb-host-resources/forms"
	SellResourcesPath   = "modules/rdb/rdb-sell-resources/forms"
)

// Module represents the RDB module
type Module struct {
	Name                   string
	APIClient              *api.Client
	CommonFormDefinitions  map[string]*parser.FormDefinition
	HostFormDefinitions    map[string]*parser.FormDefinition
	SellFormDefinitions    map[string]*parser.FormDefinition
	FormDefinitions        map[string]*parser.FormDefinition // Combined definitions for backward compatibility
	MenuFilter             *MenuFilter
}

// NewModule creates a new RDB module
func NewModule(apiClient *api.Client) *Module {
	module := &Module{
		Name:                   "rdb",
		APIClient:              apiClient,
		CommonFormDefinitions:  make(map[string]*parser.FormDefinition),
		HostFormDefinitions:    make(map[string]*parser.FormDefinition),
		SellFormDefinitions:    make(map[string]*parser.FormDefinition),
		FormDefinitions:        make(map[string]*parser.FormDefinition),
	}
	
	// Create MenuFilter with reference to this module
	module.MenuFilter = NewMenuFilter(apiClient, module)
	
	return module
}

// LoadFormDefinitions loads all form definitions from common, host, and sell directories
func (m *Module) LoadFormDefinitions() error {
	// Load common form definitions
	commonForms, err := parser.LoadAllFormDefinitions(CommonResourcesPath)
	if err != nil {
		return fmt.Errorf("failed to load common form definitions: %w", err)
	}
	m.CommonFormDefinitions = commonForms

	// Load host form definitions
	hostForms, err := parser.LoadAllFormDefinitions(HostResourcesPath)
	if err != nil {
		return fmt.Errorf("failed to load host form definitions: %w", err)
	}
	m.HostFormDefinitions = hostForms

	// Load sell form definitions
	sellForms, err := parser.LoadAllFormDefinitions(SellResourcesPath)
	if err != nil {
		return fmt.Errorf("failed to load sell form definitions: %w", err)
	}
	m.SellFormDefinitions = sellForms

	// Combine all form definitions for backward compatibility
	m.FormDefinitions = make(map[string]*parser.FormDefinition)
	for name, form := range commonForms {
		m.FormDefinitions[name] = form
	}
	for name, form := range hostForms {
		m.FormDefinitions[name] = form
	}
	for name, form := range sellForms {
		m.FormDefinitions[name] = form
	}

	return nil
}

// GetFormDefinition returns a form definition by name
func (m *Module) GetFormDefinition(name string) (*parser.FormDefinition, error) {
	formDef, exists := m.FormDefinitions[name]
	if !exists {
		return nil, fmt.Errorf("form definition not found: %s", name)
	}
	return formDef, nil
}

// GetResourceNames returns all available resource names (combined)
func (m *Module) GetResourceNames() []string {
	var names []string
	for name := range m.FormDefinitions {
		names = append(names, name)
	}
	return names
}

// GetAllResourcesByType returns resources organized by type
func (m *Module) GetAllResourcesByType() map[string][]string {
	result := make(map[string][]string)
	result[ResourceTypeCommon] = m.GetCommonResourceNames()
	result[ResourceTypeHost] = m.GetHostResourceNames()
	return result
}

// GetResourceNameFromForm converts a form name to a resource name
func (m *Module) GetResourceNameFromForm(formName string) string {
	// Convert form names like "host_vms" to "vm" or "common_users" to "user"
	// Remove common prefixes, but preserve client_ prefix to avoid conflicts
	name := strings.TrimPrefix(formName, "host_")
	name = strings.TrimPrefix(name, "common_")
	name = strings.TrimPrefix(name, "sell_")
	name = strings.TrimPrefix(name, "user_")
	name = strings.TrimPrefix(name, "raw_")
	
	// Keep client_ prefix to distinguish from admin forms
	// client_vms -> client_vm (not vm)

	// Convert plural to singular for common cases
	if strings.HasSuffix(name, "ies") {
		// companies -> company, policies -> policy
		name = strings.TrimSuffix(name, "ies") + "y"
	} else if strings.HasSuffix(name, "sses") {
		// processes -> process, addresses -> address
		name = strings.TrimSuffix(name, "es")
	} else if strings.HasSuffix(name, "ches") || strings.HasSuffix(name, "shes") || strings.HasSuffix(name, "xes") {
		// matches -> match, boxes -> box, etc.
		name = strings.TrimSuffix(name, "es")
	} else if strings.HasSuffix(name, "ves") {
		// Handle specific cases for f/fe -> ves
		if strings.HasSuffix(name, "ives") {
			// knives -> knife
			name = strings.TrimSuffix(name, "ives") + "ife"
		} else {
			// wolves -> wolf
			name = strings.TrimSuffix(name, "ves") + "f"
		}
	} else if strings.HasSuffix(name, "ses") {
		// services -> service
		name = strings.TrimSuffix(name, "s")
	} else if strings.HasSuffix(name, "s") && !strings.HasSuffix(name, "ss") {
		// images -> image, but not class -> clas
		name = strings.TrimSuffix(name, "s")
	}

	return name
}

// GetAPIEndpoint returns the API endpoint for a resource
func (m *Module) GetAPIEndpoint(resourceName string) string {
	if formDef, exists := m.FormDefinitions[resourceName]; exists {
		return formDef.GetAPIBase()
	}
	return fmt.Sprintf("/api/%s", resourceName)
}

// ValidateResourceExists checks if a resource exists
func (m *Module) ValidateResourceExists(resourceName string) error {
	if _, exists := m.FormDefinitions[resourceName]; !exists {
		return fmt.Errorf("resource '%s' not found. Available resources: %s",
			resourceName, strings.Join(m.GetResourceNames(), ", "))
	}
	return nil
}

// GetFormNameFromResource converts a resource name back to a form name
func (m *Module) GetFormNameFromResource(resourceName string) string {
	var candidates []string
	
	// Find all matching form definitions
	for formName := range m.FormDefinitions {
		if m.GetResourceNameFromForm(formName) == resourceName {
			candidates = append(candidates, formName)
		}
	}
	
	if len(candidates) == 0 {
		// If not found, return the resource name as fallback
		return resourceName
	}
	
	// If multiple candidates, prioritize main forms over relationship forms
	// Priority order: direct form > client_ form > user_ form > other prefixes
	for _, candidate := range candidates {
		// Priority 1: Direct form name (e.g., "ssh_keys", "vpcs")
		if candidate == resourceName || candidate == resourceName+"s" {
			return candidate
		}
	}
	
	for _, candidate := range candidates {
		// Priority 2: Forms without user/org/raw prefixes (e.g., "client_vms")
		if !strings.HasPrefix(candidate, "user_") && 
		   !strings.HasPrefix(candidate, "org_") && 
		   !strings.HasPrefix(candidate, "raw_") &&
		   !strings.HasPrefix(candidate, "export_") {
			return candidate
		}
	}
	
	// Priority 3: Return the first candidate as fallback
	return candidates[0]
}

// GetResourceType determines if a resource is common or host type
func (m *Module) GetResourceType(resourceName string) string {
	// Check if resource exists in common forms
	for formName := range m.CommonFormDefinitions {
		if m.GetResourceNameFromForm(formName) == resourceName {
			return ResourceTypeCommon
		}
	}
	// Check if resource exists in host forms
	for formName := range m.HostFormDefinitions {
		if m.GetResourceNameFromForm(formName) == resourceName {
			return ResourceTypeHost
		}
	}
	// Default to host if not found
	return ResourceTypeHost
}

// GetCommonResourceNames returns all available common resource names
func (m *Module) GetCommonResourceNames() []string {
	var names []string
	for formName := range m.CommonFormDefinitions {
		resourceName := m.GetResourceNameFromForm(formName)
		names = append(names, resourceName)
	}
	return names
}

// GetHostResourceNames returns all available host resource names
func (m *Module) GetHostResourceNames() []string {
	var names []string
	for formName := range m.HostFormDefinitions {
		resourceName := m.GetResourceNameFromForm(formName)
		names = append(names, resourceName)
	}
	return names
}

// GetFormDefinitionByType returns a form definition by name and type
func (m *Module) GetFormDefinitionByType(name string, resourceType string) (*parser.FormDefinition, error) {
	var formDefs map[string]*parser.FormDefinition
	if resourceType == ResourceTypeCommon {
		formDefs = m.CommonFormDefinitions
	} else {
		formDefs = m.HostFormDefinitions
	}

	formDef, exists := formDefs[name]
	if !exists {
		return nil, fmt.Errorf("form definition not found: %s in %s resources", name, resourceType)
	}
	return formDef, nil
}

// getFilteredResourceNames is a generic helper that filters any list of resource names
func (m *Module) getFilteredResourceNames(resourceNames []string) ([]string, error) {
	return m.MenuFilter.FilterResourceNames(resourceNames)
}

// GetFilteredResourceNames returns resource names filtered by user's menu item access
func (m *Module) GetFilteredResourceNames() ([]string, error) {
	return m.getFilteredResourceNames(m.GetResourceNames())
}

// GetFilteredCommonResourceNames returns common resource names filtered by user's menu item access
func (m *Module) GetFilteredCommonResourceNames() ([]string, error) {
	return m.getFilteredResourceNames(m.GetCommonResourceNames())
}

// GetFilteredHostResourceNames returns host resource names filtered by user's menu item access
func (m *Module) GetFilteredHostResourceNames() ([]string, error) {
	return m.getFilteredResourceNames(m.GetHostResourceNames())
}
