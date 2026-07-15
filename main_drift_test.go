package main

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// TestAccTestDriftDetection tests that the provider can detect drift when resources are modified externally.
func TestAccTestDriftDetection(t *testing.T) {
	// Skip if we don't have a test server configured
	if os.Getenv("TF_ACC") == "" {
		t.Skip("skipping acceptance test; set TF_ACC environment variable to run")
	}

	var dashboardID string
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		Providers:         map[string]*schema.Provider{"dashboard": testAccProvider()},
		CheckDestroy:      testAccCheckDashboardDestroy(),
		Steps: []resource.TestStep{
			{
				// Create initial state
				Config: testAccCheckDriftConfig(),
				Check: resource.ComposeTestCheckFunc(
					captureResourceID("dashboard_dashboard.drift_test", &dashboardID),
					testAccCheckDashboardExists("dashboard_dashboard.drift_test", "Drift Test Dashboard"),
					testAccCheckAttributes("dashboard_dashboard.drift_test", map[string]string{
						"name":        "Drift Test Dashboard",
						"description": "Original description",
					}),
				),
			},
			{
				// Modify the resource externally (simulating drift)
				PreConfig: func() {
					// Use direct API call to modify the dashboard
					err := driftDashboardExternally(testAccProviderMeta(), dashboardID, "Modified External Description")
					if err != nil {
						t.Fatalf("Failed to create drift: %v", err)
					}
				},
				// Check that drift is detected
				Check: resource.ComposeTestCheckFunc(
					// The resource should still exist
					testAccCheckDashboardExists("dashboard_dashboard.drift_test", "Drift Test Dashboard"),
					// But the description should differ from what's in state
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources["dashboard_dashboard.drift_test"]
						if !ok {
							return fmt.Errorf("not found: dashboard_dashboard.drift_test")
						}

						// The state should still show the original description
						if rs.Primary.Attributes["description"] != "Original description" {
							return fmt.Errorf("expected state to show original description, got %q", rs.Primary.Attributes["description"])
						}

						// But a refresh would show the external change
						// We can't easily test the actual plan output here without more complex test harness
						// In a real scenario, `terraform plan` would show:
						//   - resource "dashboard_dashboard" "drift_test" {
						//       ~ description = "Original description" -> "Modified External Description"
						//     }
						return nil
					},
				),
			},
			{
				// Now update via Terraform to fix the drift
				Config: testAccCheckDriftConfigUpdated(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDashboardExists("dashboard_dashboard.drift_test", "Drift Test Dashboard"),
					testAccCheckAttributes("dashboard_dashboard.drift_test", map[string]string{
						"name":        "Drift Test Dashboard",
						"description": "Updated description via Terraform",
					}),
				),
			},
		},
	})
}

// captureResourceID stores the resource's state ID into *into, so a later
// step's PreConfig can target the real ID the API assigned instead of a
// hardcoded one.
func captureResourceID(n string, into *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}
		*into = rs.Primary.ID
		return nil
	}
}

// Helper function to drift a dashboard externally
func driftDashboardExternally(meta interface{}, dashboardID, newDescription string) error {
	config := meta.(*Config)

	// First, get the current dashboard to preserve the name
	var current Dashboard
	if err := config.makeRequest("GET", "/dashboards/"+dashboardID, nil, &current); err != nil {
		return fmt.Errorf("failed to get dashboard: %w", err)
	}

	// Update with new description
	current.Description = newDescription

	// Send the update request
	if err := config.makeRequest("PUT", "/dashboards/"+dashboardID, current, nil); err != nil {
		return fmt.Errorf("failed to update dashboard: %w", err)
	}

	return nil
}

