# ClickUp Terraform Provider — Project Notes

## Local development commands

This project uses `mise`. The common tasks are defined in `mise.toml`:

- Build: `mise run build` (or `go build -v ./...`)
- Unit tests: `mise run test` (or `go test -v -cover -timeout=120s -parallel=10 ./...`)
- Acceptance tests: `mise run testacc` (requires `TF_ACC=1`)
- Live ClickUp tests: `mise run testlive` (see E2E testing)
- Lint: `mise run lint` (or `golangci-lint run ./...`)
- Lint rules: `mise run lint-rules`, after changing `tools/lintrules` (see Guard rails)
- Format: `mise run fmt` (or `gofmt -s -w -e .`)
- Generate: `mise run generate`

CI fails if `mise run generate`, `mise run generate-v3` or `mise run docs`
changes committed files.

## Guard rails

Mistakes that were made more than once are enforced. When you fix a bug that
could come back elsewhere, add a rule in the same PR:

- **Code patterns:** `tools/lintrules/rules.go` (ruleguard, run by
  golangci-lint) and `forbidigo` in `.golangci.yml`. They cover unescaped URL
  path segments, `json.Unmarshal` into `any` (corrupts large IDs), HTTP clients
  without the retrying transport, a `Read` that copies the prior state, and data
  sources that only warn on a 404. Add a reported and an allowed example to
  `tools/lintrules/internal/cases`, then run `mise run lint-rules`.
- **Resource wiring:** `internal/provider/resource_invariants_test.go` checks
  every registered resource: no create-only fields, missing objects leave the
  state, associations detect removal, and import IDs fill all path parameters.
  Exceptions are listed there with a reason.

## Conventional Commits and PR workflow

- Use Conventional Commits with a scope: `feat(scope):`, `fix(scope):`, `test(scope):`, `refactor(scope):`, `chore(scope):`, `docs(scope):`.
- Keep each commit to one logical, reviewable change.
- Stack PRs on top of each other for large features:
  - Branch `pr-1-...` from `main`.
  - Branch `pr-2-...` from `pr-1-...`, etc.
  - Open each PR against its base branch. Merge from the bottom up.
- Rebase the next branch after its parent merges. Use force-with-lease only on feature branches, never on `main`.
- Do not rewrite shared history without explicit confirmation.

## E2E testing

- Default e2e target is a mock ClickUp HTTP server using `net/http/httptest` and `terraform-plugin-testing`.
- Run: `TF_ACC=1 go test ./...`
- A parallel live-ClickUp acceptance suite (`internal/provider/live_*_test.go`) checks the spec against reality. It is skipped unless `TF_ACC=1` and `CLICKUP_LIVE_TEST=1`, and needs `CLICKUP_API_TOKEN` and `CLICKUP_TEST_TEAM_ID`. Run it with `mise run testlive` or the manual `live-tests.yml` workflow. Use a dedicated test workspace, unique resource names under one test space, and cleanup.
- Add an acceptance test for every new resource/data source before the implementation.

## Roadmap to full provider

1. **PR-1: Fix broken Phase 2 resources + e2e harness**
   - Add `terraform-plugin-testing`, `AGENTS.md`, and a mock `httptest` server.
   - Acceptance tests for existing hand-written and one generated resource.
   - Fix `goal` read response wrapping and `owners` mapping, `user_group` create `members` handling, `view.filters.fields` shape, `space_tag` update color keys, and any other spec-vs-reality issues.
2. **PR-2: Evaluate and integrate a generated Go client**
   - Generate `internal/clickupapi` from a cleaned OpenAPI 3.1 spec (`ClickUp_PUBLIC_API_V2.prepared.json`) using `oapi-codegen` or `ogen`. Spike both; choose the one that needs the least hand-patching.
   - Add client unit tests.
   - Refactor `clickupclient.Client` into a thin wrapper around the generated client (or keep the existing interface and delegate).
   - **Spike findings (2026-08-24):** ClickUp ships two separate API surfaces:
     - **V2** (`ClickUp_PUBLIC_API_V2.json`, OpenAPI 3.1, 83 paths, 0 component
       schemas, 79 path-local `$ref`s): the current provider surface. oapi-codegen
       fails on 3.1 `null` type. ogen fails on the raw spec and only works on the
       prepared spec with `ignore_not_implemented: ["all"]`, producing 252K lines
       with 138/413 ops skipped and critical schemas (views, custom_fields) as
       `any`. Neither eliminates `tools/prepareopenapi`. A generated typed
       client is not a win for the current dynamic/generic V2 architecture.
     - **V3** (`ClickUp_PUBLIC_API_V3.yaml`, OpenAPI 3.0, 46 paths, 492
       component schemas): chat, docs, audit logs, ACLs, attachments — partially
       implemented. ogen generates cleanly from the raw spec (the only
       preparation is `tools/preparev3openapi`, which types ID path parameters
       as int64 so they are not sent as `123.0000000000`): 66K lines, 35/35 client operations, only 8 `any` types out
       of 156 schemas. Typed structs with getters (e.g.
       `ChatCreateChatChannel{Name, Description OptString, UserIds []string}`).
   - **Recommendation:** keep the hand-written dynamic client for V2 (it fits
     the generic-resource architecture); generate a typed client with ogen for
     V3 only, where the spec is clean and the API surface is new. Add V3
     resources/data sources (chat channels, docs, audit logs) backed by the
     generated `internal/clickupv3` client. Re-evaluate oapi-codegen if V3
     grows 3.1 features.
3. **PR-3: Complete remaining resources and data sources**
   - Use `go run ./tools/auditcoverage --target all` to track remaining V2 and V3 endpoint coverage.
   - Add generic and hand-written resources, with acceptance tests for each.
4. **PR-4: Documentation, CI, and full e2e validation**
   - Run `tfplugindocs generate`, add examples.
   - GitHub Actions: build, unit tests, lint, mock acceptance tests, and optional live-ClickUp job.
   - Final full `TF_ACC` run.

## Documentation & examples

- Registry docs are generated with `mise run docs` (`tfplugindocs` plus `go run ./tools/docsubcategories`). Do not hand-edit generated files under `docs/`; edit `templates/`, `examples/`, or provider schema descriptions instead.
- Whenever a resource or data source is added/changed:
  - Resource: add `examples/resources/clickup_<name>/resource.tf`, plus `import.sh` for importable resources.
  - Data source: add `examples/data-sources/clickup_<name>/data-source.tf`.
  - Update the subcategory mapping in `tools/docsubcategories/subcategories.go`.
  - Update `templates/index.md.tmpl`, `templates/guides/api-coverage.md`, and `README.md` as needed.
- Run `mise run docs-check` after docs changes (also enforced in lefthook and CI).

## Notes

- The ClickUp OpenAPI spec is `3.1.0`, not "v2". Any client generator must support OpenAPI 3.1 or be preceded by a conversion step.
- The generated client is a low-level HTTP package only. It does not replace Terraform-specific response mapping and schema work.
- `go run ./tools/auditcoverage --target all` is the source of truth for V2 and V3 endpoint coverage.
