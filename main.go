package main

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/plugin"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Provider returns a terraform.ResourceProvider.
func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			// Example provider-level configuration (empty for now)
			"api_url": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  "http://localhost:8080",
			},
		},
		ResourcesMap: map[string]*schema.Resource{
			"dashboard_dashboard": resourceDashboard(),
		},
		ConfigureFunc: providerConfigure,
	}
}

func providerConfigure(d *schema.ResourceData) (interface{}, error) {
	config := Config{
		APIURL: d.Get("api_url").(string),
	}
	return &config, nil
}

// Config holds the provider configuration.
type Config struct {
	APIURL string
}

// resourceDashboard defines the dashboard resource.
func resourceDashboard() *schema.Resource {
	return &schema.Resource{
		Create: resourceDashboardCreate,
		Read:   resourceDashboardRead,
		Update: resourceDashboardUpdate,
		Delete: resourceDashboardDelete,

		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
			},
			// Example attribute: dashboard description
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}

func resourceDashboardCreate(d *schema.ResourceData, m interface{}) error {
	client := m.(*Config)
	// Simulate API call: create dashboard
	name := d.Get("name").(string)
	desc := d.Get("description").(string)

	// In a real provider, you would call client.APIURL + "/dashboards"
	// Here we just set an ID based on name for demonstration.
	d.SetId(name)
	_ = d.Set("description", desc)

	// Simulate storing some metadata (not persisted)
	return nil
}

func resourceDashboardRead(d *schema.ResourceData, m interface{}) error {
	// Simulate reading dashboard from API
	client := m.(*Config)
	// In real implementation, GET client.APIURL + "/dashboards/" + d.Id()
	// For demo, we just return the stored values.
	// If not found, set ID to "".
	// Assume always exists for demo.
	return nil
}

func resourceDashboardUpdate(d *schema.ResourceData, m interface{}) error {
	return resourceDashboardCreate(d, m)
}

func resourceDashboardDelete(d *schema.ResourceData, m interface{}) error {
	// Simulate delete
	d.SetId("")
	return nil
}

func main() {
	plugin.Serve(&plugin.ServeOpts{
		ProviderFunc: Provider,
	})
}