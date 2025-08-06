package export

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"rdb-cli/pkg/parser"
)

// AnsibleExporter implements Exporter interface for Ansible format
type AnsibleExporter struct {
	FormDefinitions map[string]*parser.FormDefinition
}

// NewAnsibleExporter creates a new Ansible exporter
func NewAnsibleExporter(formDefs map[string]*parser.FormDefinition) *AnsibleExporter {
	return &AnsibleExporter{
		FormDefinitions: formDefs,
	}
}

// Export generates Ansible inventory and playbook files from RDB resources
func (ae *AnsibleExporter) Export(resources []ResourceExport, options ExportOptions) (*ExportResult, error) {
	startTime := time.Now()
	
	result := &ExportResult{
		Format:    AnsibleFormat,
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

	// Count resources by type
	for _, resource := range resources {
		result.Summary.ResourcesByType[resource.Type]++
	}

	outputDir := options.OutputDir
	if outputDir == "" {
		outputDir = "ansible"
	}

	// Generate inventory file
	inventoryFile := filepath.Join(outputDir, "inventory.yml")
	if err := ae.generateInventoryFile(resources, inventoryFile, options.DryRun); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("Failed to generate inventory.yml: %v", err))
	} else {
		result.Files = append(result.Files, inventoryFile)
		result.Summary.FilesGenerated++
	}

	// Generate dynamic inventory script
	inventoryScript := filepath.Join(outputDir, "rdb_inventory.py")
	if err := ae.generateInventoryScript(inventoryScript, options.DryRun); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("Failed to generate rdb_inventory.py: %v", err))
	} else {
		result.Files = append(result.Files, inventoryScript)
		result.Summary.FilesGenerated++
	}

	// Generate group variables
	if err := ae.generateGroupVars(resources, filepath.Join(outputDir, "group_vars"), options.DryRun); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("Failed to generate group_vars: %v", err))
	} else {
		result.Files = append(result.Files, filepath.Join(outputDir, "group_vars"))
		result.Summary.FilesGenerated++
	}

	// Generate example playbooks
	if options.GroupByType {
		for resourceType := range result.Summary.ResourcesByType {
			if ae.isManageableResourceType(resourceType) {
				playbookFile := filepath.Join(outputDir, "playbooks", fmt.Sprintf("configure_%s.yml", strings.ReplaceAll(resourceType, "_", "")))
				if err := ae.generateExamplePlaybook(resourceType, playbookFile, options.DryRun); err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("Failed to generate %s: %v", playbookFile, err))
				} else {
					result.Files = append(result.Files, playbookFile)
					result.Summary.FilesGenerated++
				}
			}
		}
	}

	// Generate main site playbook
	sitePlaybook := filepath.Join(outputDir, "site.yml")
	if err := ae.generateSitePlaybook(resources, sitePlaybook, options.DryRun); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("Failed to generate site.yml: %v", err))
	} else {
		result.Files = append(result.Files, sitePlaybook)
		result.Summary.FilesGenerated++
	}

	result.Summary.Duration = time.Since(startTime).String()
	return result, nil
}

// Validate checks if resources can be exported to Ansible
func (ae *AnsibleExporter) Validate(resources []ResourceExport) error {
	manageable := 0
	for _, resource := range resources {
		if _, exists := ae.FormDefinitions[resource.Type]; !exists {
			return fmt.Errorf("unknown resource type: %s", resource.Type)
		}
		
		if ae.isManageableResourceType(resource.Type) {
			if resource.Metadata.IPAddress == "" && resource.Metadata.Hostname == "" {
				return fmt.Errorf("manageable resource %s (ID: %s) has no IP address or hostname", resource.Type, resource.ID)
			}
			manageable++
		}
	}
	
	if manageable == 0 {
		return fmt.Errorf("no manageable resources found (resources that can be configured with Ansible)")
	}
	
	return nil
}

