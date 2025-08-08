package iac

import (
	"fmt"
	"rdb-cli/pkg/modules/rdb"
	"rdb-cli/pkg/parser"
)

// ModuleAdapter adapts the RDB module to the ModuleInterface
type ModuleAdapter struct {
	module *rdb.Module
}

// NewModuleAdapter creates a new module adapter
func NewModuleAdapter(module *rdb.Module) *ModuleAdapter {
	return &ModuleAdapter{
		module: module,
	}
}

// GetFormDefinition gets a form definition by resource type
func (ma *ModuleAdapter) GetFormDefinition(resourceType string) (*parser.FormDefinition, error) {
	// Transform resource type to form name (reverse of the normal process)
	// e.g., client_vm -> client_vms or host_client_vms
	formName := ma.resourceTypeToFormName(resourceType)

	// Try to find in different modules
	if formDef, exists := ma.module.HostFormDefinitions[formName]; exists {
		return formDef, nil
	}

	if formDef, exists := ma.module.CommonFormDefinitions[formName]; exists {
		return formDef, nil
	}

	if formDef, exists := ma.module.SellFormDefinitions[formName]; exists {
		return formDef, nil
	}

	// Try alternative form names
	alternativeNames := ma.getAlternativeFormNames(resourceType)
	for _, altName := range alternativeNames {
		if formDef, exists := ma.module.HostFormDefinitions[altName]; exists {
			return formDef, nil
		}
		if formDef, exists := ma.module.CommonFormDefinitions[altName]; exists {
			return formDef, nil
		}
		if formDef, exists := ma.module.SellFormDefinitions[altName]; exists {
			return formDef, nil
		}
	}

	return nil, fmt.Errorf("no form definition found for resource type: %s", resourceType)
}

// resourceTypeToFormName converts a resource type to likely form names
func (ma *ModuleAdapter) resourceTypeToFormName(resourceType string) string {
	// Most resources follow the pattern: resourceType -> resourceType + "s"
	// e.g., client_vm -> client_vms
	return resourceType + "s"
}

// getAlternativeFormNames generates alternative form names to try
func (ma *ModuleAdapter) getAlternativeFormNames(resourceType string) []string {
	var alternatives []string

	// Try with host_ prefix (many forms have this)
	alternatives = append(alternatives, "host_"+resourceType+"s")
	
	// Try with different modules
	alternatives = append(alternatives, "common_"+resourceType+"s")
	alternatives = append(alternatives, "sell_"+resourceType+"s")

	// Try singular form (some forms might be singular)
	alternatives = append(alternatives, resourceType)
	alternatives = append(alternatives, "host_"+resourceType)

	// Special cases based on known patterns
	switch resourceType {
	case "client_vm":
		alternatives = append(alternatives, "host_client_vms", "vms", "host_vms")
	case "vm":
		alternatives = append(alternatives, "vms", "host_vms", "client_vms", "host_client_vms")
	case "database":
		alternatives = append(alternatives, "databases", "host_databases", "client_databases")
	case "network":
		alternatives = append(alternatives, "networks", "host_networks", "vpcs", "host_vpcs")
	}

	return alternatives
}