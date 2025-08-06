package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"rdb-cli/pkg/api"
	"rdb-cli/pkg/config"
	"rdb-cli/pkg/export"
	"rdb-cli/pkg/modules/rdb"
)

// inventoryCmd represents the inventory command
var inventoryCmd = &cobra.Command{
	Use:   "inventory",
	Short: "Generate Ansible inventory from RDB resources",
	Long: `Generate Ansible inventory from RDB infrastructure resources.

This command creates Ansible-compatible inventory in various formats,
automatically grouping resources and including connection metadata.

Examples:
  rdb inventory --list
  rdb inventory --host web-01
  rdb inventory --format yaml --output inventory.yml
  rdb inventory --resource-types client_vms,client_lxcs`,
}

// inventoryListCmd represents the inventory list command
var inventoryListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all hosts in inventory format",
	Long: `List all manageable hosts in Ansible inventory format.

This generates a complete inventory with all hosts, groups, and variables
suitable for use with Ansible.

Examples:
  rdb inventory list
  rdb inventory list --format yaml
  rdb inventory list --resource-types client_vms`,
	RunE: runInventoryList,
}

// inventoryHostCmd represents the inventory host command
var inventoryHostCmd = &cobra.Command{
	Use:   "host",
	Short: "Get variables for a specific host",
	Long: `Get host-specific variables for Ansible.

This returns variables for a specific host, including connection details
and resource metadata.

Examples:
  rdb inventory host web-01
  rdb inventory host 192.168.1.100
  rdb inventory host --id 12345`,
	RunE: runInventoryHost,
}

// inventoryGroupsCmd represents the inventory groups command
var inventoryGroupsCmd = &cobra.Command{
	Use:   "groups",
	Short: "List available inventory groups",
	Long: `List all available inventory groups and their members.

This shows the group structure that would be generated for Ansible
inventory, including resource type groups, state groups, and region groups.

Examples:
  rdb inventory groups
  rdb inventory groups --show-members
  rdb inventory groups --resource-types client_vms`,
	RunE: runInventoryGroups,
}

// Command flags for inventory
var (
	inventoryResourceTypes []string
	inventoryFormat        string
	inventoryOutput        string 
	inventoryHostName      string
	inventoryHostID        string
	inventoryShowMembers   bool
	inventoryIncludeAll    bool
)

func init() {
	rootCmd.AddCommand(inventoryCmd)
	
	// Add subcommands
	inventoryCmd.AddCommand(inventoryListCmd)
	inventoryCmd.AddCommand(inventoryHostCmd)
	inventoryCmd.AddCommand(inventoryGroupsCmd)
	
	// Common flags
	inventoryCmd.PersistentFlags().StringSliceVar(&inventoryResourceTypes, "resource-types", []string{}, "Specific resource types to include")
	inventoryCmd.PersistentFlags().StringVar(&inventoryFormat, "format", "json", "Output format (json, yaml)")
	inventoryCmd.PersistentFlags().StringVar(&inventoryOutput, "output", "", "Output file path")
	inventoryCmd.PersistentFlags().BoolVar(&inventoryIncludeAll, "include-all", false, "Include all resources regardless of permissions")
	
	// List-specific flags
	// (none currently)
	
	// Host-specific flags
	inventoryHostCmd.Flags().StringVar(&inventoryHostName, "name", "", "Host name to query")
	inventoryHostCmd.Flags().StringVar(&inventoryHostID, "id", "", "Resource ID to query")
	
	// Groups-specific flags
	inventoryGroupsCmd.Flags().BoolVar(&inventoryShowMembers, "show-members", false, "Show group members")
	
	// Add legacy flags for Ansible compatibility
	inventoryCmd.Flags().Bool("list", false, "List all hosts (equivalent to 'rdb inventory list')")
	inventoryCmd.Flags().String("host", "", "Get variables for specific host (equivalent to 'rdb inventory host')")
}

func runInventoryList(cmd *cobra.Command, args []string) error {
	cfg := config.LoadConfig()
	if err := cfg.ValidateConfig(); err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}
	
	// Create API client and module
	apiClient := api.NewClientWithConfig(cfg.API.BaseURL, cfg.API.BearerToken, cfg)
	module := rdb.NewModule(apiClient)
	
	// Load form definitions
	if err := module.LoadFormDefinitions(); err != nil {
		return fmt.Errorf("failed to load form definitions: %w", err)
	}
	
	// Create state manager
	stateManager := export.NewStateManager(apiClient, module)
	
	// Get current state
	resources, err := stateManager.GetCurrentState(inventoryResourceTypes)
	if err != nil {
		return fmt.Errorf("failed to get current state: %w", err)
	}
	
	// Filter to manageable resources only
	manageableResources := filterManageableResources(resources)
	
	if len(manageableResources) == 0 {
		fmt.Println("No manageable resources found")
		return nil
	}
	
	// Generate inventory
	inventory := generateAnsibleInventory(manageableResources)
	
	// Output inventory
	return outputInventory(inventory, inventoryFormat, inventoryOutput)
}

