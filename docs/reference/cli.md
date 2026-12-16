# Command-line reference

```
terrafactor COMMAND [FLAGS]
```

| Command                                   | Description                                               |
|-------------------------------------------|-----------------------------------------------------------|
| [`resources list`](#resources-list)       | List the resources of a state file                        |
| [`resources refactor`](#resources-refactor) | Generate a `moved` block                                |
| `version`                                 | Print the version of terrafactor and its build information |
| `completion SHELL`                        | Generate a completion script for `bash`, `zsh`, `fish` or `powershell` |
| `help [COMMAND]`                          | Print the help of a command                               |

Every command accepts `-h`, `--help`.

terrafactor only reads the state file given with `--tfstate`. It does not modify it, read `.tf` files, run Terraform or OpenTofu, or access the network.

## `resources list`

```
terrafactor resources list -t PATH [-f ADDRESS]
```

Prints the Terraform or OpenTofu version recorded in the state, the path of the state file, and the address of each managed resource instance. Data sources are not listed.

| Option                     | Required | Description                                   |
|----------------------------|----------|-----------------------------------------------|
| `-t`, `--tfstate` *path*   | yes      | Path of the state file, in JSON               |
| `-f`, `--filter` *address* | no       | Only list the resources that match an address |

The filter is an [address](#addresses) without instance index:

| Filter               | Matches                                          |
|----------------------|--------------------------------------------------|
| none, or empty       | Every managed resource                           |
| `type.name`          | This resource in the root module and any module  |
| `module.a.type.name` | This resource in `module.a` only                 |

A filter that matches nothing gives an empty list and exit code 0.

## `resources refactor`

```
terrafactor resources refactor -t PATH OLD_LOCATION NEW_LOCATION
```

Prints a `moved` block on the standard output.

| Option                   | Required | Description                     |
|--------------------------|----------|---------------------------------|
| `-t`, `--tfstate` *path* | yes      | Path of the state file, in JSON |

| Argument       | Description                                                                                             |
|----------------|---------------------------------------------------------------------------------------------------------|
| `OLD_LOCATION` | [Address](#addresses) of a managed resource of the state, without instance index. `type.name` only designates the root module. |
| `NEW_LOCATION` | New [address](#addresses). It can have an instance index only if the resource has a single instance without index. |

The block has no index on its `from` address, so it applies to every instance of a `count` or `for_each` resource.

`NEW_LOCATION` is not compared with the state or the configuration.

Example:

```console
$ terrafactor resources refactor -t state.json null_resource.old module.app.null_resource.new
moved {
  from = null_resource.old
  to   = module.app.null_resource.new
}
```

## Addresses

```
[module.NAME[INDEX].]...TYPE.NAME[INDEX]
```

| Part      | Format                                                                       |
|-----------|------------------------------------------------------------------------------|
| `module.` | Zero or more nested modules, each with an optional index                     |
| `TYPE`, `NAME` | A letter or `_`, followed by letters, digits, `_` or `-`                |
| `INDEX`   | `[0]` for `count`, `["key"]` for `for_each`                                  |

Examples:

| Address                                     | Designates                              |
|---------------------------------------------|-----------------------------------------|
| `null_resource.app`                         | A resource of the root module           |
| `module.a.null_resource.app`                | A resource of a module                  |
| `module.a["key"].module.b.null_resource.app` | A resource of a nested module          |
| `null_resource.app["key"]`                  | An instance of a `for_each` resource    |

Addresses of data sources (`data.type.name`) and of whole modules (`module.a`) are not accepted.

## State file

| Property       | Supported                                                                        |
|----------------|----------------------------------------------------------------------------------|
| Format version | 4, used by Terraform 0.12 and later and by every OpenTofu version                |
| Source         | The output of `terraform state pull` or `tofu state pull`, or a local state file |
| Encryption     | None. `tofu state pull` decrypts the state.                                      |

Resource attributes and outputs are not decoded.

## Exit codes and errors

| Exit code | Meaning                                                             |
|-----------|---------------------------------------------------------------------|
| 0         | Success                                                             |
| 1         | Error. The message is on the standard error, and the standard output is empty. |

| Message                                              | Cause                                                                      |
|------------------------------------------------------|----------------------------------------------------------------------------|
| `no managed resource found at ...`                   | `OLD_LOCATION` is not in the state, or is a data source                    |
| `address must conform to pattern: ...`               | The argument or the filter is not a valid [address](#addresses)            |
| `... designates a single instance`                   | `OLD_LOCATION` has an instance index                                       |
| `... uses count or for_each, so it cannot be moved to the single instance ...` | `NEW_LOCATION` has an instance index, but the resource has indexed instances |
| `filter cannot have an instance index`               | The filter ends with an index                                              |
| `cannot open terraform state file`                   | The file does not exist or is not readable                                 |
| `the state is encrypted by OpenTofu`                 | The state file was read without `tofu state pull`                          |
| `unsupported format version ...`                     | The state file is not in format version 4                                  |
