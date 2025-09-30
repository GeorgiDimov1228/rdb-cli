package resources

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"rdb-cli/pkg/config"
	"rdb-cli/pkg/parser"
)

// ResourceMetadata stores lightweight resource info without full form definition
type ResourceMetadata struct {
	Name       string   `json:"name"`
	Title      string   `json:"title"`
	Module     string   `json:"module"`
	Operations []string `json:"operations"`
	FieldCount int      `json:"field_count"`
	HasActions bool     `json:"has_actions"`
}

// ModuleLoader defines how to load forms for a module
type ModuleLoader struct {
	Path   string
	Module string
}

// Loader handles lazy loading of form definitions with caching
type Loader struct {
	config     *config.Config
	formCache  map[string]*parser.FormDefinition
	cacheMutex sync.RWMutex
	metadata   map[string]*ResourceMetadata
	loaders    map[string]ModuleLoader
	stderr     *os.File
}

// NewLoader creates a new resource loader
func NewLoader(cfg *config.Config) *Loader {
	return &Loader{
		config:    cfg,
		formCache: make(map[string]*parser.FormDefinition),
		metadata:  make(map[string]*ResourceMetadata),
		loaders: map[string]ModuleLoader{
			"common": {Path: "modules/rdb/rdb-common-resources/forms", Module: "common"},
			"host":   {Path: "modules/rdb/rdb-host-resources/forms", Module: "host"},
			"sell":   {Path: "modules/rdb/rdb-sell-resources/forms", Module: "sell"},
		},
		stderr: os.Stderr,
	}
}

// LoadMetadata loads only lightweight metadata for all resources
func (l *Loader) LoadMetadata() error {
	startTime := time.Now()

	for moduleName, loader := range l.loaders {
		pattern := filepath.Join(loader.Path, "*.json")
		files, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}

		for _, file := range files {
			// Read only necessary fields using streaming JSON
			metadata, err := l.extractMetadata(file, moduleName)
			if err != nil {
				continue
			}

			resourceName := strings.TrimSuffix(filepath.Base(file), ".json")
			l.metadata[resourceName] = metadata
		}
	}

	if l.config.Debug.Enabled {
		fmt.Fprintf(l.stderr, "Loaded metadata for %d resources in %v\n",
			len(l.metadata), time.Since(startTime))
	}

	return nil
}

// extractMetadata quickly extracts just the metadata we need
func (l *Loader) extractMetadata(filepath string, module string) (*ResourceMetadata, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Use streaming parser to avoid loading entire JSON
	decoder := json.NewDecoder(file)

	var partial struct {
		Form struct {
			Title string `json:"title"`
			Code  string `json:"code"`
		} `json:"form"`
		EditFields map[string]interface{} `json:"edit_fields"`
		Actions    interface{}            `json:"actions"`
	}

	if err := decoder.Decode(&partial); err != nil {
		return nil, err
	}

	operations := []string{"list", "view"}
	if len(partial.EditFields) > 0 {
		operations = append(operations, "create", "update", "delete")
	}

	return &ResourceMetadata{
		Name:       partial.Form.Code,
		Title:      partial.Form.Title,
		Module:     module,
		Operations: operations,
		FieldCount: len(partial.EditFields),
		HasActions: partial.Actions != nil,
	}, nil
}

// LoadForm loads a specific form definition on demand
func (l *Loader) LoadForm(resourceName string) (*parser.FormDefinition, error) {
	// Check cache first
	l.cacheMutex.RLock()
	if cached, exists := l.formCache[resourceName]; exists {
		l.cacheMutex.RUnlock()
		return cached, nil
	}
	l.cacheMutex.RUnlock()

	// Find and load the form
	metadata, exists := l.metadata[resourceName]
	if !exists {
		return nil, fmt.Errorf("resource not found: %s", resourceName)
	}

	loader := l.loaders[metadata.Module]
	filepath := filepath.Join(loader.Path, resourceName+".json")

	// Load and parse the specific form
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	var formDef parser.FormDefinition
	if err := json.Unmarshal(data, &formDef); err != nil {
		return nil, err
	}

	// Cache it
	l.cacheMutex.Lock()
	l.formCache[resourceName] = &formDef
	l.cacheMutex.Unlock()

	if l.config.Debug.Enabled {
		fmt.Fprintf(l.stderr, "Lazy loaded form: %s\n", resourceName)
	}

	return &formDef, nil
}

// GetMetadata returns metadata for a specific resource
func (l *Loader) GetMetadata(resourceName string) (*ResourceMetadata, bool) {
	meta, exists := l.metadata[resourceName]
	return meta, exists
}

// GetAllMetadata returns all resource metadata
func (l *Loader) GetAllMetadata() map[string]*ResourceMetadata {
	return l.metadata
}