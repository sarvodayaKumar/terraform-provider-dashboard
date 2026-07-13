# Terraform Provider Dashboard

A Terraform provider for managing dashboard resources (dashboards, widgets, and data sources) via REST API.

## Features

- Manage dashboards (create, read, update, delete)
- Manage widgets within dashboards
- Manage data sources
- List dashboards via data source
- Full CRUD lifecycle with state management
- Drift detection capabilities
- API key authentication support
- Comprehensive test suite

## Requirements

- Go 1.22+ (to build the provider plugin)
- Terraform 1.5+
- Access to a dashboard API that implements the expected endpoints

## Building the Provider

```bash
# Clone the repository
git clone https://github.com/your-username/terraform-provider-dashboard.git
cd terraform-provider-dashboard

# Build the provider
go build -o terraform-provider-dashboard

# Move to your Terraform plugins directory
mkdir -p ~/.terraform.d/plugins
mv terraform-provider-dashboard ~/.terraform.d/plugins/
```

## Usage

### Provider Configuration

```hcl
terraform {
  required_providers {
    dashboard = {
      source  = "example.com/yourname/dashboard"
      version = "~> 0.1"
    }
  }
}

provider "dashboard" {
  # Required: base URL of your dashboard API
  api_url = "https://your-dashboard-api.com/api"
  
  # Optional: API key for authentication (if your API requires it)
  # api_key = "your-api-key-here"
}
```

### Managing Dashboards

```hcl
resource "dashboard_dashboard" "production" {
  name        = "Production Overview"
  description = "Dashboard showing key production metrics"
}
```

### Managing Widgets

```hcl
resource "dashboard_widget" "cpu_chart" {
  dashboard_id = dashboard_dashboard.production.id
  type         = "chart"
  title        = "CPU Usage"
  config       = "{\"metric\": \"cpu_usage\", \"type\": \"line\"}"
  position_x   = 0
  position_y   = 0
  width        = 4
  height       = 3
}
```

### Managing Data Sources

```hcl
resource "dashboard_datasource" "prometheus" {
  name   = "Prometheus"
  type   = "prometheus"
  url    = "https://prometheus.example.com"
  username = "monitoring_user"
  password = "secure_password"  # marked as sensitive
}
```

### Listing Dashboards (Data Source)

```hcl
data "dashboard_dashboards" "all" {}

output "dashboard_names" {
  value = [for d in data.dashboard_dashboards.all.dashboards : d.name]
}
```

## API Contract

Your dashboard API should implement these endpoints:

### Dashboards
- `POST /dashboards` - Create dashboard
- `GET /dashboards/{id}` - Get dashboard
- `PUT /dashboards/{id}` - Update dashboard
- `DELETE /dashboards/{id}` - Delete dashboard
- `GET /dashboards` - List all dashboards

### Widgets
- `POST /dashboards/{dashboard_id}/widgets` - Create widget
- `GET /dashboards/{dashboard_id}/widgets/{id}` - Get widget
- `PUT /dashboards/{dashboard_id}/widgets/{id}` - Update widget
- `DELETE /dashboards/{dashboard_id}/widgets/{id}` - Delete widget
- `GET /dashboards/{dashboard_id}/widgets` - List widgets for dashboard

### Data Sources
- `POST /datasources` - Create data source
- `GET /dashboards/{id}` - Get data source
- `PUT /dashboards/{id}` - Update data source
- `DELETE /dashboards/{id}` - Delete data source
- `GET /datasources` - List all data sources

See [API_CONTRACT.md](API_CONTRACT.md) for detailed request/response formats.

## Testing

### Unit Tests

Run unit tests with:

```bash
go test ./...
```

### Acceptance Tests

Acceptance tests require a running dashboard API. Set the following environment variables:

```bash
export TEST_API_URL="http://your-test-api.com/api"
export TEST_API_KEY="your-test-api-key"
export TF_ACT=1  # Enable acceptance tests
```

Then run:

```bash
go test -test.run TestAccTest -v
```

### Specific Test Examples

- `TestDashboardResource_CRUD` - Tests dashboard create/read/update/delete
- `TestDashboardWidgetResource_CRUD` - Tests widget CRUD operations
- `TestDatasourceResource_CRUD` - Tests data source CRUD operations
- `TestDashboardListDataSource` - Tests dashboard listing data source
- `TestAccTestDriftDetection` - Tests drift detection capabilities
- `TestAccTestDriftDetectionWithResourceReplace` - Tests drift detection requiring resource replacement

## Development

### Project Structure

```
.
├── main.go                 # Provider implementation
├── main_test.go            # Unit tests
├── main_acctest.go         # Acceptance tests
├── main_drift_test.go      # Drift detection tests
├── go.mod                  # Go dependencies
├── AI_PROMPT_TEMPLATE.md   # AI prompt for understanding requirements
├── docs/
│   └── how-to-configure.md # User documentation
└── API_CONTRACT.md         # Detailed API contract specification
```

### Making Changes

1. Modify the source code as needed
2. Run unit tests: `go test ./...`
3. If modifying resources/data sources, update documentation in `docs/how-to-configure.md`
4. Bump version in `go.mod` if making breaking changes
5. Rebuild the provider: `go build -o terraform-provider-dashboard`

## Publishing

To publish to a custom registry or GitHub releases:

1. Create a GitHub release with the compiled binary
2. Name the asset according to Terraform conventions:
   - `terraform-provider-dashboard_v0.1.0_linux_amd64.zip`
   - `terraform-provider-dashboard_v0.1.0_darwin_amd64.zip`
   - `terraform-provider-dashboard_v0.1.0_windows_amd64.zip`
3. Users can install via the `terraform init` command with appropriate provider installation methods

## License

This provider is licensed under the MIT License. See the LICENSE file for details.