func runInventoryHost(cmd *cobra.Command, args []string) error {
	cfg := config.LoadConfig()
	if err := cfg.ValidateConfig(); err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}
	
	// Determine host identifier
	hostIdentifier := ""
	if len(args) > 0 {
		hostIdentifier = args[0]
	} else if inventoryHostName != "" {
		hostIdentifier = inventoryHostName
	} else if inventoryHostID != "" {
		hostIdentifier = inventoryHostID
	} else {
		return fmt.Errorf("host identifier required (use argument, --name, or --id)")
	}
	
	// Create API client and module
	apiClient := api.NewClientWithConfig(cfg.API.BaseURL, cfg.API.BearerToken, cfg)
	module := rdb.NewModule(apiClient)
	
	// Load form definitions
	if err := module.LoadFormDefinitions(); err != nil {
		return fmt.Errorf("failed to load form definitions: %w", err)
	}
	
	// Create state manager
	stateManager := export.NewStateManager(apiClient, module)
	
	// Get current state
	resources, err := stateManager.GetCurrentState(inventoryResourceTypes)
	if err != nil {
		return fmt.Errorf("failed to get current state: %w", err)
	}
	
	// Find the specified host
	var hostResource *export.ResourceExport
	for _, resource := range resources {
		if matchesHostIdentifier(resource, hostIdentifier) {
			hostResource = &resource
			break
		}
	}
	
	if hostResource == nil {
		fmt.Printf("Host '%s' not found\n", hostIdentifier)
		return nil
	}
	
	// Generate host variables
	hostVars := generateHostVariables(*hostResource)
	
	// Output host variables
	return outputInventory(hostVars, inventoryFormat, inventoryOutput)
}

func runInventoryGroups(cmd *cobra.Command, args []string) error {
	cfg := config.LoadConfig()
	if err := cfg.ValidateConfig(); err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}
	
	// Create API client and module
	apiClient := api.NewClientWithConfig(cfg.API.BaseURL, cfg.API.BearerToken, cfg)
	module := rdb.NewModule(apiClient)
	
	// Load form definitions
	if err := module.LoadFormDefinitions(); err != nil {
		return fmt.Errorf("failed to load form definitions: %w", err)
	}
	
	// Create state manager
	stateManager := export.NewStateManager(apiClient, module)
	
	// Get current state
	resources, err := stateManager.GetCurrentState(inventoryResourceTypes)
	if err != nil {
		return fmt.Errorf("failed to get current state: %w", err)
	}
	
	// Filter to manageable resources only
	manageableResources := filterManageableResources(resources)
	
	if len(manageableResources) == 0 {
		fmt.Println("No manageable resources found")
		return nil
	}
	
	// Generate group information
	groups := generateGroupInfo(manageableResources, inventoryShowMembers)
	
	// Output groups
	return outputInventory(groups, inventoryFormat, inventoryOutput)
}

// AnsibleInventory represents the complete Ansible inventory structure
type AnsibleInventory struct {
	Meta      AnsibleMeta                 `json:"_meta"`
	All       AnsibleGroup                `json:"all,omitempty"`
	Groups    map[string]AnsibleGroup     `json:",inline"`
}

// AnsibleMeta contains inventory metadata
type AnsibleMeta struct {
	HostVars map[string]map[string]interface{} `json:"hostvars"`
}

// AnsibleGroup represents an inventory group
type AnsibleGroup struct {
	Hosts    []string                   `json:"hosts,omitempty"`
	Children []string                   `json:"children,omitempty"`
	Vars     map[string]interface{}     `json:"vars,omitempty"`
}

// GroupInfo provides information about groups
type GroupInfo struct {
	Groups map[string]GroupDetails `json:"groups"`
}

// GroupDetails provides details about a specific group
type GroupDetails struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Description string   `json:"description"`
	MemberCount int      `json:"member_count"`
	Members     []string `json:"members,omitempty"`
}

// filterManageableResources filters resources that can be managed with Ansible
func filterManageableResources(resources []export.ResourceExport) []export.ResourceExport {
	var manageable []export.ResourceExport
	
	for _, resource := range resources {
		if isResourceManageable(resource) {
			manageable = append(manageable, resource)
		}
	}
	
	return manageable
}

