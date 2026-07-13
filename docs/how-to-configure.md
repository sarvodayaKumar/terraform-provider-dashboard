# How to Configure and Manage the Terraform Dashboard Provider

## Overview

This guide explains how to install, configure, and use the custom Terraform provider for dashboard management. The provider exposes a single resource `dashboard_dashboard` that allows you to create, update, and delete dashboards via a REST API.

The provider now includes a real HTTP client implementation that communicates with your dashboard API using the configured endpoint and authentication credentials.

## Prerequisites

- Go 1.22+ (to build the provider)
- Terraform 1.5+
- Access to a dashboard API endpoint that follows the expected contract (see API Interaction section below)

## Building the Provider

From the provider source directory:

```bash
go build -o terraform-provider-dashboard
```

Move the binary to a directory in your Terraform plugin path, e.g.:

```bash
mkdir -p ~/.terraform.d/plugins
mv terraform-provider-dashboard ~/.terraform.d/plugins/
```

## Provider Configuration

In your Terraform configuration, declare the provider and set the API URL and authentication:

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
  api_url = "https://dashboards.example.com/api"
  
  # Optional: API key for authentication (if your API requires it)
  # api_key = "your-api-key-here"
}
```

### Authentication

The provider supports API key authentication via the `Authorization: Bearer <token>` header. If your API uses a different authentication mechanism, you may need to modify the provider source code.

## Managing Dashboards

Define a dashboard resource:

```hcl
resource "dashboard_dashboard" "example" {
  name        = "Production Overview"
  description = "A dashboard showing key production metrics"
}
```

### Arguments

- `name` (Required) – The display name of the dashboard.
- `description` (Optional) – A longer description of the dashboard.

### Attributes Exported

- `id` – The dashboard ID (as returned by the API).
- `name` – Echoes the input name.
- `description` – Echoes the input description (if provided).

## API Interaction

The provider interacts with the dashboard API using the following endpoints:

| Action | Method | Endpoint               | Description                     |
|--------|--------|------------------------|---------------------------------|
| Create | POST   | `/dashboards`          | Create a new dashboard          |
| Read   | GET    | `/dashboards/{id}`     | Retrieve dashboard details      |
| Update | PUT    | `/dashboards/{id}`     | Update an existing dashboard    |
| Delete | DELETE | `/dashboards/{id}`     | Delete a dashboard              |

### Expected API Contract

Your dashboard API should conform to this contract:

**Create Dashboard (POST /dashboards)**
- Request: `{"name": string, "description": string}`
- Response: `{"id": string, "name": string, "description": string}`

**Get Dashboard (GET /dashboards/{id})**
- Response: `{"id": string, "name": string, "description": string}`
- Returns 404 if dashboard not found

**Update Dashboard (PUT /dashboards/{id})**
- Request: `{"name": string, "description": string}`
- Response: `{"id": string, "name": string, "description": string}`

**Delete Dashboard (DELETE /dashboards/{id})**
- Response: 204 No Content (or 200 with empty body)

All JSON responses should use snake_case or camelCase field names as shown above.

## Debugging

Enable Terraform logging to see provider communications:

```bash
export TF_LOG=DEBUG
export TF_LOG_PATH=terraform.log
```

You'll see detailed HTTP request and response logs when debugging is enabled.

## Versioning and Releases

When updating the provider:

1. Bump the version in `go.mod` (if using a module).
2. Rebuild and replace the plugin binary.
3. Update the `required_providers` version constraint in consuming Terraform configurations.

## Troubleshooting

- **Provider not found** – Ensure the binary is placed in `~/.terraform.d/plugins` or a directory listed in `TF_PLUGIN_CACHE_DIR`.
- **Authentication errors** – Verify your API key is correct and has the necessary permissions. The provider sends it as a Bearer token in the Authorization header.
- **Connection errors** – Check that your `api_url` is correct and the API service is reachable.
- **Unexpected API responses** – Ensure your API follows the expected contract outlined in the API Interaction section. Check the logs with `TF_LOG=DEBUG` to see the actual requests and responses.
- **404 errors** – Verify the dashboard ID exists and the API endpoint path is correct.

## Extending the Provider

To add more resources or data sources:

1. Define additional resource functions similar to `resourceDashboard`.
2. Add entries to `ResourcesMap` (or `DataSourcesMap`) in `Provider()`.
3. Consider adding more configuration options to the `Config` struct if needed.
4. Update the provider version and redeploy.

---

*This documentation is generated alongside the provider source. Keep it in sync with any changes to the API or resource schema.*