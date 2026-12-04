---
title: "GeneratorArgs"
weight: 2
date: 2023-11-15
description: >
  GeneratorArgs contains arguments common to generators.
headless: true
_build:
  list: never
  render: never
  publishResources: false
---

* **name** (string), optional

    Name of the generated resource. A hash suffix will be added to the Name by default.

* **namespace** (string), optional

    Namespace of the generated resource.

* **behavior** (string), optional

    Behavior of generated resource, must be one of:

    * **create**: Create new resource
    * **replace**: Replace existing resource
    * **merge**: Merge with existing resource

* **literals** ([]string), optional

    List of string literal pair sources. Each literal source should be a key and literal value, e.g. `key=value`.

* **files** ([]string), optional

    List of file paths to use in creating a list of key value pairs. A source should be in the form `[{key}=]{path}`. If the `key=` argument is not provided, the key is the path's basename. If the `key=` argument is provided, it becomes the key. The value is the file contents. Each path must identify a file; directories and glob patterns are not supported at build time.

    With the standalone `kustomize` CLI, expand a glob at edit time using `kustomize edit add configmap my-config --from-file='config/*'` (or `kustomize edit add secret` for Secrets). Quote the pattern so Kustomize, not the shell, expands it. The command writes the matched file paths explicitly into `kustomization.yaml`; builds use that list without discovering new files. `kubectl kustomize` and `kubectl apply -k` do not support edit commands; if using only kubectl, list the file paths manually.

* **envs** ([]string), optional

    List of file paths. The contents of each file should be one key=value pair per line. Additionally, npm `.env` and `.ini` files are supported.

* **env** (string), optional

    Env is the singular form of `envs`. This is merged with `env` on edits with `kustomize fix` for consistency with `literals` and `files`.

* **options** ([GeneratorOptions]({{< ref "../kustomization%20file/generatorOptions.md" >}}))

    Options override global [generatorOptions]({{< ref "../kustomization%20file/generatorOptions.md" >}}) field.
