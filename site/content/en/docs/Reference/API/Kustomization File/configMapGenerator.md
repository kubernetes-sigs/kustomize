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

### Directory sources
Use a directory in `files` to discover its content at build time:

```yaml
configMapGenerator:
- name: application-config
  files:
  - config/
```

For example, `config/revision.yml` and `config/settings.yml` become the keys `revision.yml` and `settings.yml`. Subdirectories are not traversed. Files are processed in filename order; duplicate keys produce an error. Adding or removing a file updates the generated contents and the default name hash. Binary files use `binaryData`, just as with individual file sources.

[Tasks section]: /docs/tasks/configmap_generator/
[ConfigMap]: https://kubernetes.io/docs/reference/kubernetes-api/config-and-storage-resources/config-map-v1/