// GetSupportedResourceTypes returns list of resource types that can be exported to Ansible
func (ae *AnsibleExporter) GetSupportedResourceTypes() []string {
	var types []string
	for resourceType := range ae.FormDefinitions {
		types = append(types, resourceType)
	}
	sort.Strings(types)
	return types
}

// generateInventoryFile generates Ansible inventory file in YAML format
func (ae *AnsibleExporter) generateInventoryFile(resources []ResourceExport, filepath string, dryRun bool) error {
	inventory := ae.buildInventoryStructure(resources)
	
	var content strings.Builder
	content.WriteString("# Ansible Inventory Generated from RDB CLI\n")
	content.WriteString(fmt.Sprintf("# Generated on %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	
	// Write inventory in YAML format
	content.WriteString("all:\n")
	content.WriteString("  children:\n")
	
	// Sort groups for consistent output
	var groupNames []string
	for groupName := range inventory {
		groupNames = append(groupNames, groupName)
	}
	sort.Strings(groupNames)
	
	for _, groupName := range groupNames {
		group := inventory[groupName]
		content.WriteString(fmt.Sprintf("    %s:\n", groupName))
		
		if len(group.Hosts) > 0 {
			content.WriteString("      hosts:\n")
			for _, host := range group.Hosts {
				content.WriteString(fmt.Sprintf("        %s:\n", host.Name))
				if host.Vars != nil && len(host.Vars) > 0 {
					for key, value := range host.Vars {
						content.WriteString(fmt.Sprintf("          %s: %v\n", key, ae.formatYAMLValue(value)))
					}
				}
			}
		}
		
		if group.Vars != nil && len(group.Vars) > 0 {
			content.WriteString("      vars:\n")
			for key, value := range group.Vars {
				content.WriteString(fmt.Sprintf("        %s: %v\n", key, ae.formatYAMLValue(value)))
			}
		}
		
		content.WriteString("\n")
	}
	
	return ae.writeFile(filepath, content.String(), dryRun)
}

// generateInventoryScript generates dynamic inventory script
func (ae *AnsibleExporter) generateInventoryScript(filepath string, dryRun bool) error {
	content := `#!/usr/bin/env python3
"""
Dynamic Ansible inventory script for RDB CLI resources.
This script queries RDB CLI to generate dynamic inventory.
"""

import json
import subprocess
import sys
import os
from typing import Dict, Any, List

class RDBInventory:
    def __init__(self):
        self.inventory = {}
        self.rdb_cmd = os.environ.get('RDB_CLI_PATH', 'rdb')
    
    def get_inventory(self) -> Dict[str, Any]:
        """Generate inventory from RDB CLI."""
        try:
            # Get all manageable resources
            manageable_types = ['client_vms', 'client_lxcs', 'vms', 'lxcs']
            
            all_hosts = {}
            groups = {}
            
            for resource_type in manageable_types:
                try:
                    # Run rdb command to get resources
                    result = subprocess.run(
                        [self.rdb_cmd, resource_type, 'list', '--output', 'json'],
                        capture_output=True,
                        text=True,
                        check=True
                    )
                    
                    data = json.loads(result.stdout)
                    if 'data' in data and data['data']:
                        self.process_resources(resource_type, data['data'], all_hosts, groups)
                        
                except subprocess.CalledProcessError:
                    # Resource type might not exist or no access
                    continue
                except json.JSONDecodeError:
                    # Invalid JSON response
                    continue
            
            # Build final inventory structure
            inventory = {
                '_meta': {
                    'hostvars': all_hosts
                }
            }
            
            # Add groups
            for group_name, group_hosts in groups.items():
                inventory[group_name] = {
                    'hosts': group_hosts
                }
            
            return inventory
            
        except Exception as e:
            print(f"Error generating inventory: {e}", file=sys.stderr)
            return {}
    
    def process_resources(self, resource_type: str, resources: List[Dict], all_hosts: Dict, groups: Dict):
        """Process resources of a specific type."""
        group_name = resource_type
        if group_name not in groups:
            groups[group_name] = []
        
        for resource in resources:
            # Determine host identifier
            host_name = self.get_host_identifier(resource)
            if not host_name:
                continue
                
            # Add to all hosts
            all_hosts[host_name] = self.build_host_vars(resource, resource_type)
            
            # Add to appropriate groups
            groups[group_name].append(host_name)
            
            # Add to state-based group
            if 'state' in resource and resource['state']:
                state_group = f"{resource_type}_{resource['state']}"
                if state_group not in groups:
                    groups[state_group] = []
                groups[state_group].append(host_name)
    
    def get_host_identifier(self, resource: Dict) -> str:
        """Get the best identifier for a host."""
        if 'hostname' in resource and resource['hostname']:
            return resource['hostname']
        elif 'ip_address' in resource and resource['ip_address']:
            return resource['ip_address']
        elif 'name' in resource and resource['name']:
            return resource['name']
        elif 'id' in resource:
            return f"resource_{resource['id']}"
        return ""
    
    def build_host_vars(self, resource: Dict, resource_type: str) -> Dict[str, Any]:
        """Build host variables from resource data."""
        vars_dict = {
            'rdb_resource_type': resource_type,
            'rdb_resource_id': resource.get('id', ''),
        }
        
        # Add connection variables
        if 'ip_address' in resource:
            vars_dict['ansible_host'] = resource['ip_address']
        
        if 'hostname' in resource:
            vars_dict['inventory_hostname'] = resource['hostname']
        
        # Set default SSH user based on resource type
        if 'vm' in resource_type or 'lxc' in resource_type:
            vars_dict['ansible_user'] = 'root'
            vars_dict['ansible_port'] = 22
        
        # Add common resource properties
        for key in ['state', 'region', 'cpu', 'ram', 'disk']:
            if key in resource and resource[key] is not None:
                vars_dict[f'rdb_{key}'] = resource[key]
        
        return vars_dict

def main():
    inventory = RDBInventory()
    
    if len(sys.argv) == 2 and sys.argv[1] == '--list':
        # Return full inventory
        print(json.dumps(inventory.get_inventory(), indent=2))
    elif len(sys.argv) == 3 and sys.argv[1] == '--host':
        # Return host vars (already included in --list with _meta)
        print(json.dumps({}))
    else:
        print("Usage: {} --list | --host <hostname>".format(sys.argv[0]), file=sys.stderr)
        sys.exit(1)

if __name__ == '__main__':
    main()
`
	
	if !dryRun {
		// Make script executable
		if err := ae.writeFile(filepath, content, dryRun); err != nil {
			return err
		}
		return os.Chmod(filepath, 0755)
	}
	
	return ae.writeFile(filepath, content, dryRun)
}

// generateGroupVars generates group_vars files
func (ae *AnsibleExporter) generateGroupVars(resources []ResourceExport, dirPath string, dryRun bool) error {
	if dryRun {
		fmt.Printf("Would create group_vars directory: %s\n", dirPath)
		return nil
	}
	
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return fmt.Errorf("failed to create group_vars directory: %w", err)
	}
	
	// Generate all.yml with common variables
	allVarsContent := `# Common variables for all hosts
# Generated from RDB CLI

# RDB API Configuration
rdb_api_base_url: "{{ lookup('env', 'RDB_API_BASE_URL') | default('https://box.radibase.com/api') }}"
rdb_api_bearer_token: "{{ lookup('env', 'RDB_API_BEARER_TOKEN') }}"

# Common SSH settings
ansible_ssh_common_args: '-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null'

# Default timeout settings
ansible_timeout: 300
ansible_gather_timeout: 30
`
	
	allVarsFile := filepath.Join(dirPath, "all.yml")
	if err := ae.writeFile(allVarsFile, allVarsContent, dryRun); err != nil {
		return err
	}
	
	// Generate group-specific vars for each resource type
	resourcesByType := make(map[string][]ResourceExport)
	for _, resource := range resources {
		if ae.isManageableResourceType(resource.Type) {
			resourcesByType[resource.Type] = append(resourcesByType[resource.Type], resource)
		}
	}
	
	for resourceType, typeResources := range resourcesByType {
		groupVarsContent := ae.generateGroupVarsContent(resourceType, typeResources)
		groupVarsFile := filepath.Join(dirPath, fmt.Sprintf("%s.yml", resourceType))
		if err := ae.writeFile(groupVarsFile, groupVarsContent, dryRun); err != nil {
			return err
		}
	}
	
	return nil
}

// generateExamplePlaybook generates example configuration playbook for a resource type
func (ae *AnsibleExporter) generateExamplePlaybook(resourceType, filepath string, dryRun bool) error {
	var content strings.Builder
	
	content.WriteString(fmt.Sprintf("---\n# Example playbook for %s configuration\n", resourceType))
	content.WriteString(fmt.Sprintf("# Generated from RDB CLI on %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	
	content.WriteString(fmt.Sprintf("- name: Configure %s resources\n", strings.ReplaceAll(resourceType, "_", " ")))
	content.WriteString(fmt.Sprintf("  hosts: %s\n", resourceType))
	content.WriteString("  become: yes\n")
	content.WriteString("  gather_facts: yes\n\n")
	
	content.WriteString("  pre_tasks:\n")
	content.WriteString("    - name: Wait for system to become reachable\n")
	content.WriteString("      wait_for_connection:\n")
	content.WriteString("        timeout: 300\n\n")
	
	content.WriteString("    - name: Gather facts\n")
	content.WriteString("      setup:\n\n")
	
	content.WriteString("  tasks:\n")
	
	// Add resource-specific tasks based on type
	if strings.Contains(resourceType, "vm") {
		content.WriteString(ae.generateVMTasks())
	} else if strings.Contains(resourceType, "lxc") {
		content.WriteString(ae.generateLXCTasks())
	} else {
		content.WriteString(ae.generateGenericTasks())
	}
	
	content.WriteString("\n  handlers:\n")
	content.WriteString("    - name: restart service\n")
	content.WriteString("      service:\n")
	content.WriteString("        name: \"{{ item }}\"\n")
	content.WriteString("        state: restarted\n")
	content.WriteString("      loop:\n")
	content.WriteString("        - nginx\n")
	content.WriteString("        - apache2\n")
	content.WriteString("      ignore_errors: yes\n")
	
	return ae.writeFile(filepath, content.String(), dryRun)
}

// generateSitePlaybook generates main site.yml playbook
func (ae *AnsibleExporter) generateSitePlaybook(resources []ResourceExport, filepath string, dryRun bool) error {
	var content strings.Builder
	
	content.WriteString("---\n# Main site playbook for RDB infrastructure\n")
	content.WriteString(fmt.Sprintf("# Generated from RDB CLI on %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	
	// Group resources by type
	resourcesByType := make(map[string][]ResourceExport)
	for _, resource := range resources {
		if ae.isManageableResourceType(resource.Type) {
			resourcesByType[resource.Type] = append(resourcesByType[resource.Type], resource)
		}
	}
	
	// Generate plays for each resource type
	for resourceType := range resourcesByType {
		playName := strings.Title(strings.ReplaceAll(resourceType, "_", " "))
		content.WriteString(fmt.Sprintf("- name: Configure %s\n", playName))
		content.WriteString(fmt.Sprintf("  hosts: %s\n", resourceType))
		content.WriteString("  become: yes\n")
		content.WriteString("  gather_facts: yes\n")
		content.WriteString("  roles:\n")
		content.WriteString(fmt.Sprintf("    - common\n"))
		content.WriteString(fmt.Sprintf("    - %s\n", strings.ReplaceAll(resourceType, "_", "")))
		content.WriteString("\n")
	}
	
	return ae.writeFile(filepath, content.String(), dryRun)
}

// Helper methods

func (ae *AnsibleExporter) buildInventoryStructure(resources []ResourceExport) map[string]InventoryGroup {
	groups := make(map[string]InventoryGroup)
	
	for _, resource := range resources {
		if !ae.isManageableResourceType(resource.Type) {
			continue
		}
		
		hostName := ae.getHostName(resource)
		if hostName == "" {
			continue
		}
		
		host := InventoryHost{
			Name: hostName,
			Vars: ae.buildHostVars(resource),
		}
		
		// Add to resource type group
		groupName := resource.Type
		if group, exists := groups[groupName]; exists {
			group.Hosts = append(group.Hosts, host)
			groups[groupName] = group
		} else {
			groups[groupName] = InventoryGroup{
				Hosts: []InventoryHost{host},
				Vars:  ae.buildGroupVars(resource.Type),
			}
		}
		
		// Add to state-based groups
		if resource.Metadata.State != "" {
			stateGroup := fmt.Sprintf("%s_%s", resource.Type, resource.Metadata.State)
			if group, exists := groups[stateGroup]; exists {
				group.Hosts = append(group.Hosts, host)
				groups[stateGroup] = group
			} else {
				groups[stateGroup] = InventoryGroup{
					Hosts: []InventoryHost{host},
				}
			}
		}
		
		// Add to custom groups from metadata
		for _, groupName := range resource.Metadata.Groups {
			if group, exists := groups[groupName]; exists {
				group.Hosts = append(group.Hosts, host)
				groups[groupName] = group
			} else {
				groups[groupName] = InventoryGroup{
					Hosts: []InventoryHost{host},
				}
			}
		}
	}
	
	return groups
}

func (ae *AnsibleExporter) isManageableResourceType(resourceType string) bool {
	manageable := []string{"vm", "lxc", "database", "lb"}
	for _, managedType := range manageable {
		if strings.Contains(resourceType, managedType) {
			return true
		}
	}
	return false
}

func (ae *AnsibleExporter) getHostName(resource ResourceExport) string {
	if resource.Metadata.Hostname != "" {
		return resource.Metadata.Hostname
	}
	if resource.Metadata.IPAddress != "" {
		return resource.Metadata.IPAddress
	}
	if resource.Name != "" {
		return resource.Name
	}
	return fmt.Sprintf("resource_%s", resource.ID)
}

func (ae *AnsibleExporter) buildHostVars(resource ResourceExport) map[string]interface{} {
	vars := make(map[string]interface{})
	
	// Connection variables
	if resource.Metadata.IPAddress != "" {
		vars["ansible_host"] = resource.Metadata.IPAddress
	}
	if resource.Metadata.SSHUser != "" {
		vars["ansible_user"] = resource.Metadata.SSHUser
	}
	if resource.Metadata.SSHPort > 0 {
		vars["ansible_port"] = resource.Metadata.SSHPort
	}
	
	// RDB-specific variables
	vars["rdb_resource_type"] = resource.Type
	vars["rdb_resource_id"] = resource.ID
	
	// Add relevant properties as variables
	relevantProps := []string{"cpu", "ram", "disk", "state", "region"}
	for _, prop := range relevantProps {
		if value, exists := resource.Properties[prop]; exists && value != nil {
			vars[fmt.Sprintf("rdb_%s", prop)] = value
		}
	}
	
	return vars
}

func (ae *AnsibleExporter) buildGroupVars(resourceType string) map[string]interface{} {
	vars := make(map[string]interface{})
	
	// Set default SSH settings based on resource type
	if strings.Contains(resourceType, "vm") || strings.Contains(resourceType, "lxc") {
		vars["ansible_user"] = "root"
		vars["ansible_port"] = 22
		vars["ansible_ssh_common_args"] = "-o StrictHostKeyChecking=no"
	}
	
	return vars
}

func (ae *AnsibleExporter) generateGroupVarsContent(resourceType string, resources []ResourceExport) string {
	var content strings.Builder
	
	content.WriteString(fmt.Sprintf("# Group variables for %s\n", resourceType))
	content.WriteString(fmt.Sprintf("# Generated from RDB CLI on %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	
	// Add resource type specific variables
	if strings.Contains(resourceType, "vm") {
		content.WriteString("# VM-specific settings\n")
		content.WriteString("ansible_user: root\n")
		content.WriteString("ansible_port: 22\n")
		content.WriteString("ansible_ssh_common_args: '-o StrictHostKeyChecking=no'\n\n")
		
		content.WriteString("# Common packages for VMs\n")
		content.WriteString("common_packages:\n")
		content.WriteString("  - curl\n")
		content.WriteString("  - wget\n")
		content.WriteString("  - vim\n")
		content.WriteString("  - htop\n")
		content.WriteString("  - unzip\n\n")
	}
	
	if strings.Contains(resourceType, "lxc") {
		content.WriteString("# LXC-specific settings\n")
		content.WriteString("ansible_user: root\n")
		content.WriteString("ansible_port: 22\n")
		content.WriteString("ansible_connection: ssh\n\n")
	}
	
	return content.String()
}

func (ae *AnsibleExporter) generateVMTasks() string {
	return `    - name: Update package cache
      package:
        update_cache: yes
      when: ansible_os_family == "Debian"

    - name: Install common packages
      package:
        name: "{{ common_packages }}"
        state: present

    - name: Configure SSH
      lineinfile:
        path: /etc/ssh/sshd_config
        regexp: "^#?PermitRootLogin"
        line: "PermitRootLogin yes"
        backup: yes
      notify: restart sshd

    - name: Ensure firewall is configured
      ufw:
        rule: allow
        port: ssh
      when: ansible_os_family == "Debian"`
}

func (ae *AnsibleExporter) generateLXCTasks() string {
	return `    - name: Update LXC container
      package:
        update_cache: yes
        upgrade: dist
      when: ansible_os_family == "Debian"

    - name: Install container-specific packages
      package:
        name:
          - curl
          - wget
          - nano
        state: present

    - name: Configure container network
      template:
        src: network.j2
        dest: /etc/systemd/network/10-eth0.network
      when: ansible_service_mgr == "systemd"`
}

func (ae *AnsibleExporter) generateGenericTasks() string {
	return `    - name: Ping host
      ping:

    - name: Display RDB resource information
      debug:
        msg: |
          Resource Type: {{ rdb_resource_type }}
          Resource ID: {{ rdb_resource_id }}
          Host: {{ inventory_hostname }}

    - name: Create RDB info file
      copy:
        content: |
          RDB Resource Information
          =======================
          Type: {{ rdb_resource_type }}
          ID: {{ rdb_resource_id }}
          Generated: {{ ansible_date_time.iso8601 }}
        dest: /etc/rdb-resource-info.txt
        mode: '0644'`
}

func (ae *AnsibleExporter) formatYAMLValue(value interface{}) string {
	switch v := value.(type) {
	case string:
		// Quote strings that might be interpreted as other types
		if strings.Contains(v, " ") || strings.Contains(v, ":") || strings.Contains(v, "#") {
			return fmt.Sprintf("\"%s\"", strings.ReplaceAll(v, "\"", "\\\""))
		}
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	case int, int32, int64, float32, float64:
		return fmt.Sprintf("%v", v)
	case []interface{}:
		// Simple array formatting
		var items []string
		for _, item := range v {
			items = append(items, ae.formatYAMLValue(item))
		}
		return "[" + strings.Join(items, ", ") + "]"
	default:
		return fmt.Sprintf("%v", v)
	}
}

func (ae *AnsibleExporter) writeFile(filePath, content string, dryRun bool) error {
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

// InventoryGroup represents an Ansible inventory group
type InventoryGroup struct {
	Hosts []InventoryHost        `json:"hosts,omitempty"`
	Vars  map[string]interface{} `json:"vars,omitempty"`
}

// InventoryHost represents a host in an Ansible inventory
type InventoryHost struct {
	Name string                 `json:"name"`
	Vars map[string]interface{} `json:"vars,omitempty"`
}