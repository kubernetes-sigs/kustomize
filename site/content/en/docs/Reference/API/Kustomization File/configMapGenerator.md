---
title: "configMapGenerator"
linkTitle: "configMapGenerator"
type: docs
weight: 6
description: >
    Generate ConfigMap objects.
---
`apiVersion: kustomize.config.k8s.io/v1beta1`

See the [Tasks section] for examples of how to use `configMapGenerator`.

### configMapGenerator
ConfigMapGenerator generates [ConfigMap] objects.

---

* **configMapGenerator** ([]ConfigMapArgs)

    List of metadata to generate ConfigMaps.

    _ConfigMapArgs represents metadata and options for ConfigMap generation._

    {{< include "../included/generatorargs.md" >}}

### Adding files from a directory

List individual file paths in `files`. Directories and glob patterns are not supported at build time.

Start with an empty `kustomization.yaml`:

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
```

And a directory containing configuration files:

```text
.
├── kustomization.yaml
└── config
    ├── file0.yml
    └── file1.yml
```

From this directory, use the standalone `kustomize` CLI to expand the glob at edit time:

```shell
kustomize edit add configmap application-config --from-file='config/*'
```

Quote the pattern so Kustomize, not the shell, expands it. The command updates `kustomization.yaml` with explicit file sources:

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
configMapGenerator:
- files:
  - config/file0.yml
  - config/file1.yml
  name: application-config
```

`kubectl kustomize` and `kubectl apply -k` do not support edit commands. If using only kubectl, write the explicit file list above manually.

The generated keys are `file0.yml` and `file1.yml`. Builds use only the declared files: adding files to the directory does not include them automatically, and removing a declared file causes a build error. Update the file list when the directory contents change.

[Tasks section]: /docs/tasks/configmap_generator/
[ConfigMap]: https://kubernetes.io/docs/reference/kubernetes-api/config-and-storage-resources/config-map-v1/
