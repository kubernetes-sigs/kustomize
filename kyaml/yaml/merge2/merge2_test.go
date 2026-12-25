// Copyright 2019 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package merge2_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"sigs.k8s.io/kustomize/kyaml/kio/filters"
	"sigs.k8s.io/kustomize/kyaml/yaml"
	. "sigs.k8s.io/kustomize/kyaml/yaml/merge2"
)

var testCases = [][]testCase{scalarTestCases, listTestCases, elementTestCases, mapTestCases}

func TestMerge(t *testing.T) {
	for i := range testCases {
		for j := range testCases[i] {
			tc := testCases[i][j]
			t.Run(tc.description, func(t *testing.T) {
				actual, err := MergeStrings(tc.source, tc.dest, tc.infer, tc.mergeOptions)
				if !assert.NoError(t, err, tc.description) {
					t.FailNow()
				}
				e, err := filters.FormatInput(bytes.NewBufferString(tc.expected))
				if !assert.NoError(t, err) {
					t.FailNow()
				}
				estr := strings.TrimSpace(e.String())
				a, err := filters.FormatInput(bytes.NewBufferString(actual))
				if !assert.NoError(t, err) {
					t.FailNow()
				}
				astr := strings.TrimSpace(a.String())
				if !assert.Equal(t, estr, astr, tc.description) {
					t.FailNow()
				}
			})
		}
	}
}

// A quoted string in the destination must not make an integer from the
// source render as a quoted string (e.g. IntOrString fields such as
// maxUnavailable patched from '6%' to 3).
func TestMergeQuotedStringToInt(t *testing.T) {
	actual, err := MergeStrings(
		"maxUnavailable: 3\n",
		"maxUnavailable: '6%'\n",
		false, yaml.MergeOptions{})
	assert.NoError(t, err)
	assert.Equal(t, "maxUnavailable: 3\n", actual)

	// The reverse keeps the string quoted, and a string replacing a
	// quoted string keeps the destination quoting style.
	actual, err = MergeStrings(
		"maxUnavailable: '6%'\n",
		"maxUnavailable: 3\n",
		false, yaml.MergeOptions{})
	assert.NoError(t, err)
	assert.Equal(t, "maxUnavailable: '6%'\n", actual)

	actual, err = MergeStrings(
		"maxUnavailable: 25%\n",
		"maxUnavailable: '6%'\n",
		false, yaml.MergeOptions{})
	assert.NoError(t, err)
	assert.Equal(t, "maxUnavailable: '25%'\n", actual)
}

type testCase struct {
	description  string
	source       string
	dest         string
	expected     string
	infer        bool
	mergeOptions yaml.MergeOptions
}
