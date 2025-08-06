#!/usr/bin/env python3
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
