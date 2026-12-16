# Getting started with terrafactor

In this tutorial, we will create a small Terraform project, move its only resource into a module, and use terrafactor to do it without destroying anything.

Everything happens on your machine: we use `terraform_data`, a resource built into Terraform, so you need no cloud account and nothing can be billed. If something goes wrong, delete the directory and start again.

You need:

- Terraform 1.4 or later. If you use OpenTofu, type `tofu` instead of `terraform` in every command.
- Go 1.26 or later, to install terrafactor.

## Install terrafactor

```console
$ go install github.com/ddrugeon/terrafactor@latest
```

Check that your shell finds it:

```console
$ terrafactor version
```

You should see a few lines, including `Version: dev`. If the command is not found, add the Go binary directory to your `PATH`, then try again:

```console
$ export PATH="$PATH:$(go env GOPATH)/bin"
```

## Create a project

Create an empty directory and go into it:

```console
$ mkdir terrafactor-tutorial
$ cd terrafactor-tutorial
```

Create a file named `main.tf` with this content:

```hcl
resource "terraform_data" "server" {
  input = "web"
}
```

Now create the resource:

```console
$ terraform init
$ terraform apply -auto-approve
```

The last line should be:

```
Apply complete! Resources: 1 added, 0 changed, 0 destroyed.
```

Terraform now tracks a resource at the address `terraform_data.server`.

## Look at the state

Save the state to a file, then ask terrafactor what it contains:

```console
$ terraform state pull > state.json
$ terrafactor resources list -t state.json
```

The output should look like this, with your own Terraform version:

```
Terraform Version:        1.17.3
Processed State file:     state.json

└── Resources
    └── terraform_data.server
```

Notice the address of our resource. We will need it soon.

## Move the resource into a module

Create a directory named `app`:

```console
$ mkdir app
```

In this directory, create a file named `main.tf` (so `app/main.tf`) with this content:

```hcl
resource "terraform_data" "web" {
  input = "web"
}
```

Then replace the whole content of the first `main.tf`, at the root of the project, with:

```hcl
module "app" {
  source = "./app"
}
```

The resource is the same, but it is now called `web` and lives in the module `app`. Let's see what Terraform thinks of it:

```console
$ terraform init
$ terraform plan
```

Look at the summary:

```
Plan: 1 to add, 0 to change, 1 to destroy.
```

Terraform wants to destroy our resource and create another one. With a real database, the data would be lost. We did not apply this plan, so nothing has changed yet.

## Generate the `moved` block

Give terrafactor the old address and the new one, and write the result to `moved.tf`:

```console
$ terrafactor resources refactor -t state.json terraform_data.server module.app.terraform_data.web > moved.tf
```

Open `moved.tf`. You should see:

```hcl
moved {
  from = terraform_data.server
  to   = module.app.terraform_data.web
}
```

Run the plan again:

```console
$ terraform plan
```

This time, the output contains:

```
  # terraform_data.server has moved to module.app.terraform_data.web
```

and the summary has changed:

```
Plan: 0 to add, 0 to change, 0 to destroy.
```

Notice that nothing is destroyed any more.

## Apply the move

```console
$ terraform apply -auto-approve
```

You should see:

```
Apply complete! Resources: 0 added, 0 changed, 0 destroyed.
```

Check the address of the resource:

```console
$ terraform state list
module.app.terraform_data.web
```

The resource has moved into the module, and it was never recreated.

## Clean up

```console
$ terraform destroy -auto-approve
$ cd ..
$ rm -r terrafactor-tutorial
```

## What you have done

You moved a resource into a module, saw that Terraform wanted to destroy it, and fixed that with a generated `moved` block.

From here:

- To do this on a real project, follow [How to refactor resources without recreating them](../how-to/refactor-resources.md).
- To understand what happened, read [Why terrafactor](../explanation/why-terrafactor.md).
- To look up a command or an address format, see the [command-line reference](../reference/cli.md).
