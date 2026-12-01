---
title: "ReplacementTransformer"
linkTitle: "ReplacementTransformer"
weight: 6
date: 2026-12-01
description: >
  ReplacementTransformer replaces field(s) in N targets with a value taken from a source.
---

See [Transformers]({{< relref "../Transformers" >}}) for common required fields.

* **apiVersion**: builtin
* **kind**: ReplacementTransformer
* **metadata** ([ObjectMeta](https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/object-meta/#ObjectMeta))

  Standard object's metadata.

* **replacements** (\[\][Replacement]({{< relref "../Kustomization%20File/replacements.md" >}}))

  The list of replacements to apply. Each entry defines a `source` (or a literal
  `sourceValue`) and the `targets` whose fields are overwritten with that value.

  This is the same schema used by the top-level `replacements` field of the
  kustomization file; see [replacements]({{< relref "../Kustomization%20File/replacements.md" >}})
  for the full field reference (selectors, `fieldPaths`, `delimiter`/`index`
  options and the field-path format).

  If not specified, ReplacementTransformer leaves the resources unchanged.

### Example

The following `ReplacementTransformer` copies the name of a `Secret` into a
`Job`'s environment variable, exactly like the `replacements` kustomization field:

```yaml
apiVersion: builtin
kind: ReplacementTransformer
metadata:
  name: replacement
replacements:
- source:
    kind: Secret
    name: my-secret
  targets:
  - select:
      name: hello
      kind: Job
    fieldPaths:
    - spec.template.spec.containers.[name=hello].env.[name=SECRET_TOKEN].value
```