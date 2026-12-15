# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

terrafactor is a Go CLI that reads a Terraform state file (JSON, format version 4) and prints the `moved` blocks needed when resources are renamed or moved into modules.

## Commands

```bash
make go-build                  # build to bin/terrafactor
make test                      # go test ./...
go test ./internal/state -run TestCreateResourceFilterFromString   # single test
go test ./internal/state -run 'TestFromReader/Empty_state_file'    # single subtest

go run . resources list -t path/to/state.json [-f type.name]
go run . resources refactor -t path/to/state.json old_location new_location
```

`golangci-lint run` fails with golangci-lint v2: `.golangci.yaml` is still in v1 format (no `version` key). Formatting follows gofumpt; `golangci-lint fmt --no-config -E gofumpt <file>` works without the config.

## Architecture

Both subcommands follow the same pipeline: the command in `cmd/resources` opens the state file, `state.FromReader` decodes it, `CreateResourceFilterFromString` parses the location argument, and `ListResources` applies the filter. `list` renders the result as a pterm tree; `refactor` prints `state.GenerateMovedStatement` for each match.

- `internal/state` holds all the logic and does no terminal output beyond logging decode errors. `cmd/resources` handles flags, file access, rendering and `os.Exit`.
- Flag names, shorthands and help text live in the `options.Args` map (`cmd/options/args.go`). Parsed flag values are package-level globals in `options`, shared by the subcommands.
- The viper setup (`TFCT_` env prefix) isn't bound to any flag, so `TFCT_*` variables currently have no effect.

### Filter semantics

- Accepted forms are exactly `type.name` and `module.<name>.type.name`. Nested modules and indexed addresses (`module.a["x"]`) are not supported.
- An empty filter field matches everything, so `type.name` also matches that resource inside any module.
- `list` shows only `managed` resources; `refactor` doesn't check the mode, so it also matches data sources.

### Known defects

Remove each entry when it is fixed.

- `index_key` is decoded as a string, so `count` resources (integer keys) lose their index and produce duplicate, unindexed `moved` blocks.
- `TerraformOutputValue.Value` is an `int`, so states with any other output type cause a decode error.
- `FromReader` only logs decode errors and returns whatever was decoded, so commands still exit 0.
- `version.Version` is a `const`, so GoReleaser's `-ldflags -X` can't set it and releases report `0.1.0`.

## Conventions

- Non-test Go files start with the MIT license header; copy it from an existing file.
- Tests live in external packages (`state_test`) and use testify `assert` with `t.Run` subtests.
- Commit prefixes drive the GoReleaser changelog: `feat:` and `fix:` get their own sections; `ci:`, `docs:`, `test:` and `chore` are left out.
- Pushing a `v*.*.*` tag triggers the GitHub release workflow.
- New functionality needs tests and an update to the command and option tables in `README.md`.
