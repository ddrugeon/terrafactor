# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

terrafactor is a Go CLI that reads a Terraform state file (JSON, format version 4) and prints the `moved` blocks needed when resources are renamed or moved into modules.

## Commands

```bash
mise install                   # install the Go, golangci-lint and GoReleaser versions of mise.toml
mise run build                 # build to bin/terrafactor
mise run test                  # go test ./...
mise run test-integration      # real Terraform and OpenTofu in containers, needs Docker
go test ./internal/state -run TestCreateResourceFilterFromString   # single test
go test ./internal/state -run 'TestFromReader/Empty_state_file'    # single subtest

go run . resources list -t path/to/state.json [-f type.name]
go run . resources refactor -t path/to/state.json old_location new_location
```

`mise run lint` checks lint and formatting with golangci-lint v2; `mise run fmt` applies gofumpt. `mise tasks` lists every task. CI runs the lint, the unit and integration tests, and a GoReleaser snapshot.

## Architecture

Both subcommands open the state file with `readState` (`cmd/resources/resources.go`), which calls `state.FromReader`. `list` applies a `ResourceFilter` through `ListResources` and renders a pterm tree. `refactor` looks up one resource with `FindManagedResource` and prints `GenerateMovedStatement`.

- `internal/state` holds all the logic and prints nothing. `cmd/resources` handles flags, file access and rendering.
- Commands use `RunE` and return errors; only `cmd.Execute` calls `os.Exit`. Cobra prints the error on stderr. Write output to `cmd.OutOrStdout()`, as users redirect it to `.tf` files.
- Flag names, shorthands and help text are constants in `cmd/options/args.go`. Flag values are local to each command constructor.
- The state file is untrusted input. `FromReader` rejects anything that isn't format version 4 or has a malformed address, so addresses can be printed without escaping. Index keys are not validated: print them with `%q` and escape `${` and `%{`, as `InstanceAddresses` does.
- Attributes and outputs are deliberately not decoded: they aren't needed and may hold secrets.

### Address semantics

`ParseAddress` (`internal/state/address.go`) is the only address parser.

- Accepted: `type.name`, with any module path before it, including nested and indexed modules (`module.a["x"].module.b.type.name`).
- `list -f type.name` matches that resource inside any module; an empty filter matches everything.
- `refactor type.name` matches only the root module, and only managed resources. No match is an error.
- `refactor` emits one block without index, which moves every `count` or `for_each` instance. An indexed `new_location` is accepted only for a resource with a single unindexed instance.

## Conventions

- Non-test Go files start with the MIT license header; copy it from an existing file.
- `integration/` is a separate Go module, so that testcontainers stays out of the CLI dependencies. `go test ./...` and `golangci-lint run` from the root skip it. It builds the CLI and checks that `plan` only reports moves. The tested versions are the image constants in `integration_test.go`: when they change, update the Compatibility section of `README.md`.
- Tests live in external packages (`state_test`) and use testify `assert` with `t.Run` subtests.
- Commit prefixes drive the GoReleaser changelog: `feat:` and `fix:` get their own sections; `ci:`, `docs:`, `test:` and `chore` are left out.
- Pushing a `v*.*.*` tag triggers the GitHub release workflow.
- New functionality needs tests and an update to the command and option tables in `README.md` and to `docs/reference/cli.md`.
- User documentation in `docs/` follows [Diátaxis](https://diataxis.fr): keep tutorials, how-to guides, reference and explanation in separate pages.
