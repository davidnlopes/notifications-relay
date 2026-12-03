# Quality gates

## Deterministic gates

| Name | Command | Purpose |
| --- | --- | --- |
| Go static checks | `task go:fmt-check go:tidy-check go:golangci` | Go files are gofmt -s clean, go.mod and go.sum are tidy, and golangci-lint (which includes go vet) reports nothing. |
| Go tests and build | `task go:test go:build` | Every Go test passes and the relay binary builds. |
| YAML and workflows | `task lint:yaml lint:actions` | Tracked YAML passes yamllint --strict and the GitHub workflows pass actionlint. |

## Judgment gates

| Name | Description | Purpose |
| --- | --- | --- |
