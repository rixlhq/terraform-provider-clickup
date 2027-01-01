# Contributing

[AGENTS.md](AGENTS.md) is the reference for project commands, documentation
rules and the commit and pull request workflow. This page covers what you need
to get started.

## Setup

Install [mise](https://mise.jdx.dev/), then from the repository root:

```sh
mise install     # pinned Go, Terraform, linters and generators; installs git hooks
mise run build
mise run         # format, lint, build and test
```

## Generated files

Do not edit these by hand. Change the input, regenerate and commit the result.

| Files | Command | Edit instead |
| :--- | :--- | :--- |
| `internal/provider/resources.go`, `datasources.go`, `generated/` | `mise run generate` | `tools/` (the generation pipeline) |
| `docs/` | `mise run docs` | `templates/`, `examples/`, schema descriptions |
| `internal/clickupv3/` (except `ogen.yml`) | `mise run generate-v3` | `ClickUp_PUBLIC_API_V3.yaml`, `internal/clickupv3/ogen.yml` |

CI fails if the V2 code or the docs are out of date.

## Tests

- `mise run test`: unit tests.
- `mise run testacc`: acceptance tests against a mock ClickUp server.
- `mise run testlive`: acceptance tests against the real ClickUp API. They
  create and delete objects, so use a dedicated test workspace and set
  `CLICKUP_API_TOKEN` and `CLICKUP_TEST_TEAM_ID`. Maintainers can also run the
  "Live ClickUp tests" workflow by hand.

Also run `mise run lint` and, after documentation changes, `mise run docs-check`.

## Commits and pull requests

Use [Conventional Commits](https://www.conventionalcommits.org/) with a scope,
for example `fix(space): ...`, with one logical change per commit. Open pull
requests against `main`; see [AGENTS.md](AGENTS.md#conventional-commits-and-pr-workflow)
for stacking large changes.

Report security problems as described in [SECURITY.md](SECURITY.md), not in a
public issue.
