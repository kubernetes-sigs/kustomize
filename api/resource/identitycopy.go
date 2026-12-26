// Copyright 2026 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package resource

import (
	"fmt"
	"slices"
	"strings"

	"sigs.k8s.io/kustomize/kyaml/resid"
	"sigs.k8s.io/kustomize/kyaml/yaml"
)

// IdentityCopy records that a replacement copied the name or namespace of
// another resource into a field, so that the field can follow later changes.
type IdentityCopy struct {
	// Source is the id the source had when it was copied.
	Source resid.ResId
	// IsNamespace is true if the namespace was copied, rather than the name.
	IsNamespace bool
	// Value is what was copied.
	Value string
	// Path is the field written to.
	Path []string
	// Delimiter and Index give the part of the field that was written,
	// if Delimiter isn't empty.
	Delimiter string
	Index     int
}

// AddIdentityCopy records a copy into one of this resource's fields.
func (r *Resource) AddIdentityCopy(c IdentityCopy) {
	r.identityCopies = append(r.identityCopies, c)
}

// RefreshIdentityCopies updates the fields recorded with AddIdentityCopy. It
// leaves alone fields that no longer hold the copied value, e.g. because a patch
// changed them, and copies for which findSource returns nil.
func (r *Resource) RefreshIdentityCopies(findSource func(IdentityCopy) *Resource) error {
	for i := range r.identityCopies {
		c := &r.identityCopies[i]
		source := findSource(*c)
		if source == nil {
			continue
		}
		current := source.GetName()
		if c.IsNamespace {
			current = source.GetNamespace()
		}
		if current == c.Value {
			continue
		}
		field, err := r.Pipe(yaml.Lookup(c.Path...))
		if err != nil {
			return fmt.Errorf("looking up replaced field %v: %w", c.Path, err)
		}
		if field == nil || field.YNode().Kind != yaml.ScalarNode {
			continue
		}
		parts := []string{field.YNode().Value}
		if c.Delimiter != "" {
			parts = strings.Split(field.YNode().Value, c.Delimiter)
		}
		if c.Index >= len(parts) || parts[c.Index] != c.Value {
			continue
		}
		parts[c.Index] = current
		field.YNode().Value = strings.Join(parts, c.Delimiter)
		c.Value = current
	}
	return nil
}

func (r *Resource) copyIdentityCopies(other *Resource) {
	r.identityCopies = append(r.identityCopies, slices.Clone(other.identityCopies)...)
}
