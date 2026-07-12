# How to Configure and Manage the Terraform Dashboard Provider

## Overview

This guide explains how to install, configure, and use the custom Terraform provider for dashboard management. The provider exposes a single resource `dashboard_dashboard` that allows you to create, update, and delete dashboards via a REST API.

## Prerequisites

- Go 1.22+ (to build the provider)
- Terraform 1.5+
- Access to a dashboard API endpoint (default assumes `http://localhost:8080`)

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

In your Terraform configuration, declare the provider and optionally set the API URL:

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
  # Optional: override the default API URL
  api_url = "https://dashboards.example.com/api"
}
```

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

- `id` – The dashboard name (used as the identifier).
- `name` – Echoes the input name.
- `description` – Echoes the input description (if provided).

## API Interaction

The provider interacts with the dashboard API using the following endpoints (conceptual):

| Action | Method | Endpoint               | Description                     |
|--------|--------|------------------------|---------------------------------|
| Create | POST   | `/dashboards`          | Create a new dashboard          |
| Read   | GET    | `/dashboards/{name}`   | Retrieve dashboard details      |
| Update | PUT    | `/dashboards/{name}`   | Update an existing dashboard    |
| Delete | DELETE | `/dashboards/{name}`   | Delete a dashboard              |

Replace `{name}` with the dashboard's `name` attribute.

## Debugging

Enable Terraform logging to see provider communications:

```bash
export TF_LOG=DEBUG
export TF_LOG_PATH=terraform.log
```

## Versioning and Releases

When updating the provider:

1. Bump the version in `go.mod` (if using a module).
2. Rebuild and replace the plugin binary.
3. Update the `required_providers` version constraint in consuming Terraform configurations.

## Troubleshooting

- **Provider not found** – Ensure the binary is placed in `~/.terraform.d/plugins` or a directory listed in `TF_PLUGIN_CACHE_DIR`.
- **Authentication errors** – If your API requires authentication, extend the provider configuration to accept tokens or credentials and add headers to HTTP requests.
- **Unexpected API responses** – Verify the API endpoint matches the expected request/response format; adjust the CRUD functions in `main.go` accordingly.

## Extending the Provider

To add more resources or data sources:

1. Define additional functions similar to `resourceDashboard`.
2. Add entries to `ResourcesMap` (or `DataSourcesMap`) in `Provider()`.
3. Update the provider version and redeploy.

---

*This documentation is generated alongside the provider source. Keep it in sync with any changes to the API or resource schema.*