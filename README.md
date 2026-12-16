[![Release](https://img.shields.io/github/release/ddrugeon/terrafactor.svg)](https://github.com/ddrugeon/terrafactor/releases/latest)
![Go Build & Test](https://github.com/ddrugeon/terrafactor/workflows/Go%20Build%20&%20Test/badge.svg)
![Release with goreleaser](https://github.com/ddrugeon/terrafactor/workflows/Release%20with%20goreleaser/badge.svg)
![Issues](https://img.shields.io/github/issues/ddrugeon/terrafactor)
![License](https://img.shields.io/github/license/ddrugeon/terrafactor)

# terrafactor

terrafactor generates the `moved` blocks that Terraform and OpenTofu need when you rename resources or move them into modules.

Without these blocks, renaming a resource in the code makes Terraform destroy it and create another one. terrafactor reads the state, checks that the resource exists, and prints the block to add to your code:

```console
$ terraform state pull > state.json
$ terrafactor resources refactor -t state.json null_resource.old module.app.null_resource.new
moved {
  from = null_resource.old
  to   = module.app.null_resource.new
}
```

It only reads the state file: it never changes your state, your code or your infrastructure.

## Documentation

| I want to                                         | Read                                                                                |
|---------------------------------------------------|-------------------------------------------------------------------------------------|
| Try terrafactor on an example, step by step       | [Getting started](docs/tutorials/getting-started.md)                                |
| Refactor a project that is already deployed       | [How to refactor resources without recreating them](docs/how-to/refactor-resources.md) |
| Look up a command, an address format or an error  | [Command-line reference](docs/reference/cli.md)                                     |
| Understand why the project exists and its limits  | [Why terrafactor](docs/explanation/why-terrafactor.md)                              |

To contribute, see [CONTRIBUTING.md](CONTRIBUTING.md).

## Installation

### go install (requires Go 1.26+)

```console
$ go install github.com/ddrugeon/terrafactor@main
```

This documentation describes the `main` branch. The latest release, v0.1.0, dates from 2022 and lacks many fixes: for example, it fails to read `count` indexes and exits with code 0 when the resource is not found.

### Verify a downloaded release

Archives published after v0.1.0 have a provenance attestation, which proves that they were built by this repository:

```console
$ gh attestation verify terrafactor_Linux_x86_64.tar.gz --repo ddrugeon/terrafactor
```

## Usage

```console
$ terrafactor COMMAND [FLAGS]
```

### Available Commands

| Command  | Description                             |
|----------|-----------------------------------------|
| help     | Help about any command                  |
| resources| command related to terraform resources  |
| version  | Print the version number of terrafactor |

### Available Subcommands

```console
$ terrafactor resources SUBCOMMAND [FLAGS]
```

| Command  | Description                           |
|----------|---------------------------------------|
| list     | list resources found in given tfstate |
| refactor | generate terraform moved directives   |

### Available Options

| Option                  | Description                                                                                    |
|-------------------------|------------------------------------------------------------------------------------------------|
| `-h`, `--help`          | Show help                                                                                      |
| `-f`, `--filter` string | (optional) Filter string to apply - Example: datadog_synthetics_private_location.main          |
| `-t`, `--tfstate` path  | (required) Path of the terraform state in json                                                 |

The [command-line reference](docs/reference/cli.md) describes the address format, the exit codes and the error messages.

## Compatibility

Only state files in format version 4 are supported. Terraform 0.12 and later and every OpenTofu version use this format.

The generated blocks were checked with Terraform 1.17.3 and OpenTofu 1.13.11. `moved` blocks need Terraform 1.1 or later, or any OpenTofu version.

With OpenTofu, get the state file with `tofu state pull`:

```console
$ tofu state pull > state.json
```

This command also decrypts the state when [state encryption](https://opentofu.org/docs/language/state/encryption/) is enabled. terrafactor cannot read an encrypted state file directly. The pulled file is not encrypted: delete it after use.