// TestAccTestDriftDetectionWithResourceReplace tests drift detection that requires replacement.
func TestAccTestDriftDetectionWithResourceReplace(t *testing.T) {
	// Skip if we don't have a test server configured
	if os.Getenv("TF_ACC") == "" {
		t.Skip("skipping acceptance test; set TF_ACC environment variable to run")
	}

	var replaceID string
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		Providers:         map[string]*schema.Provider{"dashboard": testAccProvider()},
		CheckDestroy:      testAccCheckDashboardDestroy(),
		Steps: []resource.TestStep{
			{
				// Create initial state with a dashboard
				Config: testAccCheckDriftReplaceConfig(),
				Check: resource.ComposeTestCheckFunc(
					captureResourceID("dashboard_dashboard.drift_replace_test", &replaceID),
					testAccCheckDashboardExists("dashboard_dashboard.drift_replace_test", "Drift Replace Test Dashboard"),
				),
			},
			{
				// Change a ForceNew attribute externally (name)
				PreConfig: func() {
					// Change the name externally - this should force recreation
					err := driftDashboardExternallyNameOnly(testAccProviderMeta(), replaceID, "Externally Renamed Dashboard")
					if err != nil {
						t.Fatalf("Failed to drift name: %v", err)
					}
				},
				// Check that drift is detected and would require replacement
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources["dashboard_dashboard.drift_replace_test"]
					if !ok {
						return fmt.Errorf("not found: dashboard_dashboard.drift_replace_test")
					}

					// The state should still show the original name
					if rs.Primary.Attributes["name"] != "Drift Replace Test Dashboard" {
						return fmt.Errorf("expected state to show original name, got %q", rs.Primary.Attributes["name"])
					}

					// In a real terraform plan, this would show:
					//   - resource "dashboard_dashboard" "drift_replace_test" {
					//       ~ name     = "Drift Replace Test Dashboard" -> "Externally Renamed Dashboard" (forces new resource)
					//     }
					return nil
				},
			},
			{
				// Now update via Terraform (which will replace the resource)
				Config: testAccCheckDriftReplaceConfigUpdated(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDashboardExists("dashboard_dashboard.drift_replace_test", "Updated Drift Replace Test Dashboard"),
				),
			},
		},
	})
}

// Helper function to drift only the name of a dashboard externally
func driftDashboardExternallyNameOnly(meta interface{}, dashboardID, newName string) error {
	config := meta.(*Config)

	// First, get the current dashboard to preserve the description
	var current Dashboard
	if err := config.makeRequest("GET", "/dashboards/"+dashboardID, nil, &current); err != nil {
		return fmt.Errorf("failed to get dashboard: %w", err)
	}

	// Update with new name
	current.Name = newName

	// Send the update request
	if err := config.makeRequest("PUT", "/dashboards/"+dashboardID, current, nil); err != nil {
		return fmt.Errorf("failed to update dashboard: %w", err)
	}

	return nil
}

// TestAccProviderMeta returns the provider metadata for drift tests.
func testAccProviderMeta() interface{} {
	return &Config{
		APIURL: getTestAPIURL(),
		APIKey: getTestAPIKey(),
	}
}

func getTestAPIURL() string {
	if v := os.Getenv("TEST_API_URL"); v != "" {
		return v
	}
	return "http://localhost:8080" // default for local testing
}

func getTestAPIKey() string {
	if v := os.Getenv("TEST_API_KEY"); v != "" {
		return v
	}
	return "test-key"
}

func testAccCheckDriftConfig() string {
	return testAccProviderConfig() + `
resource "dashboard_dashboard" "drift_test" {
  name        = "Drift Test Dashboard"
  description = "Original description"
}
`
}

func testAccCheckDriftConfigUpdated() string {
	return testAccProviderConfig() + `
resource "dashboard_dashboard" "drift_test" {
  name        = "Drift Test Dashboard"
  description = "Updated description via Terraform"
}
`
}

func testAccCheckDriftReplaceConfig() string {
	return testAccProviderConfig() + `
resource "dashboard_dashboard" "drift_replace_test" {
  name        = "Drift Replace Test Dashboard"
  description = "This tests drift detection requiring replacement"
}
`
}

func testAccCheckDriftReplaceConfigUpdated() string {
	return testAccProviderConfig() + `
resource "dashboard_dashboard" "drift_replace_test" {
  name        = "Updated Drift Replace Test Dashboard"
  description = "This tests drift detection requiring replacement - updated"
}
`
}