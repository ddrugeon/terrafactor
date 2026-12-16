# How to refactor resources without recreating them

This guide shows you how to rename resources, or move them in or out of modules, in a project that is already deployed. It assumes that you know Terraform or OpenTofu. With OpenTofu, replace `terraform` with `tofu`.

## 1. Start from a clean plan

Before you change the code, check that the plan is empty. Otherwise you cannot tell the effects of the refactoring from changes that were already pending.

```console
$ terraform plan
```

## 2. Export the state

```console
$ terraform state pull > state.json
```

This works with local and remote backends, and it decrypts states encrypted by OpenTofu.

The file can contain secrets in plain text. Do not commit it.

## 3. Find the current addresses

```console
$ terrafactor resources list -t state.json
```

In a large state, filter on a resource. The filter matches it in every module:

```console
$ terrafactor resources list -t state.json -f aws_instance.web
```

## 4. Change the code

Rename or move the `resource` blocks in your `.tf` files. Keep their arguments as they are, so that the plan only shows moves.

## 5. Generate the `moved` blocks

Run `refactor` once per resource, and append each block to the same file:

```console
$ terrafactor resources refactor -t state.json aws_instance.web aws_instance.frontend >> moved.tf
$ terrafactor resources refactor -t state.json aws_eip.web module.network.aws_eip.frontend >> moved.tf
```

Quote addresses that contain a key, so that the shell keeps the quotes and brackets:

```console
$ terrafactor resources refactor -t state.json 'module.app["eu"].aws_instance.web' aws_instance.web_eu >> moved.tf
```

Depending on the resource:

- **If it uses `count` or `for_each`**, give its address without index. One block moves every instance, and each instance keeps its index.
- **If it has a single instance and now uses `for_each` or `count`**, give the index in the new address: `'aws_instance.web["eu"]'` or `'aws_instance.web[0]'`.
- **If you want to rename a key, or move only some instances**, write the `moved` block by hand. terrafactor only moves whole resources.
- **If you rename a module call**, write one block by hand, such as `from = module.old` and `to = module.new`. It moves everything that the module contains.

## 6. Check the plan

```console
$ terraform init
$ terraform plan
```

Every resource you moved must appear as `has moved to`, and the summary must be:

```
Plan: 0 to add, 0 to change, 0 to destroy.
```

If a resource is still destroyed and created again, do not apply. Compare the `to` address with the code: terrafactor checks that the old address exists in the state, but it does not read your `.tf` files.

## 7. Apply, then delete the exported state

```console
$ terraform apply
$ rm state.json
```

Keep `moved.tf` until every environment that uses this code has been applied. In a module that other people use, keep it for good: removing it would make Terraform recreate the resources of those who have not upgraded yet.

## See also

- [Command-line reference](../reference/cli.md), for the address format and the error messages
- [Why terrafactor](../explanation/why-terrafactor.md), for the alternatives to `moved` blocks
