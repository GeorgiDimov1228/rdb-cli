package iac

import (
	"strings"
	"testing"
)

func TestDependencyGraph_AddResource(t *testing.T) {
	dg := NewDependencyGraph()

	// Add resources with dependencies
	spec1 := ResourceSpec{
		Type: "vpc",
		Name: "my-vpc",
		Fields: map[string]interface{}{
			"name": "production-vpc",
		},
	}

	spec2 := ResourceSpec{
		Type: "subnet",
		Name: "my-subnet",
		Fields: map[string]interface{}{
			"vpc_id": "my-vpc",  // References my-vpc
			"name":   "subnet-1",
		},
	}

	spec3 := ResourceSpec{
		Type: "client_vm",
		Name: "my-vm",
		Fields: map[string]interface{}{
			"subnet_id": "my-subnet",  // References my-subnet
			"hostname":  "test-vm",
		},
	}

	// Add resources
	err := dg.AddResource("my-vpc", spec1)
	if err != nil {
		t.Fatalf("Failed to add vpc: %v", err)
	}

	err = dg.AddResource("my-subnet", spec2)
	if err != nil {
		t.Fatalf("Failed to add subnet: %v", err)
	}

	err = dg.AddResource("my-vm", spec3)
	if err != nil {
		t.Fatalf("Failed to add vm: %v", err)
	}

	// Resolve dependencies after all resources are added
	dg.ResolveDependencies()

	// Verify dependencies
	subnetDeps := dg.GetResourceDependencies("my-subnet")
	if len(subnetDeps) == 0 {
		t.Error("Subnet should have dependencies")
	}

	vmDeps := dg.GetResourceDependencies("my-vm")
	if len(vmDeps) == 0 {
		t.Error("VM should have dependencies")
	}

	vpcDeps := dg.GetResourceDependencies("my-vpc")
	if len(vpcDeps) != 0 {
		t.Error("VPC should have no dependencies")
	}
}

func TestDependencyGraph_DuplicateResource(t *testing.T) {
	dg := NewDependencyGraph()

	spec := ResourceSpec{
		Type:   "vpc",
		Name:   "my-vpc",
		Fields: map[string]interface{}{},
	}

	// Add resource
	err := dg.AddResource("my-vpc", spec)
	if err != nil {
		t.Fatalf("Failed to add resource: %v", err)
	}

	// Try to add duplicate
	err = dg.AddResource("my-vpc", spec)
	if err == nil {
		t.Error("Should error on duplicate resource name")
	}
	if !strings.Contains(err.Error(), "duplicate resource name") {
		t.Errorf("Expected duplicate resource error, got: %v", err)
	}
}

func TestDependencyGraph_ValidateDependencies(t *testing.T) {
	tests := []struct {
		name      string
		resources map[string]ResourceSpec
		wantErr   bool
		errMsg    string
	}{
		{
			name: "valid dependencies",
			resources: map[string]ResourceSpec{
				"vpc": {
					Type:   "vpc",
					Fields: map[string]interface{}{"name": "vpc"},
				},
				"subnet": {
					Type:   "subnet",
					Fields: map[string]interface{}{"vpc_id": "vpc"},
				},
			},
			wantErr: false,
		},
		{
			name: "missing dependency",
			resources: map[string]ResourceSpec{
				"subnet": {
					Type:   "subnet",
					Fields: map[string]interface{}{"vpc_id": "nonexistent-vpc"},
				},
			},
			wantErr: false, // Won't error because it might just be a regular value
		},
		{
			name: "circular dependency",
			resources: map[string]ResourceSpec{
				"resource-a": {
					Type:   "vpc",
					Fields: map[string]interface{}{"depends_on": "resource-b"},
				},
				"resource-b": {
					Type:   "subnet",
					Fields: map[string]interface{}{"depends_on": "resource-a"},
				},
			},
			wantErr: true,
			errMsg:  "circular dependency",
		},
		{
			name: "three-way circular dependency",
			resources: map[string]ResourceSpec{
				"resource-a": {
					Type:   "vpc",
					Fields: map[string]interface{}{"ref": "resource-b"},
				},
				"resource-b": {
					Type:   "subnet",
					Fields: map[string]interface{}{"ref": "resource-c"},
				},
				"resource-c": {
					Type:   "vm",
					Fields: map[string]interface{}{"ref": "resource-a"},
				},
			},
			wantErr: true,
			errMsg:  "circular dependency",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dg := NewDependencyGraph()

			// Add all resources
			for name, spec := range tt.resources {
				if err := dg.AddResource(name, spec); err != nil {
					t.Fatalf("Failed to add resource %s: %v", name, err)
				}
			}

			// Resolve dependencies after all resources are added
			dg.ResolveDependencies()

			// Validate
			err := dg.ValidateDependencies()
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateDependencies() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("ValidateDependencies() error = %v, want error containing %s", err, tt.errMsg)
			}
		})
	}
}

