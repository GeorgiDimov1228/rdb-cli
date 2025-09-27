package iac

import (
	"fmt"
	"sort"
	"strings"
)

// DependencyGraph represents resource dependencies
type DependencyGraph struct {
	nodes        map[string]*ResourceNode
	dependencies map[string][]string // resource -> list of resources it depends on
	dependents   map[string][]string // resource -> list of resources that depend on it
}

// ResourceNode represents a resource in the dependency graph
type ResourceNode struct {
	Name         string
	Type         string
	Fields       map[string]interface{}
	Dependencies []string
	Visited      bool
	InStack      bool // For cycle detection
}

// NewDependencyGraph creates a new dependency graph
func NewDependencyGraph() *DependencyGraph {
	return &DependencyGraph{
		nodes:        make(map[string]*ResourceNode),
		dependencies: make(map[string][]string),
		dependents:   make(map[string][]string),
	}
}

// AddResource adds a resource to the dependency graph
func (dg *DependencyGraph) AddResource(name string, spec ResourceSpec) error {
	if _, exists := dg.nodes[name]; exists {
		return fmt.Errorf("duplicate resource name: %s", name)
	}

	node := &ResourceNode{
		Name:         name,
		Type:         spec.Type,
		Fields:       spec.Fields,
		Dependencies: make([]string, 0),
	}

	// Store node first (dependencies will be resolved later)
	dg.nodes[name] = node

	return nil
}

// ResolveDependencies should be called after all resources are added
func (dg *DependencyGraph) ResolveDependencies() {
	// Clear existing dependency maps
	dg.dependencies = make(map[string][]string)
	dg.dependents = make(map[string][]string)

	// Now resolve dependencies for each resource
	for name, node := range dg.nodes {
		node.Dependencies = make([]string, 0)

		// Find dependencies by scanning field values for references
		for fieldName, fieldValue := range node.Fields {
			if dep := dg.extractDependency(fieldName, fieldValue); dep != "" {
				node.Dependencies = append(node.Dependencies, dep)
			}

			// Check for nested references (e.g., in arrays or complex objects)
			if dg.isComplexField(fieldValue) {
				deps := dg.extractComplexDependencies(fieldName, fieldValue)
				node.Dependencies = append(node.Dependencies, deps...)
			}
		}

		// Remove duplicates from dependencies
		node.Dependencies = dg.uniqueStrings(node.Dependencies)

		// Update dependency maps
		dg.dependencies[name] = node.Dependencies

		// Update dependents map (only for dependencies that exist in the graph)
		for _, dep := range node.Dependencies {
			if _, exists := dg.nodes[dep]; exists {
				if dg.dependents[dep] == nil {
					dg.dependents[dep] = make([]string, 0)
				}
				dg.dependents[dep] = append(dg.dependents[dep], name)
			}
		}
	}
}

// extractDependency extracts a resource reference from a field value
func (dg *DependencyGraph) extractDependency(fieldName string, value interface{}) string {
	// Check if value is a string that looks like a resource reference
	if str, ok := value.(string); ok {
		// Only consider it a reference if the field name suggests it's an ID field
		// and the value looks like a resource reference
		if dg.isIDField(fieldName) && dg.isResourceReference(str) {
			return str
		}
	}
	return ""
}

// isIDField checks if a field name suggests it references another resource
func (dg *DependencyGraph) isIDField(fieldName string) bool {
	// Common patterns for ID fields that reference other resources
	// Note: "name" by itself is not a reference field - it's the resource's own name
	return strings.HasSuffix(fieldName, "_id") ||
		strings.HasSuffix(fieldName, "_ref") ||
		(strings.HasSuffix(fieldName, "_name") && fieldName != "name") || // Exclude plain "name" field
		fieldName == "vpc" || fieldName == "subnet" || fieldName == "network" ||
		fieldName == "depends_on" || fieldName == "ref" || // For testing and explicit dependencies
		fieldName == "peer" // For peer references between resources
}

