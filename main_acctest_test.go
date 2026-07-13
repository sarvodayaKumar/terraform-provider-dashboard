package main

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// testAccProvider returns a provider for acceptance testing.
func testAccProvider() *schema.Provider {
	return Provider()
}

// testAccProviderConfig returns a provider config for acceptance testing.
func testAccProviderConfig() string {
	return `
provider "dashboard" {
  api_url = "http://localhost:8080"
  api_key = "test-key"
}
`
}

func testAccPreCheck(t *testing.T) {
	// No required environment variables yet; resource.Test itself skips
	// unless TF_ACC is set.
}

// testAccCheckDashboardExists verifies that a dashboard exists with the given name.
func testAccCheckDashboardExists(n string, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no dashboard ID is set")
		}
		if rs.Primary.Attributes["name"] != name {
			return fmt.Errorf("expected name %q, got %q", name, rs.Primary.Attributes["name"])
		}
		return nil
	}
}

// testAccCheckAttributes verifies attributes on any resource in state.
func testAccCheckAttributes(n string, expected map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no ID is set for %s", n)
		}
		for k, v := range expected {
			if rs.Primary.Attributes[k] != v {
				return fmt.Errorf("expected %s: %q, got %q", k, v, rs.Primary.Attributes[k])
			}
		}
		return nil
	}
}

// testAccCheckResourceExists verifies a resource exists with a non-empty ID.
func testAccCheckResourceExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no ID is set for %s", n)
		}
		return nil
	}
}

// testAccCheckNoResourcesOfType verifies no resources of the given type remain.
func testAccCheckNoResourcesOfType(resourceType string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for name, rs := range s.RootModule().Resources {
			if rs.Type == resourceType {
				return fmt.Errorf("%s resource still exists: %s", resourceType, name)
			}
		}
		return nil
	}
}

func testAccCheckDashboardDestroy() resource.TestCheckFunc {
	return testAccCheckNoResourcesOfType("dashboard_dashboard")
}

func testAccCheckWidgetDestroy() resource.TestCheckFunc {
	return testAccCheckNoResourcesOfType("dashboard_widget")
}

func testAccCheckDataSourceDestroy() resource.TestCheckFunc {
	return testAccCheckNoResourcesOfType("dashboard_datasource")
}

// TestAccBasicDashboardResource tests basic dashboard CRUD operations.
func TestAccBasicDashboardResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    map[string]*schema.Provider{"dashboard": testAccProvider()},
		CheckDestroy: testAccCheckDashboardDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDashboardConfig(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDashboardExists("dashboard_dashboard.test", "Test Dashboard"),
					testAccCheckAttributes("dashboard_dashboard.test", map[string]string{
						"name":        "Test Dashboard",
						"description": "A test dashboard",
					}),
				),
			},
			{
				ResourceName:      "dashboard_dashboard.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccCheckDashboardConfigUpdated(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDashboardExists("dashboard_dashboard.test", "Updated Test Dashboard"),
					testAccCheckAttributes("dashboard_dashboard.test", map[string]string{
						"name":        "Updated Test Dashboard",
						"description": "An updated test dashboard",
					}),
				),
			},
		},
	})
}

// TestAccWidgetResource tests widget CRUD operations.
func TestAccWidgetResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: map[string]*schema.Provider{"dashboard": testAccProvider()},
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccCheckWidgetDestroy(),
			testAccCheckDashboardDestroy(),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccCheckWidgetConfig(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDashboardExists("dashboard_dashboard.widget_test", "Widget Test Dashboard"),
					testAccCheckResourceExists("dashboard_widget.test_widget"),
					testAccCheckAttributes("dashboard_widget.test_widget", map[string]string{
						"type":       "chart",
						"title":      "CPU Usage",
						"position_x": "0",
						"position_y": "0",
						"width":      "4",
						"height":     "3",
					}),
				),
			},
			{
				Config: testAccCheckWidgetConfigUpdated(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDashboardExists("dashboard_dashboard.widget_test", "Widget Test Dashboard"),
					testAccCheckResourceExists("dashboard_widget.test_widget"),
					testAccCheckAttributes("dashboard_widget.test_widget", map[string]string{
						"type":       "table",
						"title":      "Memory Usage",
						"position_x": "4",
						"position_y": "0",
						"width":      "4",
						"height":     "3",
					}),
				),
			},
		},
	})
}

