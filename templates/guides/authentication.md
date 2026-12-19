---
page_title: "Authentication - Terraform Provider for ClickUp"
subcategory: ""
description: |-
  How to authenticate the Terraform Provider for ClickUp using a Personal API Token or OAuth access token, environment variables, and endpoint overrides.
---

# Authentication

The Terraform Provider for ClickUp authenticates against the ClickUp Public APIs (V2 and V3) with a bearer API token. It works with both **Terraform** and **OpenTofu**.

---

## Personal API Token

1. Sign in to ClickUp.
2. Open **Settings > Apps > API Token**.
3. Click **Generate**, copy the token, and store it securely.

Provide the token through the `CLICKUP_API_TOKEN` environment variable (recommended):

```sh
export CLICKUP_API_TOKEN="pk_1234567_abcdef..."
```

Or set it explicitly in the provider block with a sensitive variable:

```hcl
variable "clickup_api_token" {
  type      = string
  sensitive = true
}

provider "clickup" {
  api_token = var.clickup_api_token
}
```

> **Note:** OAuth access tokens can also be supplied through `api_token` when your integration is authorized to act on a Workspace.

---

## Environment Variables

All provider attributes can be supplied via environment variables when unset or empty:

| Environment Variable | Provider Attribute | Default | Description |
| :--- | :--- | :--- | :--- |
| `CLICKUP_API_TOKEN` | `api_token` | — | ClickUp API token (Sensitive). |
| `CLICKUP_BASE_URL` | `base_url` | `https://api.clickup.com/api` | ClickUp V2 REST API base URL override. |
| `CLICKUP_V3_BASE_URL` | `v3_base_url` | `https://api.clickup.com/` | ClickUp V3 REST API base URL override. |

Non-empty provider attributes take precedence over environment variables. When an attribute is unset or an empty string, the provider falls back to the matching environment variable.

---

## Endpoint Overrides

`base_url` and `v3_base_url` are intended for enterprise proxies, staging gateways, or tests that use a mock ClickUp server:

```hcl
provider "clickup" {
  base_url    = "https://clickup-proxy.example.com/api"
  v3_base_url = "https://clickup-proxy.example.com/"
}
```

The provider uses the V2 surface for most resources and data sources, and the V3 surface for Chat Channels (`clickup_chat_channel`) and Audit Logs (`clickup_audit_logs`). See [API Coverage](api-coverage.md) for the endpoint mapping.

---

## Security Best Practices

- Prefer `CLICKUP_API_TOKEN` or `api_token = var.clickup_api_token` with a sensitive variable instead of committing tokens.
- Mark token variables `sensitive = true`.
- Rotate tokens in ClickUp and update CI secrets if a token is exposed.
- Restrict access to Terraform state/plans because plans can include task content and webhook secrets.
- Use separate ClickUp Workspaces or tokens for development and production automations.

---

## Related Guides

- [Getting Started](getting-started.md)
- [Importing Existing Resources](importing-existing-resources.md)
- [API Coverage](api-coverage.md)
