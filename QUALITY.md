# Quality gates

Quality gates encode what a correct change on this project looks like. Run the deterministic gates locally before opening a pull request, and use your own judgment to assess the judgment gates (if they exist).

## Deterministic gates

| Name | Command | Purpose |
| --- | --- | --- |
| Go static checks | `task go:fmt-check go:tidy-check go:golangci` | The Go code is gofmt -s clean, passes golangci-lint, and go.mod and go.sum are tidy. |
| Go tests and build | `task go:test go:build` | The Go unit tests pass and the relay binary builds. |
| YAML and workflows | `task lint:yaml lint:actions` | Every tracked YAML file passes yamllint --strict and the workflows pass actionlint. |
| Comments | `task lint:ast-grep` and `task lint:ast-grep-test` | No Go, YAML or HCL file or Dockerfile keeps a comment written for people, only comments a tool reads, and the rules' own tests pass. |

## Changing the quality gates

* Never change this document without the user explicit approval.
* You can propose changes to this document (add, edit or remove gates), by showing the user the specific edits you want to make for his approval.
* When a deterministic gate changes, make sure `quality:gates` task on `Taskfile.yml` is updated accordingly.
