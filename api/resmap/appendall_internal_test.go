// Copyright 2026 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package resmap

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"sigs.k8s.io/kustomize/api/provider"
	"sigs.k8s.io/kustomize/api/resource"
	"sigs.k8s.io/kustomize/kyaml/resid"
)

// appendAllReference is appendAll without the id index: one Append, and so
// one scan of the receiver, per resource. The tests use it as the oracle.
func (m *resWrangler) appendAllReference(list []*resource.Resource) error {
	for _, res := range list {
		if err := m.Append(res); err != nil {
			return err
		}
	}
	return nil
}

//nolint:gochecknoglobals
var diffRF = provider.NewDefaultDepProvider().GetResourceFactory()

type gvkT struct{ apiVersion, kind string }

//nolint:gochecknoglobals
var diffGvks = []gvkT{
	{"v1", "ConfigMap"},                             // namespaced, empty group
	{"v1", "Namespace"},                             // cluster scoped, empty group
	{"apps/v1", "Deployment"},                       // namespaced
	{"apps/v1beta1", "Deployment"},                  // same GK, other version
	{"rbac.authorization.k8s.io/v1", "ClusterRole"}, // cluster scoped
	{"rbac.authorization.k8s.io/v1", "Role"},        // namespaced
	{"example.com/v1", "Widget"},                    // unknown to openapi
	{"other.example.com/v1", "Widget"},              // same version and kind, other group
	{"apiextensions.k8s.io/v1", "CustomResourceDefinition"},
	{"", "ConfigMap"}, // no apiVersion at all
	{"v1", ""},        // no kind
}

//nolint:gochecknoglobals
var (
	diffNamespaces = []string{"", "default", "ns1", "ns2"}
	diffNames      = []string{"a", "b", ""}
)

func mkRes(tb testing.TB, g gvkT, ns, name string) *resource.Resource {
	tb.Helper()
	meta := map[string]interface{}{}
	if name != "" {
		meta["name"] = name
	}
	if ns != "" {
		meta["namespace"] = ns
	}
	m := map[string]interface{}{"metadata": meta}
	if g.apiVersion != "" {
		m["apiVersion"] = g.apiVersion
	}
	if g.kind != "" {
		m["kind"] = g.kind
	}
	r, err := diffRF.FromMap(m)
	if err != nil {
		tb.Fatalf("FromMap: %v", err)
	}
	return r
}

// mkConfigMaps returns n ConfigMaps named cm-<first> to cm-<first+n-1>.
func mkConfigMaps(tb testing.TB, first, n int) []*resource.Resource {
	tb.Helper()
	out := make([]*resource.Resource, n)
	for i := range out {
		out[i] = mkRes(tb, gvkT{"v1", "ConfigMap"}, "", fmt.Sprintf("cm-%d", first+i))
	}
	return out
}

func randRes(t *testing.T, rnd *rand.Rand) *resource.Resource {
	t.Helper()
	if rnd.Intn(25) == 0 {
		// An empty resource. Its id is empty, so two of them collide.
		r, err := diffRF.FromMap(map[string]interface{}{})
		if err != nil {
			t.Fatalf("FromMap: %v", err)
		}
		return r
	}
	return mkRes(t,
		diffGvks[rnd.Intn(len(diffGvks))],
		diffNamespaces[rnd.Intn(len(diffNamespaces))],
		diffNames[rnd.Intn(len(diffNames))])
}

func errStr(err error) string {
	if err == nil {
		return "<nil>"
	}
	return err.Error()
}

// TestAppendAllMatchesReference drives appendAllReference and appendAll with
// the same random inputs, including pre-existing duplicates in the receiver,
// repeated pointers, pointers shared with the receiver, and an incoming list
// that aliases the receiver's slice or the array behind it.
func TestAppendAllMatchesReference(t *testing.T) {
	rnd := rand.New(rand.NewSource(1)) //nolint:gosec // fixed seed, reproducible inputs
	const iterations = 20000
	errs, oks, aliasedAppends := 0, 0, 0
	for it := 0; it < iterations; it++ {
		// existing is built with the unchecked append, so the receiver may
		// already hold duplicate ids, as it can after in-place mutation.
		var existing []*resource.Resource
		for i, n := 0, rnd.Intn(8); i < n; i++ {
			existing = append(existing, randRes(t, rnd))
		}
		var incoming []*resource.Resource
		for i, n := 0, rnd.Intn(8); i < n; i++ {
			switch c := rnd.Intn(10); {
			case c == 0 && len(incoming) > 0: // same pointer twice
				incoming = append(incoming, incoming[rnd.Intn(len(incoming))])
			case c == 1 && len(existing) > 0: // pointer already held
				incoming = append(incoming, existing[rnd.Intn(len(existing))])
			default:
				incoming = append(incoming, randRes(t, rnd))
			}
		}

		refM := &resWrangler{rList: slices.Clone(existing)}
		gotM := &resWrangler{rList: slices.Clone(existing)}
		refList, gotList := incoming, incoming
		aliasesArray := false
		switch rnd.Intn(10) {
		case 0: // incoming is the receiver's slice
			refList, gotList = refM.rList, gotM.rList
		case 1: // incoming follows the receiver's slice in the same array
			aliasesArray = true
			skip := rnd.Intn(2)
			if skip > len(incoming) {
				skip = 0
			}
			// Without spare capacity the receiver moves to a new array on
			// the first append. With it, appendAll writes the slots it reads.
			spare := rnd.Intn(2) == 0
			split := func() (*resWrangler, []*resource.Resource) {
				array := slices.Concat(existing, incoming)
				held := array[:len(existing):len(existing)]
				if spare {
					held = array[:len(existing)]
				}
				return &resWrangler{rList: held}, array[len(existing)+skip:]
			}
			refM, refList = split()
			gotM, gotList = split()
		}

		refErr := refM.appendAllReference(refList)
		gotErr := gotM.appendAll(gotList)
		if errStr(refErr) != errStr(gotErr) {
			t.Fatalf("iteration %d: error differs\n reference: %s\n got: %s",
				it, errStr(refErr), errStr(gotErr))
		}
		if !slices.Equal(refM.rList, gotM.rList) {
			t.Fatalf("iteration %d: resulting lists differ (reference %d, got %d)",
				it, len(refM.rList), len(gotM.rList))
		}
		if refErr != nil {
			errs++
		} else {
			oks++
			if aliasesArray && len(gotList) >= minAppendsForIdIndex {
				aliasedAppends++
			}
		}
	}
	t.Logf("%d iterations: %d errors, %d successes, %d indexed appends from the receiver's array",
		iterations, errs, oks, aliasedAppends)
	if errs == 0 || oks == 0 || aliasedAppends == 0 {
		t.Fatalf("fuzz did not exercise every outcome")
	}
}