// isResourceManageable checks if a resource can be managed with Ansible
func isResourceManageable(resource export.ResourceExport) bool {
	// Must have connection information
	if resource.Metadata.IPAddress == "" && resource.Metadata.Hostname == "" {
		return false
	}
	
	// Must be a manageable resource type
	manageableTypes := []string{"vm", "lxc", "database", "lb", "server"}
	for _, manageable := range manageableTypes {
		if strings.Contains(resource.Type, manageable) {
			return true
		}
	}
	
	return false
}

// generateAnsibleInventory creates Ansible inventory from resources
func generateAnsibleInventory(resources []export.ResourceExport) *AnsibleInventory {
	inventory := &AnsibleInventory{
		Meta: AnsibleMeta{
			HostVars: make(map[string]map[string]interface{}),
		},
		Groups: make(map[string]AnsibleGroup),
	}
	
	// Track hosts and groups
	allHosts := []string{}
	groupMembers := make(map[string][]string)
	
	// Process each resource
	for _, resource := range resources {
		hostName := getHostName(resource)
		if hostName == "" {
			continue
		}
		
		allHosts = append(allHosts, hostName)
		
		// Generate host variables
		inventory.Meta.HostVars[hostName] = generateHostVariables(resource)
		
		// Add to groups
		for _, group := range resource.Metadata.Groups {
			groupMembers[group] = append(groupMembers[group], hostName)
		}
	}
	
	// Create groups
	for groupName, members := range groupMembers {
		inventory.Groups[groupName] = AnsibleGroup{
			Hosts: members,
			Vars:  generateGroupVariables(groupName),
		}
	}
	
	// Create 'all' group
	inventory.All = AnsibleGroup{
		Hosts: allHosts,
		Vars:  generateGlobalVariables(),
	}
	
	return inventory
}

// generateHostVariables generates variables for a specific host
func generateHostVariables(resource export.ResourceExport) map[string]interface{} {
	vars := make(map[string]interface{})
	
	// Connection variables
	if resource.Metadata.IPAddress != "" {
		vars["ansible_host"] = resource.Metadata.IPAddress
	}
	if resource.Metadata.Hostname != "" {
		vars["inventory_hostname"] = resource.Metadata.Hostname
	}
	
	// SSH configuration
	if resource.Metadata.SSHUser != "" {
		vars["ansible_user"] = resource.Metadata.SSHUser
	} else {
		vars["ansible_user"] = "root" // Default for VMs/containers
	}
	
	if resource.Metadata.SSHPort > 0 {
		vars["ansible_port"] = resource.Metadata.SSHPort
	} else {
		vars["ansible_port"] = 22 // Default SSH port
	}
	
	// RDB-specific variables
	vars["rdb_resource_type"] = resource.Type
	vars["rdb_resource_id"] = resource.ID
	vars["rdb_resource_name"] = resource.Name
	
	// Add resource properties as variables
	for key, value := range resource.Properties {
		if isUsefulVariable(key, value) {
			vars[fmt.Sprintf("rdb_%s", key)] = value
		}
	}
	
	// Add metadata
	if resource.Metadata.State != "" {
		vars["rdb_state"] = resource.Metadata.State
	}
	if resource.Metadata.Region != "" {
		vars["rdb_region"] = resource.Metadata.Region
	}
	if resource.Metadata.Environment != "" {
		vars["rdb_environment"] = resource.Metadata.Environment
	}
	
	// Add labels
	for key, value := range resource.Metadata.Labels {
		vars[fmt.Sprintf("rdb_label_%s", key)] = value
	}
	
	return vars
}

// generateGroupVariables generates variables for a group
func generateGroupVariables(groupName string) map[string]interface{} {
	vars := make(map[string]interface{})
	
	// Add group-specific variables based on group name
	if strings.Contains(groupName, "vm") {
		vars["ansible_connection"] = "ssh"
		vars["gather_facts"] = true
	}
	
	if strings.Contains(groupName, "lxc") {
		vars["ansible_connection"] = "ssh"
		vars["gather_facts"] = true
	}
	
	if strings.Contains(groupName, "database") {
		vars["gather_facts"] = false
	}
	
	return vars
}

// generateGlobalVariables generates global variables for all hosts
func generateGlobalVariables() map[string]interface{} {
	return map[string]interface{}{
		"ansible_ssh_common_args": "-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null",
		"ansible_timeout":         300,
		"rdb_managed":            true,
	}
}

