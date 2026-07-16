package main

import (
	"fmt"
	"sort"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/plugin"
)

// Provider returns a terraform.ResourceProvider.
func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"api_url": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  "http://localhost:8080",
			},
			"api_key": {
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   true,
				Description: "API key for authenticating with the dashboard API",
			},
		},

		ResourcesMap: map[string]*schema.Resource{
			"dashboard_dashboard":  resourceDashboard(),
			"dashboard_widget":     resourceWidget(),
			"dashboard_datasource": resourceDataSource(),
		},

		DataSourcesMap: map[string]*schema.Resource{
			"dashboard_dashboards":  dataSourceDashboardList(),
			"dashboard_widgets":     dataSourceWidgetList(),
			"dashboard_datasources": dataSourceDataSourceList(),
		},

		ConfigureFunc: providerConfigure,
	}
}

func providerConfigure(d *schema.ResourceData) (interface{}, error) {
	config := Config{
		APIURL: d.Get("api_url").(string),
		APIKey: d.Get("api_key").(string),
	}
	return &config, nil
}

// Config holds the provider configuration.
type Config struct {
	APIURL string
	APIKey string
}

// ---------- Dashboard resource ----------

func resourceDashboard() *schema.Resource {
	return &schema.Resource{
		Create: resourceDashboardCreate,
		Read:   resourceDashboardRead,
		Update: resourceDashboardUpdate,
		Delete: resourceDashboardDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"created_at": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"updated_at": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceDashboardCreate(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	var out Dashboard
	err := c.makeRequest("POST", "/dashboards", &Dashboard{
		Name:        d.Get("name").(string),
		Description: d.Get("description").(string),
	}, &out)
	if err != nil {
		return err
	}
	if out.ID == "" {
		return fmt.Errorf("API did not return an id for created dashboard")
	}
	d.SetId(out.ID)
	return setDashboardState(d, &out)
}

func resourceDashboardRead(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	var out Dashboard
	err := c.makeRequest("GET", "/dashboards/"+d.Id(), nil, &out)
	if isNotFound(err) {
		d.SetId("")
		return nil
	}
	if err != nil {
		return err
	}
	return setDashboardState(d, &out)
}

func resourceDashboardUpdate(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	var out Dashboard
	err := c.makeRequest("PUT", "/dashboards/"+d.Id(), &Dashboard{
		Name:        d.Get("name").(string),
		Description: d.Get("description").(string),
	}, &out)
	if err != nil {
		return err
	}
	return setDashboardState(d, &out)
}

func resourceDashboardDelete(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	err := c.makeRequest("DELETE", "/dashboards/"+d.Id(), nil, nil)
	if err != nil && !isNotFound(err) {
		return err
	}
	d.SetId("")
	return nil
}

func setDashboardState(d *schema.ResourceData, dash *Dashboard) error {
	d.Set("name", dash.Name)
	d.Set("description", dash.Description)
	d.Set("created_at", dash.CreatedAt)
	d.Set("updated_at", dash.UpdatedAt)
	return nil
}

// ---------- Widget resource ----------

func resourceWidget() *schema.Resource {
	return &schema.Resource{
		Create: resourceWidgetCreate,
		Read:   resourceWidgetRead,
		Update: resourceWidgetUpdate,
		Delete: resourceWidgetDelete,

		Schema: map[string]*schema.Schema{
			"dashboard_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"type": {
				Type:     schema.TypeString,
				Required: true,
			},
			"title": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"config": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"position_x": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  0,
			},
			"position_y": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  0,
			},
			"width": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  4,
			},
			"height": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  3,
			},
		},
	}
}

func widgetFromState(d *schema.ResourceData) *Widget {
	return &Widget{
		DashboardID: d.Get("dashboard_id").(string),
		Type:        d.Get("type").(string),
		Title:       d.Get("title").(string),
		Config:      d.Get("config").(string),
		PositionX:   d.Get("position_x").(int),
		PositionY:   d.Get("position_y").(int),
		Width:       d.Get("width").(int),
		Height:      d.Get("height").(int),
	}
}

