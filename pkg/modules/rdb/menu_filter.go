package rdb

import (
	"fmt"
	"sync"
	"time"

	"rdb-cli/pkg/api"
)

// MenuItem represents a menu item from the API
type MenuItem struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	Active bool   `json:"active"`
	Show   bool   `json:"show"`
}

// MenuFilter handles filtering resources based on user's accessible menu items
type MenuFilter struct {
	apiClient    *api.Client
	cache        map[string]bool
	cacheExpiry  time.Time
	cacheMutex   sync.RWMutex
	cacheTimeout time.Duration
	hasCached    bool
	module       *Module // Reference to parent module for GetResourceNameFromForm
}

// NewMenuFilter creates a new menu filter instance
func NewMenuFilter(apiClient *api.Client, module *Module) *MenuFilter {
	return &MenuFilter{
		apiClient:    apiClient,
		cache:        make(map[string]bool),
		cacheTimeout: 15 * time.Minute, // Cache for 15 minutes
		module:       module,
	}
}

// GetAccessibleResources returns a map of resource names that the user has access to
func (mf *MenuFilter) GetAccessibleResources() (map[string]bool, error) {
	mf.cacheMutex.RLock()
	if mf.hasCached && time.Now().Before(mf.cacheExpiry) {
		// Return cached result (even if empty - 0 resources is a valid cached result)
		result := make(map[string]bool, len(mf.cache))
		for k, v := range mf.cache {
			result[k] = v
		}
		mf.cacheMutex.RUnlock()
		return result, nil
	}
	mf.cacheMutex.RUnlock()

	// Fetch fresh data from API
	if mf.apiClient == nil {
		return nil, fmt.Errorf("API client is not initialized")
	}
	
	resp, err := mf.apiClient.GetMenuItems()
	if err != nil {
		// Return a more descriptive error with context
		return nil, fmt.Errorf("failed to fetch menu items from API - this may be due to network issues, authentication problems, or API unavailability: %w", err)
	}

	// Check if response is valid
	if resp == nil {
		return nil, fmt.Errorf("received empty response from menu items API")
	}

	// Parse the response data
	menuItems, err := mf.parseMenuItems(resp)
	if err != nil {
		return nil, fmt.Errorf("failed to parse menu items: %w", err)
	}

	// Build accessible resources map
	accessibleResources := make(map[string]bool)
	for _, item := range menuItems {
		if item.Active && item.Show {
			// Map menu item codes to resource names
			resourceNames := mf.mapMenuItemToResourceNames(item.Code)
			for _, resourceName := range resourceNames {
				accessibleResources[resourceName] = true
			}
		}
	}

	// Update cache
	mf.cacheMutex.Lock()
	mf.cache = accessibleResources
	mf.cacheExpiry = time.Now().Add(mf.cacheTimeout)
	mf.hasCached = true
	mf.cacheMutex.Unlock()

	return accessibleResources, nil
}

// parseMenuItems parses the API response into MenuItem structs
func (mf *MenuFilter) parseMenuItems(resp *api.ListResponse) ([]MenuItem, error) {
	var menuItems []MenuItem

	// Handle both old flat array format and new grouped format
	if dataSlice, ok := resp.Data.([]interface{}); ok {
		// Old flat array format
		menuItems = mf.extractMenuItemsFromSlice(dataSlice)
	} else if dataMap, ok := resp.Data.(map[string]interface{}); ok {
		// New grouped format from /prepare_navigation endpoint
		menuItems = mf.extractMenuItemsFromGroupedData(dataMap)
	}

	return menuItems, nil
}

// extractMenuItemsFromSlice extracts menu items from flat array format
func (mf *MenuFilter) extractMenuItemsFromSlice(dataSlice []interface{}) []MenuItem {
	var menuItems []MenuItem
	for _, item := range dataSlice {
		if itemMap, ok := item.(map[string]interface{}); ok {
			menuItem := mf.parseMenuItem(itemMap)
			menuItems = append(menuItems, menuItem)
		}
	}
	return menuItems
}