// isResourceReference checks if a string looks like a resource reference
func (dg *DependencyGraph) isResourceReference(value string) bool {
	// Skip obvious non-references
	if value == "" || strings.Contains(value, " ") || strings.Contains(value, "\n") {
		return false
	}

	// Skip if it's clearly a regular value (numbers, booleans, etc.)
	if value == "true" || value == "false" || isNumeric(value) {
		return false
	}

	// Skip URLs and emails
	if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") ||
		strings.Contains(value, "@") || strings.Contains(value, ".com") {
		return false
	}

	// A value is a resource reference only if it EXACTLY matches the name
	// of another resource defined in the graph.
	_, exists := dg.nodes[value]
	return exists
}

// isComplexField checks if a field contains complex data (array, map, etc.)
func (dg *DependencyGraph) isComplexField(value interface{}) bool {
	switch value.(type) {
	case []interface{}, map[string]interface{}:
		return true
	default:
		return false
	}
}

// extractComplexDependencies extracts dependencies from complex field values
func (dg *DependencyGraph) extractComplexDependencies(fieldName string, value interface{}) []string {
	deps := make([]string, 0)

	switch v := value.(type) {
	case []interface{}:
		// Array of values - use parent field name for all items
		for _, item := range v {
			if dep := dg.extractDependency(fieldName, item); dep != "" {
				deps = append(deps, dep)
			}
			if dg.isComplexField(item) {
				deps = append(deps, dg.extractComplexDependencies(fieldName, item)...)
			}
		}
	case map[string]interface{}:
		// Map of values - use sub-field names for proper context
		for subFieldName, val := range v {
			if dep := dg.extractDependency(subFieldName, val); dep != "" {
				deps = append(deps, dep)
			}
			if dg.isComplexField(val) {
				deps = append(deps, dg.extractComplexDependencies(subFieldName, val)...)
			}
		}
	}

	return deps
}

// ValidateDependencies checks if all dependencies exist and there are no cycles
func (dg *DependencyGraph) ValidateDependencies() error {
	// Check for missing dependencies
	for resourceName, deps := range dg.dependencies {
		for _, dep := range deps {
			if _, exists := dg.nodes[dep]; !exists {
				// This might not be a real dependency, just a value that looks like one
				// Only report error if it's clearly meant to be a reference
				if dg.looksLikeIntendedReference(dep, resourceName) {
					return fmt.Errorf("resource '%s' depends on non-existent resource '%s'", resourceName, dep)
				}
			}
		}
	}

	// Check for cycles
	if err := dg.detectCycles(); err != nil {
		return err
	}

	return nil
}

// looksLikeIntendedReference checks if a value is likely an intended resource reference
func (dg *DependencyGraph) looksLikeIntendedReference(value, resourceName string) bool {
	// If it matches a naming pattern similar to our resource names, it's likely intended as a reference
	for nodeName := range dg.nodes {
		// Check if the value is similar to existing resource names
		if strings.HasPrefix(nodeName, value) || strings.HasPrefix(value, nodeName) {
			return true
		}
	}

	// Check if it's in a field that typically contains references
	// This would require field name context, which we don't have here
	// For now, be conservative and don't flag as error
	return false
}

// detectCycles uses DFS to detect cycles in the dependency graph
func (dg *DependencyGraph) detectCycles() error {
	// Reset visited flags
	for _, node := range dg.nodes {
		node.Visited = false
		node.InStack = false
	}

	// Check each node
	for name, node := range dg.nodes {
		if !node.Visited {
			if cycle := dg.detectCyclesFromNode(name, []string{}); cycle != nil {
				return fmt.Errorf("circular dependency detected: %s", strings.Join(cycle, " -> "))
			}
		}
	}

	return nil
}

