# Example Terraform configuration for the dashboard provider

terraform {
  required_version = ">= 1.5.0"

  required_providers {
    dashboard = {
      source  = "example.com/yourname/dashboard"
      version = "~> 0.1"
    }
  }
}

# Configure the dashboard provider
provider "dashboard" {
  # The base URL of your dashboard API
  # Example: https://dashboards.example.com/api
  api_url = var.dashboard_api_url

  # Optional: API key for authentication
  # Uncomment and set if your API requires authentication
  # api_key = var.dashboard_api_key
}

# Variables
variable "dashboard_api_url" {
  description = "Base URL of the dashboard API"
  type        = string
}

variable "dashboard_api_key" {
  description = "API key for dashboard authentication (if required)"
  type        = string
  sensitive   = true
  default     = ""
}

# Create a dashboard for production monitoring
resource "dashboard_dashboard" "production" {
  name        = "Production Systems Overview"
  description = "Dashboard showing key metrics for production services"
}

# Create a development dashboard
resource "dashboard_dashboard" "development" {
  name        = "Development Environment"
  description = "Dashboard for monitoring development and staging environments"
}

# Add widgets to the production dashboard
resource "dashboard_widget" "cpu_utilization" {
  dashboard_id = dashboard_dashboard.production.id
  type         = "chart"
  title        = "CPU Utilization"
  config       = <<EOT
{
  "metrics": ["cpu_user", "cpu_system", "cpu_idle"],
  "chart_type": "area",
  "time_range": "1h",
  "refresh_interval": 30
}
EOT
  position_x = 0
  position_y = 0
  width      = 4
  height     = 3
}

resource "dashboard_widget" "memory_usage" {
  dashboard_id = dashboard_dashboard.production.id
  type         = "chart"
  title        = "Memory Usage"
  config       = <<EOT
{
  "metrics": ["memory_used", "memory_free", "memory_cached"],
  "chart_type": "bar",
  "time_range": "1h",
  "thresholds": {
    "warning": 80,
    "critical": 95
  }
}
EOT
  position_x = 4
  position_y = 0
  width      = 4
  height     = 3
}

resource "dashboard_widget" "request_rate" {
  dashboard_id = dashboard_dashboard.production.id
  type         = "graph"
  title        = "Request Rate (req/sec)"
  config       = <<EOT
{
  "metrics": ["http_requests_total"],
  "graph_type": "line",
  "aggregation": "rate",
  "time_range": "30m"
}
EOT
  position_x = 8
  position_y = 0
  width      = 4
  height     = 3
}

resource "dashboard_widget" "error_rate" {
  dashboard_id = dashboard_dashboard.production.id
  type         = "stat"
  title        = "Error Rate"
  config       = <<EOT
{
  "metric": "http_errors_total",
  "stat_type": "percentage",
  "thresholds": {
    "warning": 1,
    "critical": 5
  },
  "time_range": "5m"
}
EOT
  position_x = 0
  position_y = 3
  width      = 2
  height     = 2
}

resource "dashboard_widget" "throughput" {
  dashboard_id = dashboard_dashboard.production.id
  type         = "stat"
  title        = "Throughput"
  config       = <<EOT
{
  "metric": "http_requests_total",
  "stat_type": "per_second",
  "unit": "req/s"
}
EOT
  position_x = 2
  position_y = 3
  width      = 2
  height     = 2
}

# Add a log viewer widget
resource "dashboard_widget" "error_logs" {
  dashboard_id = dashboard_dashboard.production.id
  type         = "logs"
  title        = "Error Logs"
  config       = <<EOT
{
  "query": "level:ERROR OR level:CRITICAL",
  "max_lines": 100,
  "follow": true,
  "highlight": ["error", "exception", "fail"]
}
EOT
  position_x = 4
  position_y = 3
  width      = 8
  height     = 4
}

# Configure data sources
resource "dashboard_datasource" "prometheus" {
  name        = "Prometheus Monitoring"
  type        = "prometheus"
  url         = "https://prometheus.example.com"
  username    = var.prometheus_username
  password    = var.prometheus_password  # sensitive
}

resource "dashboard_datasource" "loki" {
  name        = "Loki Logging"
  type        = "loki"
  url         = "https://loki.example.com"
  username    = var.loki_username
  password    = var.loki_password  # sensitive
}

# Optional: Add credentials variables
variable "prometheus_username" {
  description = "Username for Prometheus authentication"
  type        = string
  default     = ""
}

variable "prometheus_password" {
  description = "Password for Prometheus authentication"
  type        = string
  sensitive   = true
  default     = ""
}

variable "loki_username" {
  description = "Username for Loki authentication"
  type        = string
  default     = ""
}

variable "loki_password" {
  description = "Password for Loki authentication"
  type        = string
  sensitive   = true
  default     = ""
}

# Output useful information
output "dashboard_ids" {
  description = "IDs of the created dashboards"
  value = {
    production = dashboard_dashboard.production.id
    development = dashboard_dashboard.development.id
  }
}

output "datasources" {
  description = "Configured data sources"
  value = {
    prometheus = dashboard_datasource.prometheus.id
    loki = dashboard_datasource.loki.id
  }
}

# Use the data source to list all dashboards
data "dashboard_dashboards" "all" {}

output "all_dashboard_names" {
  description = "Names of all dashboards in the system"
  value       = [for d in data.dashboard_dashboards.all.dashboards : d.name]
}