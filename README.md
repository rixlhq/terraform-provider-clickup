<div align="center">

# Terraform Provider for ClickUp

[![Terraform Registry](https://img.shields.io/badge/Terraform%20Registry-rixlhq%2Fclickup-623CE4?logo=terraform&logoColor=white)](https://registry.terraform.io/providers/rixlhq/clickup/latest)
[![Release](https://img.shields.io/github/v/release/rixlhq/terraform-provider-clickup?sort=semver)](https://github.com/rixlhq/terraform-provider-clickup/releases)
[![CI](https://github.com/rixlhq/terraform-provider-clickup/actions/workflows/ci.yml/badge.svg)](https://github.com/rixlhq/terraform-provider-clickup/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**Terraform & OpenTofu provider to manage ClickUp Workspaces, Spaces, Folders, Lists, Tasks, Views, Goals / OKRs, Time Tracking, Webhooks, Chat Channels, Guests, and Permissions as Code.**

[Documentation](https://registry.terraform.io/providers/rixlhq/clickup/latest/docs) | [Terraform Registry](https://registry.terraform.io/providers/rixlhq/clickup/latest) | [ClickUp API Docs](https://developer.clickup.com/) | [Report an Issue](https://github.com/rixlhq/terraform-provider-clickup/issues)

</div>

---

## Overview

The **ClickUp Terraform Provider** lets DevOps, platform engineers, and workspace administrators manage and automate [ClickUp](https://clickup.com) with **HashiCorp Terraform** or **OpenTofu**. Define Workspaces, Spaces, Folders, Lists, Tasks, Views, Goals / OKRs, Time Tracking, Webhooks, Chat Channels, Guests, Comments, and Permissions in version-controlled Infrastructure as Code (IaC).

The provider is built on HashiCorp's `terraform-plugin-framework` (protocol version 6) and exposes **33 resources** and **52 data sources** across the ClickUp Public API V2 and the typed V3 API.

### Key Features

- **Terraform & OpenTofu compatible**: Protocol version 6 provider that works with both tools.
- **Dual API clients**: Go REST client for ClickUp API V2 (most resources and data sources) plus a generated, strictly typed client for ClickUp API V3 (`clickup_chat_channel` and `clickup_audit_logs`).
- **Plan-time validation**: Attribute constraints, URL/email formats, mutual exclusivity, and allowed enum values are validated before `apply`.
- **Clear ClickUp errors**: Structured API error reporting surfaces ClickUp validation messages, ECODE values, and trace IDs instead of raw JSON dumps.
- **Rate-limit resilience**: Automatic retries with exponential backoff for rate-limited and transient V2 API responses.
- **Full hierarchy & collaboration**: Workspaces, Spaces, Folders, Lists, Tasks, Views, Goals/OKRs, Time Tracking, Webhooks, Chat Channels, Comments, Guests, and Permissions.
- **Import & migration ready**: Adopt existing standalone resources with `terraform import` or declarative `import` blocks (Terraform >= 1.5, OpenTofu >= 1.6). Association resources such as task tags and dependencies are create/delete-only and do not support import.

---

## Quick Start

### Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0, or [OpenTofu](https://opentofu.org/docs/intro/install/) >= 1.6
- A ClickUp Personal API Token or OAuth access token with access to the Workspace you want to manage

### Provider Configuration

```terraform
terraform {
  required_version = ">= 1.0"

  required_providers {
    clickup = {
      source  = "rixlhq/clickup"
      version = "~> 1.0"
    }
  }
}

# Reads CLICKUP_API_TOKEN when api_token is omitted.
provider "clickup" {}
```

### Authentication

Generate a Personal API Token in ClickUp under **Settings > Apps > API Token**, then export it:

```sh
export CLICKUP_API_TOKEN="pk_1234567_abcdef..."
```

When `api_token` is omitted or empty, the provider reads `CLICKUP_API_TOKEN`. You can also set `api_token` explicitly in the provider block; OAuth access tokens can be supplied the same way. Explicit provider attributes take precedence over environment variables.

| Argument | Environment Variable | Default | Description |
|:---|:---|:---|:---|
| `api_token` | `CLICKUP_API_TOKEN` | — | ClickUp API token (Sensitive) |
| `base_url` | `CLICKUP_BASE_URL` | `https://api.clickup.com/api` | ClickUp V2 REST API endpoint override |
| `v3_base_url` | `CLICKUP_V3_BASE_URL` | `https://api.clickup.com/` | ClickUp V3 REST API endpoint override |

`base_url` and `v3_base_url` are useful for enterprise proxies, staging gateways, and mock-server tests.

### Example Usage

```terraform
# Look up the authorized Workspace (team) ID
data "clickup_authorized_teams" "current" {}

locals {
  team_id = data.clickup_authorized_teams.current.teams[0].id
}

# 1. Create a Space with project features
resource "clickup_space" "engineering" {
  team_id            = local.team_id
  name               = "Engineering"
  multiple_assignees = true
  private            = false

  features = {
    checklists         = { enabled = true }
    custom_fields      = { enabled = true }
    dependency_warning = { enabled = true }
    due_dates = {
      enabled               = true
      remap_closed_due_date = false
      remap_due_dates       = false
      start_date            = true
    }
    portfolios         = { enabled = false }
    remap_dependencies = { enabled = true }
    tags               = { enabled = true }
    time_estimates     = { enabled = true }
    time_tracking      = { enabled = true }
  }
}

# 2. Create a Folder
resource "clickup_folder" "sprints" {
  space_id = clickup_space.engineering.id
  name     = "Sprint Management"
}

# 3. Create a List inside the Folder
resource "clickup_list" "sprint_active" {
  folder_id = clickup_folder.sprints.folder_id
  name      = "Sprint 42"
  content   = "Active sprint items and deliverables"
}

# 4. Create a Task
resource "clickup_task" "infra_task" {
  list_id     = clickup_list.sprint_active.id
  name        = "Automate Infrastructure"
  description = "Provision cloud infrastructure and CI/CD pipelines"
  priority    = 1 # 1: Urgent, 2: High, 3: Normal, 4: Low
  status      = "to do"
}

# 5. Create a Webhook for automated event notifications
resource "clickup_webhook" "task_alerts" {
  team_id  = tonumber(local.team_id)
  endpoint = "https://hooks.example.com/clickup"
  events   = ["taskCreated", "taskUpdated", "taskDeleted"]
  space_id = clickup_space.engineering.id
}

# 6. Create a Chat Channel (V3 API)
resource "clickup_chat_channel" "devops" {
  workspace_id = local.team_id
  name         = "devops-alerts"
  description  = "Deployment and incident notifications"
  visibility   = "PUBLIC"
}
```

For Views, Goals/OKRs, Time Tracking, comments, and importing existing resources, see the [Getting Started guide](docs/guides/getting-started.md).

---

## Resources & Data Sources

The provider includes **33 resources** and **52 data sources** organized by ClickUp domain:

- **Workspace & Teams**: Workspace and user lookups, plan and seat data, team Views, and available fields.
- **Spaces, Folders & Lists**: Spaces, Space tags, Folders, Lists (including folderless Lists), and templates.
- **Views**: Team, Space, Folder, and List Views, plus View tasks.
- **Tasks**: Tasks, checklists, checklist items, tags, dependencies, links, custom field values, comments, and template/member queries.
- **Communication**: Chat Channels (V3) and task, List, and View comments with threaded replies.
- **Webhooks**: Webhook management and lookup.
- **Goals & OKRs**: Goals and Key Results.
- **Time Tracking**: Time entries, task time, running timers, tags, history, tracked time, and time-in-status queries.
- **Access & Governance**: Guests, scoped guest access, Workspace users, user groups, custom roles, custom task types, shared hierarchy, audit logs (V3), and accessible custom fields.

For the complete, versioned schema for every resource and data source, see the [Terraform Registry documentation](https://registry.terraform.io/providers/rixlhq/clickup/latest/docs). For the resource-by-resource mapping to ClickUp API V2 and V3 endpoints, see the [API Coverage guide](docs/guides/api-coverage.md).

---

## Documentation

- [Getting Started](docs/guides/getting-started.md) — end-to-end setup for Terraform and OpenTofu covering the workspace hierarchy, tasks, webhooks, and chat channels.
- [Authentication](docs/guides/authentication.md) — Personal API tokens, OAuth access tokens, environment variables, and endpoint overrides.
- [Importing Existing Resources](docs/guides/importing-existing-resources.md) — `import` blocks, `terraform import`, and import ID formats.
- [API Coverage](docs/guides/api-coverage.md) — mapping of ClickUp API V2 and V3 endpoints to provider resources and data sources.
- [Terraform Registry Documentation](https://registry.terraform.io/providers/rixlhq/clickup/latest/docs) — full resource and data source schemas.

---

## Development

This repository uses [mise](https://mise.jdx.dev/) to manage tool versions and build tasks.

### Prerequisites

- [Go](https://go.dev/doc/install) >= 1.27
- [mise](https://mise.jdx.dev/)
- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0

### Setup

```sh
# Install the toolchain and configure git hooks
mise install
```

### Common Tasks

```sh
# Default check: format, lint, build, and unit tests
mise run

# Build the provider
mise run build

# Run unit tests
mise run test

# Run acceptance tests against the mock ClickUp server (sets TF_ACC=1)
mise run testacc

# Run golangci-lint
mise run lint

# Check Go formatting (use `mise run fmt` to rewrite files)
mise run fmt-check

# Generate Registry docs, then check docs subcategories and example formatting
mise run docs
mise run docs-check

# Regenerate provider code from the ClickUp OpenAPI V2 spec
mise run generate

# Regenerate the typed V3 API client from the ClickUp OpenAPI V3 spec
mise run generate-v3
```

---

## Contributing

Contributions, bug reports, and feature requests are welcome! Open an issue or pull request in [GitHub Issues](https://github.com/rixlhq/terraform-provider-clickup/issues). Use [Conventional Commits](https://www.conventionalcommits.org/) with a scope (for example `fix(space): ...`), and run `mise run` and `mise run docs-check` before submitting.

---

## License

This project is licensed under the [MIT License](LICENSE).
