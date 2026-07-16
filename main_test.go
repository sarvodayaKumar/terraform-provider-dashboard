package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Test helper functions
func TestProviderImpl(t *testing.T) {
	if Provider() == nil {
		t.Fatal("expected provider to return a non-nil value")
	}
}

func TestProviderSchema(t *testing.T) {
	p := Provider()
	if p.Schema == nil {
		t.Fatal("expected provider schema to be non-nil")
	}
	if _, ok := p.Schema["api_url"]; !ok {
		t.Fatal("expected api_url in provider schema")
	}
	if _, ok := p.Schema["api_key"]; !ok {
		t.Fatal("expected api_key in provider schema")
	}
}

// Mock HTTP server for testing
type mockServer struct {
	*httptest.Server
	dashboards  map[string]*Dashboard
	widgets     map[string]map[string]*Widget // dashboardID -> widgetID -> Widget
	datasources map[string]*DataSource
}

func newMockServer() *mockServer {
	s := &mockServer{
		Server:      httptest.NewServer(nil),
		dashboards:  make(map[string]*Dashboard),
		widgets:     make(map[string]map[string]*Widget),
		datasources: make(map[string]*DataSource),
	}

	s.Server.Config.Handler = http.HandlerFunc(s.handleRequest)
	return s
}

func (s *mockServer) handleRequest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Reject requests without the expected bearer token so the tests prove
	// the client actually sends provider credentials.
	if r.Header.Get("Authorization") != "Bearer test-key" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/dashboards":
		s.handleCreateDashboard(w, r)
	case r.Method == http.MethodGet && len(r.URL.Path) == len("/dashboards/")+len("test-id") && r.URL.Path[:len("/dashboards/")] == "/dashboards/":
		s.handleGetDashboard(w, r)
	case r.Method == http.MethodPut && len(r.URL.Path) == len("/dashboards/")+len("test-id") && r.URL.Path[:len("/dashboards/")] == "/dashboards/":
		s.handleUpdateDashboard(w, r)
	case r.Method == http.MethodDelete && len(r.URL.Path) == len("/dashboards/")+len("test-id") && r.URL.Path[:len("/dashboards/")] == "/dashboards/":
		s.handleDeleteDashboard(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/dashboards":
		s.handleListDashboards(w, r)
	default:
		// Try to match widget and datasource patterns
		if len(r.URL.Path) > len("/dashboards/") && r.URL.Path[:len("/dashboards/")] == "/dashboards/" {
			s.handleWidgetRequest(w, r)
			return
		}
		if len(r.URL.Path) > len("/datasources/") && r.URL.Path[:len("/datasources/")] == "/datasources/" {
			s.handleDatasourceRequest(w, r)
			return
		}
		if r.URL.Path == "/datasources" {
			s.handleListDatasources(w, r)
			return
		}

		http.Error(w, "not found", http.StatusNotFound)
	}
}

func (s *mockServer) handleCreateDashboard(w http.ResponseWriter, r *http.Request) {
	var dash Dashboard
	if err := json.NewDecoder(r.Body).Decode(&dash); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// Generate ID
	dash.ID = "test-id"
	dash.Name = "Test Dashboard"
	s.dashboards[dash.ID] = &dash
	json.NewEncoder(w).Encode(dash)
}

