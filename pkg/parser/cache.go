package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// FormCache provides caching for form definitions to avoid repeated file I/O
type FormCache struct {
	cache    map[string]*FormDefinition
	modTimes map[string]time.Time
	mutex    sync.RWMutex
}

// Global cache instance
var globalFormCache = &FormCache{
	cache:    make(map[string]*FormDefinition),
	modTimes: make(map[string]time.Time),
}

// GetFormDefinition returns a cached form definition or loads it if not cached/outdated
func (c *FormCache) GetFormDefinition(filePath string) (*FormDefinition, error) {
	c.mutex.RLock()
	
	// Check if file exists and get modification time
	stat, err := os.Stat(filePath)
	if err != nil {
		c.mutex.RUnlock()
		return nil, err
	}
	
	// Check if we have a cached version that's still valid
	if cached, exists := c.cache[filePath]; exists {
		if cachedModTime, hasModTime := c.modTimes[filePath]; hasModTime {
			if cachedModTime.Equal(stat.ModTime()) {
				c.mutex.RUnlock()
				return cached, nil // Return cached version
			}
		}
	}
	
	c.mutex.RUnlock()
	
	// Need to load fresh - acquire write lock
	c.mutex.Lock()
	defer c.mutex.Unlock()
	
	// Double-check in case another goroutine loaded it while we were waiting
	if cached, exists := c.cache[filePath]; exists {
		if cachedModTime, hasModTime := c.modTimes[filePath]; hasModTime {
			if cachedModTime.Equal(stat.ModTime()) {
				return cached, nil
			}
		}
	}
	
	// Load fresh from disk
	formDef, err := loadFormDefinitionUncached(filePath)
	if err != nil {
		return nil, err
	}
	
	// Cache the result
	c.cache[filePath] = formDef
	c.modTimes[filePath] = stat.ModTime()
	
	return formDef, nil
}

// ClearCache clears all cached form definitions (useful for testing)
func (c *FormCache) ClearCache() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	
	c.cache = make(map[string]*FormDefinition)
	c.modTimes = make(map[string]time.Time)
}

// GetCacheStats returns cache statistics for monitoring
func (c *FormCache) GetCacheStats() (cached int, totalRequests int) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	
	return len(c.cache), len(c.cache) // Simple stats for now
}

// LoadFormDefinitionCached loads a form definition with caching
func LoadFormDefinitionCached(filePath string) (*FormDefinition, error) {
	return globalFormCache.GetFormDefinition(filePath)
}

// loadFormDefinitionUncached is the original LoadFormDefinition function without caching
func loadFormDefinitionUncached(filePath string) (*FormDefinition, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	var formDef FormDefinition
	if err := json.Unmarshal(data, &formDef); err != nil {
		return nil, fmt.Errorf("failed to parse JSON from %s: %w", filePath, err)
	}

	// Initialize empty maps if they are nil
	if formDef.EditFields == nil {
		formDef.EditFields = make(map[string]Field)
	}
	if formDef.FilterFields == nil {
		formDef.FilterFields = make(map[string]Field)
	}
	if formDef.ListFields == nil {
		formDef.ListFields = make(map[string]Field)
	}
	if formDef.ViewFields == nil {
		formDef.ViewFields = make(map[string]Field)
	}
	if formDef.QuickFields == nil {
		formDef.QuickFields = make(map[string]QuickField)
	}

	return &formDef, nil
}