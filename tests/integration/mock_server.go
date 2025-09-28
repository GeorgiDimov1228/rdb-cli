package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// MockResource represents a mock cloud resource
type MockResource struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Name      string                 `json:"name"`
	Fields    map[string]interface{} `json:"fields"`
	CreatedAt time.Time             `json:"created_at"`
	UpdatedAt time.Time             `json:"updated_at"`
}

// MockServer holds the mock API state
type MockServer struct {
	resources map[string]*MockResource
	mu        sync.RWMutex
	port      int
}

// NewMockServer creates a new mock API server
func NewMockServer(port int) *MockServer {
	return &MockServer{
		resources: make(map[string]*MockResource),
		port:      port,
	}
}

// HandleList handles GET requests for resource lists
func (s *MockServer) HandleList(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var resources []*MockResource
	path := strings.TrimPrefix(r.URL.Path, "/api/")
	resourceType := strings.TrimSuffix(path, "s") // Simple pluralization

	for _, res := range s.resources {
		if res.Type == resourceType || path == "" {
			resources = append(resources, res)
		}
	}

	response := map[string]interface{}{
		"data":    resources,
		"message": "Success",
		"error":   "",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// HandleGet handles GET requests for specific resources
func (s *MockServer) HandleGet(w http.ResponseWriter, r *http.Request, id string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	resource, exists := s.resources[id]
	if !exists {
		http.Error(w, `{"error": "Resource not found"}`, http.StatusNotFound)
		return
	}

	response := map[string]interface{}{
		"data":    resource,
		"message": "Success",
		"error":   "",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// HandleCreate handles POST requests to create resources
func (s *MockServer) HandleCreate(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var data map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, `{"error": "Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	// Extract resource type from path
	path := strings.TrimPrefix(r.URL.Path, "/api/")
	resourceType := strings.TrimSuffix(path, "s")

	// Generate ID
	id := fmt.Sprintf("%s-%d", resourceType, len(s.resources)+1)

	resource := &MockResource{
		ID:        id,
		Type:      resourceType,
		Name:      getStringField(data, "name", "hostname", "code"),
		Fields:    data,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	s.resources[id] = resource

	response := map[string]interface{}{
		"data":    resource,
		"message": "Resource created",
		"error":   "",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// HandleDelete handles DELETE requests
func (s *MockServer) HandleDelete(w http.ResponseWriter, r *http.Request, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.resources[id]; !exists {
		http.Error(w, `{"error": "Resource not found"}`, http.StatusNotFound)
		return
	}

	delete(s.resources, id)

	response := map[string]interface{}{
		"data":    nil,
		"message": "Resource deleted",
		"error":   "",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// HandleRequest routes requests to appropriate handlers
func (s *MockServer) HandleRequest(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s %s", r.Method, r.URL.Path)

	// Check for bearer token
	auth := r.Header.Get("Authorization")
	if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
		http.Error(w, `{"error": "Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	// Parse path to determine resource and ID
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")

	switch r.Method {
	case http.MethodGet:
		if len(parts) >= 3 && parts[len(parts)-1] != "" {
			// GET specific resource
			s.HandleGet(w, r, parts[len(parts)-1])
		} else {
			// GET list
			s.HandleList(w, r)
		}

	case http.MethodPost:
		s.HandleCreate(w, r)

	case http.MethodDelete:
		if len(parts) >= 3 {
			s.HandleDelete(w, r, parts[len(parts)-1])
		} else {
			http.Error(w, `{"error": "Resource ID required"}`, http.StatusBadRequest)
		}

	case http.MethodPut, http.MethodPatch:
		// Update operations
		http.Error(w, `{"error": "Update not implemented"}`, http.StatusNotImplemented)

	default:
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

// getStringField extracts a string field from data
func getStringField(data map[string]interface{}, fields ...string) string {
	for _, field := range fields {
		if val, ok := data[field]; ok {
			if str, ok := val.(string); ok {
				return str
			}
		}
	}
	return "unnamed"
}

// SeedData adds some initial mock data
func (s *MockServer) SeedData() {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Add some VPCs
	s.resources["vpc-1"] = &MockResource{
		ID:   "vpc-1",
		Type: "vpc",
		Name: "Default VPC",
		Fields: map[string]interface{}{
			"name":   "Default VPC",
			"cidr":   "10.0.0.0/16",
			"active": true,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Add some subnets
	s.resources["subnet-1"] = &MockResource{
		ID:   "subnet-1",
		Type: "subnet",
		Name: "Public Subnet",
		Fields: map[string]interface{}{
			"name":   "Public Subnet",
			"vpc_id": "vpc-1",
			"cidr":   "10.0.1.0/24",
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Add some VMs
	s.resources["vm-1"] = &MockResource{
		ID:   "vm-1",
		Type: "client_vm",
		Name: "web-server",
		Fields: map[string]interface{}{
			"hostname":  "web-server",
			"subnet_id": "subnet-1",
			"memory":    4096,
			"cpus":      2,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	log.Printf("Seeded %d mock resources", len(s.resources))
}

func main() {
	port := flag.Int("port", 8080, "Port to run mock server on")
	seed := flag.Bool("seed", true, "Seed with initial data")
	flag.Parse()

	server := NewMockServer(*port)

	if *seed {
		server.SeedData()
	}

	// Setup routes
	http.HandleFunc("/", server.HandleRequest)
	http.HandleFunc("/api/", server.HandleRequest)
	http.HandleFunc("/host/", server.HandleRequest)
	http.HandleFunc("/common/", server.HandleRequest)
	http.HandleFunc("/sell/", server.HandleRequest)

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "healthy"}`))
	})

	log.Printf("Mock API server starting on port %d", *port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", *port), nil); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}