// generateGroupInfo generates information about available groups
func generateGroupInfo(resources []export.ResourceExport, showMembers bool) *GroupInfo {
	groupInfo := &GroupInfo{
		Groups: make(map[string]GroupDetails),
	}
	
	// Count group membership
	groupCounts := make(map[string]int)
	groupMembers := make(map[string][]string)
	
	for _, resource := range resources {
		hostName := getHostName(resource)
		for _, group := range resource.Metadata.Groups {
			groupCounts[group]++
			if showMembers {
				groupMembers[group] = append(groupMembers[group], hostName)
			}
		}
	}
	
	// Generate group details
	for groupName, count := range groupCounts {
		details := GroupDetails{
			Name:        groupName,
			Type:        determineGroupType(groupName),
			Description: generateGroupDescription(groupName),
			MemberCount: count,
		}
		
		if showMembers {
			details.Members = groupMembers[groupName]
		}
		
		groupInfo.Groups[groupName] = details
	}
	
	return groupInfo
}

// Helper functions

// getHostName gets the best host identifier for inventory
func getHostName(resource export.ResourceExport) string {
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

// matchesHostIdentifier checks if a resource matches the given host identifier
func matchesHostIdentifier(resource export.ResourceExport, identifier string) bool {
	return resource.ID == identifier ||
		resource.Name == identifier ||
		resource.Metadata.Hostname == identifier ||
		resource.Metadata.IPAddress == identifier
}

// isUsefulVariable determines if a property should be included as an Ansible variable
func isUsefulVariable(key string, value interface{}) bool {
	if value == nil {
		return false
	}
	
	// Skip internal fields
	skipFields := []string{"created_at", "updated_at", "id", "user_id"}
	for _, skip := range skipFields {
		if key == skip {
			return false
		}
	}
	
	// Include useful fields
	usefulFields := []string{"cpu", "ram", "disk", "os", "image", "region", "environment"}
	for _, useful := range usefulFields {
		if key == useful {
			return true
		}
	}
	
	// Include short string values
	if str, ok := value.(string); ok {
		return len(str) > 0 && len(str) < 100
	}
	
	// Include numeric values
	switch value.(type) {
	case int, int64, float64:
		return true
	}
	
	return false
}

// determineGroupType determines the type of a group based on its name
func determineGroupType(groupName string) string {
	if strings.HasPrefix(groupName, "region_") {
		return "region"
	}
	if strings.HasPrefix(groupName, "env_") {
		return "environment"
	}
	if strings.HasPrefix(groupName, "os_") {
		return "operating_system"
	}
	if strings.Contains(groupName, "_") {
		return "state"
	}
	if groupName == "manageable" {
		return "capability"
	}
	return "resource_type"
}

// generateGroupDescription generates a description for a group
func generateGroupDescription(groupName string) string {
	switch {
	case strings.HasPrefix(groupName, "region_"):
		return fmt.Sprintf("Resources in %s region", strings.TrimPrefix(groupName, "region_"))
	case strings.HasPrefix(groupName, "env_"):
		return fmt.Sprintf("Resources in %s environment", strings.TrimPrefix(groupName, "env_"))
	case strings.HasPrefix(groupName, "os_"):
		return fmt.Sprintf("Resources running %s", strings.TrimPrefix(groupName, "os_"))
	case strings.Contains(groupName, "_"):
		parts := strings.Split(groupName, "_")
		return fmt.Sprintf("%s resources in %s state", parts[0], parts[1])
	case groupName == "manageable":
		return "Resources that can be managed with Ansible"
	case groupName == "servers":
		return "All server resources"
	case groupName == "virtual_machines":
		return "Virtual machine resources"
	case groupName == "containers":
		return "Container resources"
	default:
		return fmt.Sprintf("%s resources", strings.ReplaceAll(groupName, "_", " "))
	}
}

// outputInventory outputs inventory in the specified format
func outputInventory(data interface{}, format, outputFile string) error {
	var output []byte
	var err error
	
	switch format {
	case "yaml", "yml":
		// For YAML output, we'd need a YAML library
		// For now, use JSON as fallback
		fmt.Println("YAML output not yet implemented, using JSON")
		fallthrough
	case "json":
		output, err = json.MarshalIndent(data, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal JSON: %w", err)
		}
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}
	
	if outputFile != "" {
		err = writeToFile(outputFile, output)
		if err != nil {
			return fmt.Errorf("failed to write to file: %w", err)
		}
		fmt.Printf("Inventory written to: %s\n", outputFile)
	} else {
		fmt.Println(string(output))
	}
	
	return nil
}

// writeToFile writes data to a file
func writeToFile(_ string, _ []byte) error {
	return fmt.Errorf("file writing not implemented yet")
}