func (s *mockServer) handleGetDashboard(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/dashboards/"):]
	if dash, exists := s.dashboards[id]; exists {
		json.NewEncoder(w).Encode(dash)
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (s *mockServer) handleUpdateDashboard(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/dashboards/"):]
	var dash Dashboard
	if err := json.NewDecoder(r.Body).Decode(&dash); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, exists := s.dashboards[id]; !exists {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	dash.ID = id
	s.dashboards[id] = &dash
	json.NewEncoder(w).Encode(dash)
}

func (s *mockServer) handleDeleteDashboard(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/dashboards/"):]
	if _, exists := s.dashboards[id]; exists {
		delete(s.dashboards, id)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (s *mockServer) handleListDashboards(w http.ResponseWriter, r *http.Request) {
	var list []Dashboard
	for _, dash := range s.dashboards {
		list = append(list, *dash)
	}
	json.NewEncoder(w).Encode(list)
}

// Widget handling
func (s *mockServer) handleWidgetRequest(w http.ResponseWriter, r *http.Request) {
	// Pattern: /dashboards/{dashboard_id}/widgets or /dashboards/{dashboard_id}/widgets/{widget_id}
	path := r.URL.Path[len("/dashboards/"):]
	parts := splitPath(path, 2) // dashboard_id, [widgets, widget_id]

	if len(parts) < 2 || parts[1] != "widgets" {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	dashboardID := parts[0]
	if len(parts) == 2 { // /dashboards/{dashboard_id}/widgets
		switch r.Method {
		case http.MethodGet:
			s.handleListWidgets(w, r, dashboardID)
		case http.MethodPost:
			s.handleCreateWidget(w, r, dashboardID)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	if len(parts) == 3 { // /dashboards/{dashboard_id}/widgets/{widget_id}
		widgetID := parts[2]
		switch r.Method {
		case http.MethodGet:
			s.handleGetWidget(w, r, dashboardID, widgetID)
		case http.MethodPut:
			s.handleUpdateWidget(w, r, dashboardID, widgetID)
		case http.MethodDelete:
			s.handleDeleteWidget(w, r, dashboardID, widgetID)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	http.Error(w, "not found", http.StatusNotFound)
}

func (s *mockServer) handleListWidgets(w http.ResponseWriter, r *http.Request, dashboardID string) {
	if widgets, exists := s.widgets[dashboardID]; exists {
		var list []Widget
		for _, widget := range widgets {
			list = append(list, *widget)
		}
		json.NewEncoder(w).Encode(list)
		return
	}
	json.NewEncoder(w).Encode([]Widget{})
}

func (s *mockServer) handleCreateWidget(w http.ResponseWriter, r *http.Request, dashboardID string) {
	var widget Widget
	if err := json.NewDecoder(r.Body).Decode(&widget); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	widget.ID = "test-widget-id"
	widget.DashboardID = dashboardID
	if s.widgets[dashboardID] == nil {
		s.widgets[dashboardID] = make(map[string]*Widget)
	}
	s.widgets[dashboardID][widget.ID] = &widget
	json.NewEncoder(w).Encode(widget)
}

func (s *mockServer) handleGetWidget(w http.ResponseWriter, r *http.Request, dashboardID string, widgetID string) {
	if widgets, exists := s.widgets[dashboardID]; exists {
		if widget, exists := widgets[widgetID]; exists {
			json.NewEncoder(w).Encode(widget)
			return
		}
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (s *mockServer) handleUpdateWidget(w http.ResponseWriter, r *http.Request, dashboardID string, widgetID string) {
	var widget Widget
	if err := json.NewDecoder(r.Body).Decode(&widget); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if widgets, exists := s.widgets[dashboardID]; !exists || widgets[widgetID] == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	widget.ID = widgetID
	widget.DashboardID = dashboardID
	s.widgets[dashboardID][widgetID] = &widget
	json.NewEncoder(w).Encode(widget)
}

func (s *mockServer) handleDeleteWidget(w http.ResponseWriter, r *http.Request, dashboardID string, widgetID string) {
	if widgets, exists := s.widgets[dashboardID]; exists {
		delete(widgets, widgetID)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}

// Data source handling
func (s *mockServer) handleDatasourceRequest(w http.ResponseWriter, r *http.Request) {
	// Pattern: /datasources/{datasource_id}
	path := r.URL.Path[len("/datasources/"):]
	parts := splitPath(path, 1) // datasource_id

	if len(parts) != 1 {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	datasourceID := parts[0]
	switch r.Method {
	case http.MethodGet:
		s.handleGetDatasource(w, r, datasourceID)
	case http.MethodPut:
		s.handleUpdateDatasource(w, r, datasourceID)
	case http.MethodDelete:
		s.handleDeleteDatasource(w, r, datasourceID)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *mockServer) handleGetDatasource(w http.ResponseWriter, r *http.Request, datasourceID string) {
	if ds, exists := s.datasources[datasourceID]; exists {
		json.NewEncoder(w).Encode(ds)
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (s *mockServer) handleCreateDatasource(w http.ResponseWriter, r *http.Request) {
	var ds DataSource
	if err := json.NewDecoder(r.Body).Decode(&ds); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ds.ID = "test-ds-id"
	s.datasources[ds.ID] = &ds
	json.NewEncoder(w).Encode(ds)
}

func (s *mockServer) handleUpdateDatasource(w http.ResponseWriter, r *http.Request, datasourceID string) {
	var ds DataSource
	if err := json.NewDecoder(r.Body).Decode(&ds); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, exists := s.datasources[datasourceID]; !exists {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	ds.ID = datasourceID
	s.datasources[datasourceID] = &ds
	json.NewEncoder(w).Encode(ds)
}

func (s *mockServer) handleDeleteDatasource(w http.ResponseWriter, r *http.Request, datasourceID string) {
	if _, exists := s.datasources[datasourceID]; exists {
		delete(s.datasources, datasourceID)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (s *mockServer) handleListDatasources(w http.ResponseWriter, r *http.Request) {
	var list []DataSource
	for _, ds := range s.datasources {
		list = append(list, *ds)
	}
	json.NewEncoder(w).Encode(list)
}

// Helper function to split path into parts
func splitPath(path string, maxParts int) []string {
	// Remove leading/trailing slashes
	path = strings.Trim(path, "/")
	if path == "" {
		return []string{}
	}
	parts := strings.Split(path, "/")
	if maxParts > 0 && len(parts) > maxParts {
		parts = parts[:maxParts]
	}
	return parts
}

// Test the dashboard resource CRUD operations
func TestDashboardResource_CRUD(t *testing.T) {
	// Set up mock server
	s := newMockServer()
	defer s.Close()

	// Create a test configuration
	config := &Config{
		APIURL: s.URL,
		APIKey: "test-key",
	}

	// Test Create
	resourceTest(t, resourceDashboard(), "create", func(d *schema.ResourceData) error {
		d.SetId("") // Must be empty for create
		d.Set("name", "Test Dashboard")
		d.Set("description", "A test dashboard")
		return resourceDashboardCreate(d, config)
	}, func(d *schema.ResourceData) error {
		// Verify the resource was created correctly
		if d.Id() == "" {
			t.Fatal("expected resource ID to be set after create")
		}
		if d.Get("name").(string) != "Test Dashboard" {
			t.Fatalf("expected name to be 'Test Dashboard', got %q", d.Get("name"))
		}
		if d.Get("description").(string) != "A test dashboard" {
			t.Fatalf("expected description to be 'A test dashboard', got %q", d.Get("description"))
		}
		return nil
	})

	// Test Read
	resourceTest(t, resourceDashboard(), "read", func(d *schema.ResourceData) error {
		// Set the ID from create
		d.SetId("test-id")
		return resourceDashboardRead(d, config)
	}, func(d *schema.ResourceData) error {
		if d.Get("name").(string) != "Test Dashboard" {
			t.Fatalf("expected name to be 'Test Dashboard', got %q", d.Get("name"))
		}
		if d.Get("description").(string) != "A test dashboard" {
			t.Fatalf("expected description to be 'A test dashboard', got %q", d.Get("description"))
		}
		return nil
	})

	// Test Update
	resourceTest(t, resourceDashboard(), "update", func(d *schema.ResourceData) error {
		d.SetId("test-id")
		d.Set("name", "Updated Dashboard")
		d.Set("description", "An updated test dashboard")
		return resourceDashboardUpdate(d, config)
	}, func(d *schema.ResourceData) error {
		if d.Get("name").(string) != "Updated Dashboard" {
			t.Fatalf("expected name to be 'Updated Dashboard', got %q", d.Get("name"))
		}
		if d.Get("description").(string) != "An updated test dashboard" {
			t.Fatalf("expected description to be 'An updated test dashboard', got %q", d.Get("description"))
		}
		return nil
	})

	// Test Delete
	resourceTest(t, resourceDashboard(), "delete", func(d *schema.ResourceData) error {
		d.SetId("test-id")
		return resourceDashboardDelete(d, config)
	}, func(d *schema.ResourceData) error {
		if d.Id() != "" {
			t.Fatalf("expected resource ID to be empty after delete, got %q", d.Id())
		}
		return nil
	})
}

// Helper function to test resource CRUD operations
func resourceTest(t *testing.T, resource *schema.Resource, step string, setup func(*schema.ResourceData) error, verify func(*schema.ResourceData) error) {
	t.Helper()
	switch step {
	case "create":
		d := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{})
		if err := setup(d); err != nil {
			t.Fatalf("setup failed: %v", err)
		}
		if err := verify(d); err != nil {
			t.Fatalf("verification failed: %v", err)
		}
	case "read":
		d := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{})
		if err := setup(d); err != nil {
			t.Fatalf("setup failed: %v", err)
		}
		if err := verify(d); err != nil {
			t.Fatalf("verification failed: %v", err)
		}
	case "update":
		d := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{})
		if err := setup(d); err != nil {
			t.Fatalf("setup failed: %v", err)
		}
		if err := verify(d); err != nil {
			t.Fatalf("verification failed: %v", err)
		}
	case "delete":
		d := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{})
		if err := setup(d); err != nil {
			t.Fatalf("setup failed: %v", err)
		}
		if err := verify(d); err != nil {
			t.Fatalf("verification failed: %v", err)
		}
	}
}

// Test data source for listing dashboards
func TestDashboardListDataSource(t *testing.T) {
	// Set up mock server with some dashboards
	s := newMockServer()
	defer s.Close()

	// Add a couple of dashboards to the mock server
	s.dashboards["dash1"] = &Dashboard{ID: "dash1", Name: "Dashboard 1", Description: "First dashboard"}
	s.dashboards["dash2"] = &Dashboard{ID: "dash2", Name: "Dashboard 2", Description: "Second dashboard"}

	config := &Config{
		APIURL: s.URL,
		APIKey: "test-key",
	}

	d := schema.TestResourceDataRaw(t, dataSourceDashboardList().Schema, map[string]interface{}{})
	if err := dataSourceDashboardListRead(d, config); err != nil {
		t.Fatalf("data source read failed: %v", err)
	}

	dashboards := d.Get("dashboards").([]interface{})
	if len(dashboards) != 2 {
		t.Fatalf("expected 2 dashboards, got %d", len(dashboards))
	}

	// Check first dashboard
	first := dashboards[0].(map[string]interface{})
	if first["id"].(string) != "dash1" || first["name"].(string) != "Dashboard 1" {
		t.Fatalf("unexpected first dashboard: %v", first)
	}

	// Check second dashboard
	second := dashboards[1].(map[string]interface{})
	if second["id"].(string) != "dash2" || second["name"].(string) != "Dashboard 2" {
		t.Fatalf("unexpected second dashboard: %v", second)
	}
}