// TestAccDataSourceResource tests data source CRUD operations.
func TestAccDataSourceResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    map[string]*schema.Provider{"dashboard": testAccProvider()},
		CheckDestroy: testAccCheckDataSourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDataSourceConfig(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceExists("dashboard_datasource.test_ds"),
					testAccCheckAttributes("dashboard_datasource.test_ds", map[string]string{
						"name": "Test Data Source",
						"type": "prometheus",
						"url":  "http://prometheus.example.com",
					}),
				),
			},
			{
				Config: testAccCheckDataSourceConfigUpdated(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceExists("dashboard_datasource.test_ds"),
					testAccCheckAttributes("dashboard_datasource.test_ds", map[string]string{
						"name": "Updated Test Data Source",
						"type": "mysql",
						"url":  "http://mysql.example.com",
					}),
				),
			},
		},
	})
}

// TestAccDashboardListDataSource tests the dashboard list data source.
func TestAccDashboardListDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    map[string]*schema.Provider{"dashboard": testAccProvider()},
		CheckDestroy: testAccCheckDashboardDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDashboardListDataSourceConfig(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDashboardExists("dashboard_dashboard.ds_test", "DS Test Dashboard"),
					resource.TestCheckResourceAttr("data.dashboard_dashboards.all", "dashboards.0.name", "DS Test Dashboard"),
				),
			},
		},
	})
}

// Config helpers

func testAccCheckDashboardConfig() string {
	return testAccProviderConfig() + `
resource "dashboard_dashboard" "test" {
  name        = "Test Dashboard"
  description = "A test dashboard"
}
`
}

func testAccCheckDashboardConfigUpdated() string {
	return testAccProviderConfig() + `
resource "dashboard_dashboard" "test" {
  name        = "Updated Test Dashboard"
  description = "An updated test dashboard"
}
`
}

func testAccCheckWidgetConfig() string {
	return testAccProviderConfig() + `
resource "dashboard_dashboard" "widget_test" {
  name        = "Widget Test Dashboard"
  description = "Dashboard for widget testing"
}

resource "dashboard_widget" "test_widget" {
  dashboard_id = dashboard_dashboard.widget_test.id
  type         = "chart"
  title        = "CPU Usage"
  position_x   = 0
  position_y   = 0
  width        = 4
  height       = 3
}
`
}

func testAccCheckWidgetConfigUpdated() string {
	return testAccProviderConfig() + `
resource "dashboard_dashboard" "widget_test" {
  name        = "Widget Test Dashboard"
  description = "Dashboard for widget testing"
}

resource "dashboard_widget" "test_widget" {
  dashboard_id = dashboard_dashboard.widget_test.id
  type         = "table"
  title        = "Memory Usage"
  position_x   = 4
  position_y   = 0
  width        = 4
  height       = 3
}
`
}

func testAccCheckDataSourceConfig() string {
	return testAccProviderConfig() + `
resource "dashboard_datasource" "test_ds" {
  name = "Test Data Source"
  type = "prometheus"
  url  = "http://prometheus.example.com"
}
`
}

func testAccCheckDataSourceConfigUpdated() string {
	return testAccProviderConfig() + `
resource "dashboard_datasource" "test_ds" {
  name = "Updated Test Data Source"
  type = "mysql"
  url  = "http://mysql.example.com"
}
`
}

func testAccCheckDashboardListDataSourceConfig() string {
	return testAccProviderConfig() + `
resource "dashboard_dashboard" "ds_test" {
  name        = "DS Test Dashboard"
  description = "Dashboard for data source testing"
}

data "dashboard_dashboards" "all" {}
`
}
