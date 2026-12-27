---
title: "ReplacementTransformer"
linkTitle: "ReplacementTransformer"
weight: 6
date: 2026-12-27
description: >
  ReplacementTransformer replaces values in target fields with a value from a source field or a literal value.
---

See [Transformers]({{< relref "../Transformers" >}}) for common required fields.

ReplacementTransformer is the builtin transformer behind the
[replacements]({{< relref "../Kustomization%20File/replacements.md" >}})
field of the kustomization file. It can also be used directly by
referencing a transformer config file from the `transformers` field.
For example, a config file containing:

```yaml
apiVersion: builtin
kind: ReplacementTransformer
metadata:
  name: not-important-here
replacements:
- source:
    kind: Deployment
    fieldPath: metadata.name
  targets:
  - select:
      kind: Service
    fieldPaths:
    - metadata.name
```

* **apiVersion**: builtin
* **kind**: ReplacementTransformer
* **metadata** ([ObjectMeta](https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/object-meta/#ObjectMeta))

  Standard object's metadata.

* **replacements** (\[\][ReplacementField]({{< relref "../Kustomization%20File/replacements.md" >}}))

  The list of replacements to apply. Each entry either specifies a `path`
  to a file containing one or more replacements, or an inline replacement
  with a `source` (or a literal `sourceValue`) and one or more `targets`.
  A `path` cannot be combined with an inline `source` or `targets` in the
  same entry.

  See [replacements]({{< relref "../Kustomization%20File/replacements.md" >}})
  for the full schema of a replacement, including `source`, `sourceValue`,
  `targets`, `select`, `reject`, `fieldPath`, `fieldPaths` and `options`.