// TestIdKeyMatchesEquals checks makeIdKey equality against ResId.Equals for
// every pair in the cross product of the fixture gvks, namespaces and names.
func TestIdKeyMatchesEquals(t *testing.T) {
	ids := make([]resid.ResId, 0, len(diffGvks)*len(diffNamespaces)*len(diffNames))
	for _, g := range diffGvks {
		for _, ns := range diffNamespaces {
			for _, n := range diffNames {
				ids = append(ids, mkRes(t, g, ns, n).CurId())
			}
		}
	}
	equalPairs := 0
	for _, a := range ids {
		for _, b := range ids {
			eq := a.Equals(b)
			keyEq := makeIdKey(a) == makeIdKey(b)
			if eq != keyEq {
				t.Errorf("Equals=%v keyEq=%v for %#v vs %#v", eq, keyEq, a, b)
			}
			if eq {
				equalPairs++
			}
		}
	}
	t.Logf("%d ids, %d equal pairs (of which %d are identity)",
		len(ids), equalPairs, len(ids))
}

// TestAppendAllEmptyListDegenerateReceiver checks that, with nothing to
// append, appendAll does not look at the resources already held, however many
// there are.
func TestAppendAllEmptyListDegenerateReceiver(t *testing.T) {
	for name, held := range map[string]*resource.Resource{
		"zero-value Resource": {},
		"nil Resource":        nil,
	} {
		t.Run(name, func(t *testing.T) {
			before := slices.Repeat([]*resource.Resource{held}, 2*minAppendsForIdIndex)
			m := &resWrangler{rList: slices.Clone(before)}
			if err := m.appendAll(nil); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(m.rList, before) {
				t.Fatalf("receiver was changed")
			}
		})
	}
}

// TestNewResMapFromResourceSlice checks that the bulk constructor keeps the order of
// its input and rejects a duplicate id, including one that differs only by an
// empty versus "default" namespace.
func TestNewResMapFromResourceSlice(t *testing.T) {
	list := mkConfigMaps(t, 0, 10)
	m, err := newResMapFromResourceSlice(list)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.Equal(m.Resources(), list) {
		t.Fatalf("resources are not the input, in order")
	}

	dup := append(slices.Clone(list), mkRes(t, gvkT{"v1", "ConfigMap"}, "default", "cm-3"))
	m, err = newResMapFromResourceSlice(dup)
	const want = "may not add resource with an already registered id: " +
		"ConfigMap.v1.[noGrp]/cm-3.default"
	if errStr(err) != want {
		t.Fatalf("expected %q, got %q", want, errStr(err))
	}
	if m != nil {
		t.Fatalf("expected a nil ResMap on error")
	}
}

func BenchmarkNewResMapFromResourceSlice(b *testing.B) {
	list := mkConfigMaps(b, 0, 1000)
	for i := 0; i < b.N; i++ {
		if _, err := newResMapFromResourceSlice(list); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAppendAll(b *testing.B) {
	for _, tc := range []struct{ held, incoming int }{
		{0, 1000}, {1000, 0}, {1000, 1}, {1000, 2}, {1000, 3}, {1000, 4}, {1000, 8}, {1000, 1000},
	} {
		held, incoming := mkConfigMaps(b, 0, tc.held), mkConfigMaps(b, tc.held, tc.incoming)
		for _, impl := range []string{"reference", "indexed"} {
			b.Run(fmt.Sprintf("held=%d/incoming=%d/%s", tc.held, tc.incoming, impl), func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					m := &resWrangler{rList: slices.Clone(held)}
					var err error
					if impl == "reference" {
						err = m.appendAllReference(incoming)
					} else {
						err = m.appendAll(incoming)
					}
					if err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
