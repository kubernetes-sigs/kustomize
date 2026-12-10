// Copyright 2019 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

// Package schema contains libraries for working with the yaml and openapi packages.
package schema

import (
	"slices"
	"strings"

	"sigs.k8s.io/kustomize/kyaml/openapi"
	"sigs.k8s.io/kustomize/kyaml/yaml"
)

// IsAssociative returns true if all elements in the list contain an
// AssociativeSequenceKey as a field.
func IsAssociative(schema *openapi.ResourceSchema, nodes []*yaml.RNode, infer bool) bool {
	if schemaHasMergeStrategy(schema) {
		return true
	}
	// No merge strategy in the schema (or no schema at all): fall back to
	// inference only when explicitly enabled. This covers fields such as
	// StatefulSet spec/volumeClaimTemplates, whose elements are
	// PersistentVolumeClaims identified by metadata.name but which carry
	// no x-kubernetes-patch-strategy in the bundled OpenAPI schema.
	// schemaHasMergeStrategy is nil-safe, so a nil schema simply falls through.
	if !infer {
		return false
	}
	for i := range nodes {
		node := nodes[i]
		if yaml.IsMissingOrNull(node) {
			continue
		}
		if node.IsAssociative() {
			return true
		}
	}
	return false
}

func schemaHasMergeStrategy(schema *openapi.ResourceSchema) bool {
	if schema == nil || schema.Schema == nil {
		return false
	}
	tmp, _ := schema.PatchStrategyAndKey()
	strategies := strings.Split(tmp, ",")
	return slices.Contains(strategies, "merge")
}