// extractMenuItemsFromGroupedData extracts menu items from grouped format
func (mf *MenuFilter) extractMenuItemsFromGroupedData(dataMap map[string]interface{}) []MenuItem {
	var menuItems []MenuItem
	for _, groupData := range dataMap {
		if groupMap, ok := groupData.(map[string]interface{}); ok {
			for _, itemData := range groupMap {
				if itemMap, ok := itemData.(map[string]interface{}); ok {
					menuItem := mf.parseMenuItem(itemMap)
					menuItems = append(menuItems, menuItem)
				}
			}
		}
	}
	return menuItems
}

// parseMenuItem parses a single menu item from a map
func (mf *MenuFilter) parseMenuItem(itemMap map[string]interface{}) MenuItem {
	menuItem := MenuItem{}
	
	if code, ok := itemMap["code"].(string); ok {
		menuItem.Code = code
	}
	if name, ok := itemMap["name"].(string); ok {
		menuItem.Name = name
	}
	if url, ok := itemMap["url"].(string); ok {
		menuItem.URL = url
	}
	
	// Handle active field - it might be int or bool
	if activeInt, ok := itemMap["active"].(float64); ok {
		menuItem.Active = activeInt == 1
	} else if activeBool, ok := itemMap["active"].(bool); ok {
		menuItem.Active = activeBool
	}
	
	// Handle show field - it might be int or bool
	if showInt, ok := itemMap["show"].(float64); ok {
		menuItem.Show = showInt == 1
	} else if showBool, ok := itemMap["show"].(bool); ok {
		menuItem.Show = showBool
	}

	return menuItem
}

// mapMenuItemToResourceNames maps menu item codes to CLI resource names
// This reuses the module's GetResourceNameFromForm method to ensure consistency
func (mf *MenuFilter) mapMenuItemToResourceNames(menuItemCode string) []string {
	// Reuse the module's conversion logic to avoid code duplication
	resourceName := mf.module.GetResourceNameFromForm(menuItemCode)
	return []string{resourceName}
}

// IsResourceAccessible checks if a specific resource is accessible to the user
func (mf *MenuFilter) IsResourceAccessible(resourceName string) (bool, error) {
	accessibleResources, err := mf.GetAccessibleResources()
	if err != nil {
		return false, err
	}

	return accessibleResources[resourceName], nil
}

// FilterResourceNames filters a list of resource names based on accessibility
func (mf *MenuFilter) FilterResourceNames(resourceNames []string) ([]string, error) {
	accessibleResources, err := mf.GetAccessibleResources()
	if err != nil {
		return nil, err
	}

	var filteredNames []string
	for _, name := range resourceNames {
		if accessibleResources[name] {
			filteredNames = append(filteredNames, name)
		}
	}

	return filteredNames, nil
}

// ClearCache clears the cached menu items, forcing a fresh fetch on next request
func (mf *MenuFilter) ClearCache() {
	mf.cacheMutex.Lock()
	defer mf.cacheMutex.Unlock()
	
	// Clear existing map instead of recreating it
	for k := range mf.cache {
		delete(mf.cache, k)
	}
	mf.cacheExpiry = time.Time{}
	mf.hasCached = false
}

// GetAccessibleResourcesWithFallback returns accessible resources, or all resources if filtering fails
func (mf *MenuFilter) GetAccessibleResourcesWithFallback(allResourceNames []string) ([]string, bool, error) {
	accessibleResources, err := mf.GetAccessibleResources()
	if err != nil {
		// Return all resources as fallback
		return allResourceNames, false, err
	}

	// Filter based on accessible resources
	var filteredNames []string
	for _, name := range allResourceNames {
		if accessibleResources[name] {
			filteredNames = append(filteredNames, name)
		}
	}

	return filteredNames, true, nil
}