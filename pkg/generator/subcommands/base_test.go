package subcommands

import (
	"testing"

	"rdb-cli/pkg/api"
	"rdb-cli/pkg/modules/rdb"
)

func TestNewBaseGenerator(t *testing.T) {
	module := &rdb.Module{
		Name: "test",
	}
	apiClient := &api.Client{}
	
	baseGen := NewBaseGenerator(module, apiClient)
	
	if baseGen == nil {
		t.Error("NewBaseGenerator should return non-nil generator")
	}
	
	if baseGen.Module != module {
		t.Error("BaseGenerator should store the module reference")
	}
	
	if baseGen.APIClient != apiClient {
		t.Error("BaseGenerator should store the API client reference")
	}
}

func TestBaseGenerator_Fields(t *testing.T) {
	module := &rdb.Module{
		Name: "test",
	}
	apiClient := &api.Client{}
	
	baseGen := NewBaseGenerator(module, apiClient)
	
	if baseGen.Module != module {
		t.Error("Module field should be accessible and match the input")
	}
	
	if baseGen.APIClient != apiClient {
		t.Error("APIClient field should be accessible and match the input")
	}
}