# Why terrafactor

Terraform code ages like any other code. A name that made sense for one server no longer does for three, and a file that has grown too long asks to be split into modules. In most languages, renaming something is safe. In Terraform and OpenTofu, it can delete a database.

This page explains where that risk comes from, what `moved` blocks change, and what terrafactor adds to them.

## A name is an identity

Terraform keeps a state, which links each resource of the code to a real object. The link is the address of the resource, such as `aws_db_instance.main`. Nothing else in the code says which object it describes.

So when `aws_db_instance.main` becomes `module.database.aws_db_instance.this`, Terraform does not see a rename. It sees an address that has disappeared, whose object must be destroyed, and a new address, for which an object must be created. The plan is logical, but it is not what the author meant.

For some resources, this only costs a few minutes. For a database, a disk or a public IP address, it means an outage or lost data. The practical effect is that teams stop refactoring: the code keeps its old names because changing them is frightening.

## Telling Terraform about the move

There are two main ways to say that an object has only changed address.

The older one is `terraform state mv`. It changes the state at once, outside the usual cycle of plan, review and apply. It must be run again for each environment, at the right time relative to the code change, by someone who has write access to the state. Nothing in the repository shows that it happened.

The other one is the `moved` block, available since Terraform 1.1 and in every OpenTofu version. It is part of the code:

```hcl
moved {
  from = aws_db_instance.main
  to   = module.database.aws_db_instance.this
}
```

The move then goes through code review, shows up in the plan before anything happens, and applies by itself to each environment. This is usually the better choice, and it is why terrafactor generates these blocks rather than changing the state. `state mv` is still useful for what `moved` blocks cannot express, such as moving a resource to another state.

## What terrafactor adds

A `moved` block is short, and you can write it by hand. The difficulty is in getting it right. If the `from` address has a typo, Terraform does not report an error: the block designates something that does not exist, so it has no effect. The plan still destroys and creates the resource, and only a careful reader will notice, which gets harder as the refactoring grows.

terrafactor starts from the state, which is what Terraform itself compares the code to. It refuses to generate a block for a resource that is not there. It also knows whether a resource uses `count` or `for_each`, so it produces a single block for all the instances, and refuses to send several instances to a single one.

It does not replace reading the plan. terrafactor does not read the `.tf` files, so it cannot know whether the new address matches the code. The plan is what proves that a refactoring is neutral, and terrafactor only makes it more likely to be so on the first try.

## Deliberate limits

**It only reads.** terrafactor never changes the state or the code, and never runs Terraform. The worst it can produce is a wrong block, which the plan will show. This is also why it prints to the standard output: you decide where the block goes.

**It does not guess.** A tool could compare the plan with the state and suggest moves between resources that look alike. But two similar resources are not always the same object, and a wrong guess would attach the code to the wrong one. terrafactor asks you for both addresses. The cost is one command per resource, which can be tedious for a large refactoring.

**It ignores what it does not need.** A state often holds passwords and keys in plain text. terrafactor does not decode attributes or outputs, so it cannot display them.

**It moves whole resources.** Renaming a `for_each` key or a whole module is a matter of one hand-written block, and the state would add little to it.

## When you do not need it

For a single rename in a small project, writing the block by hand and reading the plan is just as fast. terrafactor becomes useful when the state is large, when resources are nested in indexed modules whose addresses are easy to get wrong, or when many resources move at once.

To see it at work, follow the [getting started tutorial](../tutorials/getting-started.md). To use it on your own project, see [How to refactor resources without recreating them](../how-to/refactor-resources.md).
