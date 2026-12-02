// Copyright 2026 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package krusty_test

import (
	"testing"

	kusttest_test "sigs.k8s.io/kustomize/api/testutils/kusttest"
)

func TestReplacementsCreateKeepsSourceType(t *testing.T) {
	th := kusttest_test.MakeHarness(t)
	th.WriteK("/app", `
resources:
- resources.yaml
replacements:
- source:
    kind: ConfigMap
    name: local-config
    fieldPath: data.ENV_TEST
  targets:
  - select:
      kind: Pod
    options:
      create: true
    fieldPaths:
    - spec.containers.[name=test].env.[name=TEST].value
`)
	th.WriteF("/app/resources.yaml", `
apiVersion: v1
kind: ConfigMap
metadata:
  name: local-config
  annotations:
    config.kubernetes.io/local-config: "true"
data:
  ENV_TEST: "10"
---
apiVersion: v1
kind: Pod
metadata:
  name: test
spec:
  containers:
  - image: alpine
    name: test
`)
	m := th.Run("/app", th.MakeDefaultOptions())
	th.AssertActualEqualsExpected(m, `
apiVersion: v1
kind: Pod
metadata:
  name: test
spec:
  containers:
  - env:
    - name: TEST
      value: "10"
    image: alpine
    name: test
`)
}
