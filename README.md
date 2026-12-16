[![Release](https://img.shields.io/github/release/ddrugeon/terrafactor.svg)](https://github.com/ddrugeon/terrafactor/releases/latest)
![Go Build & Test](https://github.com/ddrugeon/terrafactor/workflows/Go%20Build%20&%20Test/badge.svg)
![Release with goreleaser](https://github.com/ddrugeon/terrafactor/workflows/Release%20with%20goreleaser/badge.svg)
![Issues](https://img.shields.io/github/issues/ddrugeon/terrafactor)
![License](https://img.shields.io/github/license/ddrugeon/terrafactor)

# terrafactor

A simple cli to generate move instruction for terraform and OpenTofu when refactoring files.

## Installation

### go install (requires Go 1.26+)

```console
$ go install github.com/ddrugeon/terrafactor@latest
```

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

### Generate a `moved` block

```console
$ terraform state pull > state.json
$ terrafactor resources refactor -t state.json null_resource.old module.app.null_resource.new
moved {
  from = null_resource.old
  to   = module.app.null_resource.new
}
```

- Addresses have the form `type.name` or `module.name.type.name`. Nested modules and module keys, such as `module.a["key"].module.b.type.name`, are supported.
- `old_location` must match a managed resource exactly: `type.name` only designates the root module.
- One block moves every instance of a `count` or `for_each` resource, and each instance keeps its key.
- `new_location` can have an index, such as `type.name["key"]`, only when the resource has a single instance without index.
- Errors are printed on stderr with exit code 1, so the output can be redirected to a `.tf` file.

### Compatibility

Only state files in format version 4 are supported. Terraform 0.12 and later and every OpenTofu version use this format.

The generated blocks were checked with Terraform 1.17.3 and OpenTofu 1.13.11. `moved` blocks need Terraform 1.1 or later, or any OpenTofu version.

With OpenTofu, get the state file with `tofu state pull`:

```console
$ tofu state pull > state.json
```

This command also decrypts the state when [state encryption](https://opentofu.org/docs/language/state/encryption/) is enabled. terrafactor cannot read an encrypted state file directly. The pulled file is not encrypted: delete it after use.


### Available Options

| Option                  | Description                                                                                    |
|-------------------------|------------------------------------------------------------------------------------------------|
| `-h`, `--help`          | Show help                                                                                      |
| `-f`, `--filter` string | (optional) Filter string to apply - Example: datadog_synthetics_private_location.main          |
| `-t`, `--tfstate` path  | (required) Path of the terraform state in json                                                 |


