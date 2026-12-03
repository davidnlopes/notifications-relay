# Quality gates

## Deterministic gates

| Name | Command | Purpose |
| --- | --- | --- |
| Go static checks | `task go:fmt-check go:vet go:tidy-check` | Go files are gofmt -s clean, pass go vet, and go.mod and go.sum are tidy. |
| Go tests and build | `task go:test go:build` | Every Go test passes and the relay binary builds. |
| YAML and workflows | `task lint:yaml lint:actions` | Tracked YAML passes yamllint --strict and the GitHub workflows pass actionlint. |

## Judgment gates

| Name | Description | Purpose |
| --- | --- | --- |