// detectCyclesFromNode performs DFS from a specific node to detect cycles
func (dg *DependencyGraph) detectCyclesFromNode(nodeName string, path []string) []string {
	node := dg.nodes[nodeName]
	if node == nil {
		return nil
	}

	// If we're already in the stack, we found a cycle
	if node.InStack {
		// Find where the cycle starts
		cycleStart := -1
		for i, n := range path {
			if n == nodeName {
				cycleStart = i
				break
			}
		}
		if cycleStart >= 0 {
			cycle := append(path[cycleStart:], nodeName)
			return cycle
		}
		return append(path, nodeName)
	}

	if node.Visited {
		return nil
	}

	node.Visited = true
	node.InStack = true
	path = append(path, nodeName)

	// Check dependencies
	for _, dep := range node.Dependencies {
		if dg.nodes[dep] != nil { // Only check actual resources
			if cycle := dg.detectCyclesFromNode(dep, path); cycle != nil {
				return cycle
			}
		}
	}

	node.InStack = false
	return nil
}

// GetExecutionOrder returns resources in the order they should be created
func (dg *DependencyGraph) GetExecutionOrder() ([]string, error) {
	// Validate dependencies first
	if err := dg.ValidateDependencies(); err != nil {
		return nil, err
	}

	// Use Kahn's algorithm for topological sorting
	result := make([]string, 0)
	inDegree := make(map[string]int)

	// Calculate in-degrees (only count dependencies that exist in the graph)
	for name, node := range dg.nodes {
		count := 0
		for _, dep := range node.Dependencies {
			if _, exists := dg.nodes[dep]; exists {
				count++
			}
		}
		inDegree[name] = count
	}

	// Find nodes with no dependencies
	queue := make([]string, 0)
	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, name)
		}
	}

	// Sort queue for deterministic ordering
	sort.Strings(queue)

	// Process nodes
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// Update in-degrees of dependent nodes
		if deps, exists := dg.dependents[current]; exists {
			for _, dep := range deps {
				inDegree[dep]--
				if inDegree[dep] == 0 {
					queue = append(queue, dep)
					// Keep queue sorted for deterministic ordering
					sort.Strings(queue)
				}
			}
		}
	}

	// Check if we processed all nodes
	if len(result) != len(dg.nodes) {
		// Find nodes that were not processed (part of a cycle or dependent on a cycle)
		unprocessed := []string{}
		processed := make(map[string]bool)
		for _, nodeName := range result {
			processed[nodeName] = true
		}
		for nodeName := range dg.nodes {
			if !processed[nodeName] {
				unprocessed = append(unprocessed, nodeName)
			}
		}
		sort.Strings(unprocessed)
		return nil, fmt.Errorf("failed to determine execution order (possible circular dependency involving: %s)", strings.Join(unprocessed, ", "))
	}

	return result, nil
}

// GetResourceDependencies returns the direct dependencies of a resource
func (dg *DependencyGraph) GetResourceDependencies(resourceName string) []string {
	if deps, exists := dg.dependencies[resourceName]; exists {
		// Filter to only return actual resource dependencies
		actualDeps := make([]string, 0)
		for _, dep := range deps {
			if _, exists := dg.nodes[dep]; exists {
				actualDeps = append(actualDeps, dep)
			}
		}
		return actualDeps
	}
	return []string{}
}

// GetResourceDependents returns resources that depend on the given resource
func (dg *DependencyGraph) GetResourceDependents(resourceName string) []string {
	if deps, exists := dg.dependents[resourceName]; exists {
		return deps
	}
	return []string{}
}

// uniqueStrings returns unique strings from a slice
func (dg *DependencyGraph) uniqueStrings(strings []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0)

	for _, s := range strings {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}

	return result
}

// Clear resets the dependency graph
func (dg *DependencyGraph) Clear() {
	dg.nodes = make(map[string]*ResourceNode)
	dg.dependencies = make(map[string][]string)
	dg.dependents = make(map[string][]string)
}