func setWidgetState(d *schema.ResourceData, w *Widget) error {
	d.Set("dashboard_id", w.DashboardID)
	d.Set("type", w.Type)
	d.Set("title", w.Title)
	d.Set("config", w.Config)
	d.Set("position_x", w.PositionX)
	d.Set("position_y", w.PositionY)
	d.Set("width", w.Width)
	d.Set("height", w.Height)
	return nil
}

func resourceWidgetCreate(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	dashboardID := d.Get("dashboard_id").(string)
	var out Widget
	if err := c.makeRequest("POST", "/dashboards/"+dashboardID+"/widgets", widgetFromState(d), &out); err != nil {
		return err
	}
	if out.ID == "" {
		return fmt.Errorf("API did not return an id for created widget")
	}
	d.SetId(out.ID)
	return setWidgetState(d, &out)
}

func resourceWidgetRead(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	dashboardID := d.Get("dashboard_id").(string)
	var out Widget
	err := c.makeRequest("GET", "/dashboards/"+dashboardID+"/widgets/"+d.Id(), nil, &out)
	if isNotFound(err) {
		d.SetId("")
		return nil
	}
	if err != nil {
		return err
	}
	return setWidgetState(d, &out)
}

func resourceWidgetUpdate(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	dashboardID := d.Get("dashboard_id").(string)
	w := widgetFromState(d)
	w.ID = d.Id()
	var out Widget
	if err := c.makeRequest("PUT", "/dashboards/"+dashboardID+"/widgets/"+d.Id(), w, &out); err != nil {
		return err
	}
	return setWidgetState(d, &out)
}

func resourceWidgetDelete(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	dashboardID := d.Get("dashboard_id").(string)
	err := c.makeRequest("DELETE", "/dashboards/"+dashboardID+"/widgets/"+d.Id(), nil, nil)
	if err != nil && !isNotFound(err) {
		return err
	}
	d.SetId("")
	return nil
}

// ---------- Data source resource ----------

