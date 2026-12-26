# openapidrift

Pure-Go standard library CLI that compares the live ClickUp Public API OpenAPI specifications against the committed repository baselines.

## Built-in targets

| Target | Display name | Live spec URL | Baseline path |
| --- | --- | --- | --- |
| `v2` (default) | ClickUp API v2 | `https://developer.clickup.com/openapi/clickup-api-v2-reference.json` | `ClickUp_PUBLIC_API_V2.json` |
| `v3` | ClickUp API v3 | `https://developer.clickup.com/openapi/ClickUp_PUBLIC_API_V3.yaml` | `ClickUp_PUBLIC_API_V3.yaml` |

Both specs are served as JSON from `developer.clickup.com` (ReadMe.io). Requests send browser-like headers matching `.github/workflows/spec-regeneration.yml` and validate that the response contains an `openapi` version field.

Normalization for comparison ignores `info.version` and JSON key ordering while preserving exact JSON numbers. When refreshing a committed baseline with `--update-baseline`, `info.version` is preserved so the file remains a valid OpenAPI input for `mise run generate` and `mise run generate-v3`.

## Usage

Check for drift against the committed baseline:

```shell
go run ./tools/openapidrift --target v2 --report /tmp/clickup-v2-drift.md
go run ./tools/openapidrift --target v3 --report /tmp/clickup-v3-drift.md
```

Override defaults with `--spec-url` (or `OPENAPI_SPEC_URL`), `--baseline`, and `--name`.

Refresh a committed baseline after reviewing and implementing API changes:

```shell
go run ./tools/openapidrift --target v2 --update-baseline
go run ./tools/openapidrift --target v3 --update-baseline
```

Use `--write-outputs` in GitHub Actions to append `target`, `name`, `drift`, `live_version`, `baseline_version`, `summary`, and `fingerprint` to `$GITHUB_OUTPUT`, and `--fail-on-drift` to exit non-zero when drift is detected.
