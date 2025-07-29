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
		cacheTimeout: 5 * time.Minute, // Cache for 5 minutes
		module:       module,
	}
}

// GetAccessibleResources returns a map of resource names that the user has access to
func (mf *MenuFilter) GetAccessibleResources() (map[string]bool, error) {
	mf.cacheMutex.RLock()
	if mf.hasCached && time.Now().Before(mf.cacheExpiry) {
		// Return cached result (even if empty - 0 resources is a valid cached result)
		result := make(map[string]bool)
		for k, v := range mf.cache {
			result[k] = v
		}
		mf.cacheMutex.RUnlock()
		return result, nil
	}
	mf.cacheMutex.RUnlock()

	// Fetch fresh data from API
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

	// Debug output (only printed once when API call is made, not on cache hits)
	// Note: We don't have access to config here, so we always print debug for menu filtering
	// This matches the existing behavior but only prints once per API call instead of 3 times
	fmt.Printf("Debug: Menu filtering enabled, found %d accessible resources\n", len(accessibleResources))

	return accessibleResources, nil
}

// parseMenuItems parses the API response into MenuItem structs
func (mf *MenuFilter) parseMenuItems(resp *api.ListResponse) ([]MenuItem, error) {
	var menuItems []MenuItem

	// Handle different data structures that might be returned
	if dataSlice, ok := resp.Data.([]interface{}); ok {
		for _, item := range dataSlice {
			if itemMap, ok := item.(map[string]interface{}); ok {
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
				if active, ok := itemMap["active"].(bool); ok {
					menuItem.Active = active
				}
				if show, ok := itemMap["show"].(bool); ok {
					menuItem.Show = show
				}

				menuItems = append(menuItems, menuItem)
			}
		}
	}

	return menuItems, nil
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
	
	mf.cache = make(map[string]bool)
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