func resourceDataSource() *schema.Resource {
	return &schema.Resource{
		Create: resourceDataSourceCreate,
		Read:   resourceDataSourceRead,
		Update: resourceDataSourceUpdate,
		Delete: resourceDataSourceDelete,

		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"type": {
				Type:     schema.TypeString,
				Required: true,
			},
			"url": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"username": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"access_token": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"json_data": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}

func datasourceFromState(d *schema.ResourceData) *DataSource {
	return &DataSource{
		Name:        d.Get("name").(string),
		Type:        d.Get("type").(string),
		URL:         d.Get("url").(string),
		Username:    d.Get("username").(string),
		Password:    d.Get("password").(string),
		AccessToken: d.Get("access_token").(string),
		JSONData:    d.Get("json_data").(string),
	}
}

// setDataSourceState intentionally does not touch password/access_token:
// the API never returns them, so overwriting state would show perpetual diffs.
func setDataSourceState(d *schema.ResourceData, ds *DataSource) error {
	d.Set("name", ds.Name)
	d.Set("type", ds.Type)
	d.Set("url", ds.URL)
	d.Set("username", ds.Username)
	d.Set("json_data", ds.JSONData)
	return nil
}

func resourceDataSourceCreate(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	var out DataSource
	if err := c.makeRequest("POST", "/datasources", datasourceFromState(d), &out); err != nil {
		return err
	}
	if out.ID == "" {
		return fmt.Errorf("API did not return an id for created data source")
	}
	d.SetId(out.ID)
	return setDataSourceState(d, &out)
}

func resourceDataSourceRead(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	var out DataSource
	err := c.makeRequest("GET", "/datasources/"+d.Id(), nil, &out)
	if isNotFound(err) {
		d.SetId("")
		return nil
	}
	if err != nil {
		return err
	}
	return setDataSourceState(d, &out)
}

func resourceDataSourceUpdate(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	ds := datasourceFromState(d)
	ds.ID = d.Id()
	var out DataSource
	if err := c.makeRequest("PUT", "/datasources/"+d.Id(), ds, &out); err != nil {
		return err
	}
	return setDataSourceState(d, &out)
}

func resourceDataSourceDelete(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	err := c.makeRequest("DELETE", "/datasources/"+d.Id(), nil, nil)
	if err != nil && !isNotFound(err) {
		return err
	}
	d.SetId("")
	return nil
}

// ---------- Read-only data sources ----------

func dataSourceDashboardList() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceDashboardListRead,

		Schema: map[string]*schema.Schema{
			"dashboards": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceDashboardListRead(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	var list []Dashboard
	if err := c.makeRequest("GET", "/dashboards", nil, &list); err != nil {
		return err
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })

	items := make([]interface{}, 0, len(list))
	for _, dash := range list {
		items = append(items, map[string]interface{}{
			"id":          dash.ID,
			"name":        dash.Name,
			"description": dash.Description,
		})
	}
	if err := d.Set("dashboards", items); err != nil {
		return err
	}
	d.SetId("dashboards")
	return nil
}

func dataSourceWidgetList() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceWidgetListRead,

		Schema: map[string]*schema.Schema{
			"dashboard_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"widgets": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id":           {Type: schema.TypeString, Computed: true},
						"dashboard_id": {Type: schema.TypeString, Computed: true},
						"type":         {Type: schema.TypeString, Computed: true},
						"title":        {Type: schema.TypeString, Computed: true},
						"config":       {Type: schema.TypeString, Computed: true},
						"position_x":   {Type: schema.TypeInt, Computed: true},
						"position_y":   {Type: schema.TypeInt, Computed: true},
						"width":        {Type: schema.TypeInt, Computed: true},
						"height":       {Type: schema.TypeInt, Computed: true},
					},
				},
			},
		},
	}
}

func dataSourceWidgetListRead(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	dashboardID := d.Get("dashboard_id").(string)
	var list []Widget
	if err := c.makeRequest("GET", "/dashboards/"+dashboardID+"/widgets", nil, &list); err != nil {
		return err
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })

	items := make([]interface{}, 0, len(list))
	for _, w := range list {
		items = append(items, map[string]interface{}{
			"id":           w.ID,
			"dashboard_id": w.DashboardID,
			"type":         w.Type,
			"title":        w.Title,
			"config":       w.Config,
			"position_x":   w.PositionX,
			"position_y":   w.PositionY,
			"width":        w.Width,
			"height":       w.Height,
		})
	}
	if err := d.Set("widgets", items); err != nil {
		return err
	}
	d.SetId("widgets-" + dashboardID)
	return nil
}

func dataSourceDataSourceList() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceDataSourceListRead,

		Schema: map[string]*schema.Schema{
			"datasources": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id":   {Type: schema.TypeString, Computed: true},
						"name": {Type: schema.TypeString, Computed: true},
						"type": {Type: schema.TypeString, Computed: true},
						"url":  {Type: schema.TypeString, Computed: true},
					},
				},
			},
		},
	}
}

func dataSourceDataSourceListRead(d *schema.ResourceData, m interface{}) error {
	c := m.(*Config)
	var list []DataSource
	if err := c.makeRequest("GET", "/datasources", nil, &list); err != nil {
		return err
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })

	items := make([]interface{}, 0, len(list))
	for _, ds := range list {
		items = append(items, map[string]interface{}{
			"id":   ds.ID,
			"name": ds.Name,
			"type": ds.Type,
			"url":  ds.URL,
		})
	}
	if err := d.Set("datasources", items); err != nil {
		return err
	}
	d.SetId("datasources")
	return nil
}

func main() {
	plugin.Serve(&plugin.ServeOpts{
		ProviderFunc: Provider,
	})
}