func TestDependencyGraph_GetExecutionOrder(t *testing.T) {
	dg := NewDependencyGraph()

	// Create a dependency chain: vpc -> subnet -> vm
	resources := map[string]ResourceSpec{
		"my-vpc": {
			Type:   "vpc",
			Fields: map[string]interface{}{"name": "vpc"},
		},
		"my-subnet": {
			Type:   "subnet",
			Fields: map[string]interface{}{"vpc_id": "my-vpc"},
		},
		"my-vm": {
			Type:   "client_vm",
			Fields: map[string]interface{}{"subnet_id": "my-subnet"},
		},
	}

	// Add resources
	for name, spec := range resources {
		if err := dg.AddResource(name, spec); err != nil {
			t.Fatalf("Failed to add resource %s: %v", name, err)
		}
	}

	// Resolve dependencies after all resources are added
	dg.ResolveDependencies()

	// Get execution order
	order, err := dg.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed: %v", err)
	}

	if len(order) != 3 {
		t.Errorf("Expected 3 resources in order, got %d", len(order))
	}

	// Debug output
	t.Logf("Execution order: %v", order)

	// Verify order: vpc should come before subnet, subnet before vm
	vpcIndex := indexOf(order, "my-vpc")
	subnetIndex := indexOf(order, "my-subnet")
	vmIndex := indexOf(order, "my-vm")

	if vpcIndex == -1 || subnetIndex == -1 || vmIndex == -1 {
		t.Errorf("Missing resources in execution order: %v", order)
	}

	if vpcIndex > subnetIndex {
		t.Errorf("VPC should be created before subnet. Order: %v (vpc index: %d, subnet index: %d)", order, vpcIndex, subnetIndex)
	}
	if subnetIndex > vmIndex {
		t.Errorf("Subnet should be created before VM. Order: %v (subnet index: %d, vm index: %d)", order, subnetIndex, vmIndex)
	}
}

func TestDependencyGraph_ComplexDependencies(t *testing.T) {
	dg := NewDependencyGraph()

	// Create a more complex dependency graph
	//      vpc1     vpc2
	//       |  \    /  |
	//       |   \  /   |
	//    subnet1 X  subnet2
	//       |   / \    |
	//       |  /   \   |
	//       vm1     vm2

	resources := map[string]ResourceSpec{
		"vpc1": {
			Type:   "vpc",
			Fields: map[string]interface{}{"name": "vpc1"},
		},
		"vpc2": {
			Type:   "vpc",
			Fields: map[string]interface{}{"name": "vpc2"},
		},
		"subnet1": {
			Type: "subnet",
			Fields: map[string]interface{}{
				"vpc_id": "vpc1",
				"peer":   "subnet2", // Cross reference
			},
		},
		"subnet2": {
			Type: "subnet",
			Fields: map[string]interface{}{
				"vpc_id": "vpc2",
				"peer":   "subnet1", // Cross reference
			},
		},
		"vm1": {
			Type: "client_vm",
			Fields: map[string]interface{}{
				"subnet_id": "subnet1",
			},
		},
		"vm2": {
			Type: "client_vm",
			Fields: map[string]interface{}{
				"subnet_id": "subnet2",
			},
		},
	}

	// Add resources
	for name, spec := range resources {
		if err := dg.AddResource(name, spec); err != nil {
			t.Fatalf("Failed to add resource %s: %v", name, err)
		}
	}

	// Resolve dependencies after all resources are added
	dg.ResolveDependencies()

	// This should detect the circular dependency between subnet1 and subnet2
	err := dg.ValidateDependencies()
	if err == nil {
		t.Error("Expected circular dependency error")
	} else if !strings.Contains(err.Error(), "circular") {
		t.Errorf("Expected circular dependency error, got: %v", err)
	}
}

func TestDependencyGraph_GetResourceDependents(t *testing.T) {
	dg := NewDependencyGraph()

	resources := map[string]ResourceSpec{
		"vpc": {
			Type:   "vpc",
			Fields: map[string]interface{}{"name": "vpc"},
		},
		"subnet1": {
			Type:   "subnet",
			Fields: map[string]interface{}{"vpc_id": "vpc"},
		},
		"subnet2": {
			Type:   "subnet",
			Fields: map[string]interface{}{"vpc_id": "vpc"},
		},
		"vm": {
			Type:   "client_vm",
			Fields: map[string]interface{}{"subnet_id": "subnet1"},
		},
	}

	// Add resources
	for name, spec := range resources {
		if err := dg.AddResource(name, spec); err != nil {
			t.Fatalf("Failed to add resource %s: %v", name, err)
		}
	}

	// Resolve dependencies after all resources are added
	dg.ResolveDependencies()

	// Check dependents of vpc
	vpcDependents := dg.GetResourceDependents("vpc")
	if len(vpcDependents) != 2 {
		t.Errorf("Expected 2 dependents for vpc, got %d", len(vpcDependents))
	}

	// Check dependents of subnet1
	subnet1Dependents := dg.GetResourceDependents("subnet1")
	if len(subnet1Dependents) != 1 {
		t.Errorf("Expected 1 dependent for subnet1, got %d", len(subnet1Dependents))
	}

	// Check dependents of vm (should have none)
	vmDependents := dg.GetResourceDependents("vm")
	if len(vmDependents) != 0 {
		t.Errorf("Expected 0 dependents for vm, got %d", len(vmDependents))
	}
}

func TestDependencyGraph_Clear(t *testing.T) {
	dg := NewDependencyGraph()

	// Add a resource
	spec := ResourceSpec{
		Type:   "vpc",
		Fields: map[string]interface{}{},
	}
	dg.AddResource("vpc", spec)

	// Verify it exists
	if len(dg.nodes) != 1 {
		t.Error("Resource not added")
	}

	// Clear
	dg.Clear()

	// Verify cleared
	if len(dg.nodes) != 0 {
		t.Error("Graph not cleared")
	}
	if len(dg.dependencies) != 0 {
		t.Error("Dependencies not cleared")
	}
	if len(dg.dependents) != 0 {
		t.Error("Dependents not cleared")
	}
}

// Helper function
func indexOf(slice []string, item string) int {
	for i, v := range slice {
		if v == item {
			return i
		}
	}
	return -1
}