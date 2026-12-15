---
title: "commonLabels"
linkTitle: "commonLabels"
type: docs
weight: 4
description: >
    Add Labels and Selectors to all resources.
---

`apiVersion: kustomize.config.k8s.io/v1beta1`

{{% pageinfo color="warning" %}}
`commonLabels` is deprecated and will not be available in Kustomization
`v1`. Use [`labels`]({{< ref "labels.md" >}}) with `includeSelectors: true`
instead. Kustomize prints a deprecation warning when `commonLabels` is set.
{{% /pageinfo %}}


See the [Tasks section] for examples of how to use `commonLabels`.

### commonLabels
Adds [Labels and Selectors] to resources.

* **commonLabels** (map[string]string)

    Map of labels to add to all resources. Labels will be added to resource selector and template fields where applicable.

### Migrating to labels

`commonLabels` is equivalent to a `labels` entry with `includeSelectors: true`:

```yaml
# Before
commonLabels:
  app: bingo
  owner: alice
```

```yaml
# After
labels:
- pairs:
    app: bingo
    owner: alice
  includeSelectors: true
```

See [Add Selector Labels](/docs/tasks/labels_and_annotations/#add-selector-labels)
for a worked example.


[Tasks section]: /docs/tasks/labels_and_annotations/
[Labels and Selectors]: https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/
