// Copyright 2019 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package set

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	valtest_test "sigs.k8s.io/kustomize/api/testutils/valtest"
	"sigs.k8s.io/kustomize/api/types"
	"sigs.k8s.io/kustomize/kustomize/v5/commands/edit/fix"
	"sigs.k8s.io/kustomize/kustomize/v5/commands/internal/kustfile"
	testutils_test "sigs.k8s.io/kustomize/kustomize/v5/commands/internal/testutils"
	"sigs.k8s.io/kustomize/kyaml/filesys"
)

func makeKustomization(t *testing.T) *types.Kustomization {
	t.Helper()
	fSys := filesys.MakeFsInMemory()
	testutils_test.WriteTestKustomization(fSys)
	kf, err := kustfile.NewKustomizationFile(fSys)
	if err != nil {
		t.Errorf("unexpected new error %v", err)
	}
	m, err := kf.Read()
	if err != nil {
		t.Errorf("unexpected read error %v", err)
	}
	return m
}

func TestRunSetLabel(t *testing.T) {
	var o setLabelOptions
	o.metadata = map[string]string{"owls": "cute", "otters": "adorable"}

	m := makeKustomization(t)
	err := o.setLabels(m)
	if err != nil {
		t.Errorf("unexpected error: could not write to kustomization file")
	}
	// adding the same test input should work
	err = o.setLabels(m)
	if err != nil {
		t.Errorf("unexpected error: could not write to kustomization file")
	}
	// adding new labels should work
	o.metadata = map[string]string{"new": "label", "owls": "not cute"}
	err = o.setLabels(m)
	if err != nil {
		t.Errorf("unexpected error: could not write to kustomization file")
	}
}

func TestSetLabelNoArgs(t *testing.T) {
	fSys := filesys.MakeFsInMemory()
	v := valtest_test.MakeHappyMapValidator(t)
	cmd := newCmdSetLabel(fSys, v.Validator)
	err := cmd.Execute()
	v.VerifyNoCall()
	if err == nil {
		t.Errorf("expected an error")
	}
	if err.Error() != "must specify label" {
		t.Errorf("incorrect error: %v", err.Error())
	}
}

func TestSetLabelInvalidFormat(t *testing.T) {
	fSys := filesys.MakeFsInMemory()
	v := valtest_test.MakeSadMapValidator(t)
	cmd := newCmdSetLabel(fSys, v.Validator)
	args := []string{"exclamation!:point"}
	err := cmd.RunE(cmd, args)
	v.VerifyCall()
	if err == nil {
		t.Errorf("expected an error")
	}
	if err.Error() != valtest_test.SAD {
		t.Errorf("incorrect error: %v", err.Error())
	}
}

func TestSetLabelNoKey(t *testing.T) {
	fSys := filesys.MakeFsInMemory()
	v := valtest_test.MakeHappyMapValidator(t)
	cmd := newCmdSetLabel(fSys, v.Validator)
	args := []string{":nokey"}
	err := cmd.RunE(cmd, args)
	v.VerifyNoCall()
	if err == nil {
		t.Errorf("expected an error")
	}
	if err.Error() != "invalid label: ':nokey' (need k:v pair where v may be quoted)" {
		t.Errorf("incorrect error: %v", err.Error())
	}
}

func TestSetLabelTooManyColons(t *testing.T) {
	fSys := filesys.MakeFsInMemory()
	testutils_test.WriteTestKustomization(fSys)
	v := valtest_test.MakeHappyMapValidator(t)
	cmd := newCmdSetLabel(fSys, v.Validator)
	args := []string{"key:v1:v2"}
	err := cmd.RunE(cmd, args)
	v.VerifyCall()
	if err != nil {
		t.Errorf("unexpected error: %v", err.Error())
	}
}

func TestSetLabelNoValue(t *testing.T) {
	fSys := filesys.MakeFsInMemory()
	testutils_test.WriteTestKustomization(fSys)
	v := valtest_test.MakeHappyMapValidator(t)
	cmd := newCmdSetLabel(fSys, v.Validator)
	args := []string{"no,value:"}
	err := cmd.RunE(cmd, args)
	v.VerifyCall()
	if err != nil {
		t.Errorf("unexpected error: %v", err.Error())
	}
}

func TestSetLabelMultipleArgs(t *testing.T) {
	fSys := filesys.MakeFsInMemory()
	testutils_test.WriteTestKustomization(fSys)
	v := valtest_test.MakeHappyMapValidator(t)
	cmd := newCmdSetLabel(fSys, v.Validator)
	args := []string{"this:input", "has:spaces"}
	err := cmd.RunE(cmd, args)
	v.VerifyCall()
	if err != nil {
		t.Errorf("unexpected error: %v", err.Error())
	}
}

func TestSetLabelExisting(t *testing.T) {
	fSys := filesys.MakeFsInMemory()
	testutils_test.WriteTestKustomization(fSys)
	v := valtest_test.MakeHappyMapValidator(t)
	cmd := newCmdSetLabel(fSys, v.Validator)
	args := []string{"key:foo"}
	err := cmd.RunE(cmd, args)
	v.VerifyCall()
	if err != nil {
		t.Errorf("unexpected error: %v", err.Error())
	}
	v = valtest_test.MakeHappyMapValidator(t)
	cmd = newCmdSetLabel(fSys, v.Validator)
	err = cmd.RunE(cmd, args)
	v.VerifyCall()
	if err != nil {
		t.Errorf("unexpected error: %v", err.Error())
	}
}

func TestSetLabelIncludeTemplatesWithoutRequiredFlag(t *testing.T) {
	fSys := filesys.MakeFsInMemory()
	v := valtest_test.MakeHappyMapValidator(t)
	cmd := newCmdSetLabel(fSys, v.Validator)
	require.NoError(t, cmd.Flag("include-templates").Value.Set("true"))
	err := cmd.RunE(cmd, []string{"new:label"})
	v.VerifyNoCall()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--without-selector flag must be specified for --include-templates to work")
}

func TestSetLabelWithoutSelector(t *testing.T) {
	tests := []struct {
		name             string
		baseCommonLabels map[string]string
		baseLabels       []types.Label
		options          setLabelOptions
		expectedCommon   map[string]string
		expectedLabels   []types.Label
	}{
		{
			name:       "set empty labels",
			baseLabels: []types.Label{},
			options: setLabelOptions{
				labelsWithoutSelector: true,
				metadata:              map[string]string{"new": "label"},
			},
			expectedLabels: []types.Label{
				{
					Pairs: map[string]string{"new": "label"},
				},
			},
		},
		{
			name:       "set with includeTemplates",
			baseLabels: []types.Label{},
			options: setLabelOptions{
				labelsWithoutSelector: true,
				includeTemplates:      true,
				metadata:              map[string]string{"new": "label"},
			},
			expectedLabels: []types.Label{
				{
					Pairs:            map[string]string{"new": "label"},
					IncludeTemplates: true,
				},
			},
		},
		{
			name: "overwrite existing label without error",
			baseLabels: []types.Label{
				{
					Pairs: map[string]string{"key1": "old-value1"},
				},
			},
			options: setLabelOptions{
				labelsWithoutSelector: true,
				metadata:              map[string]string{"key1": "new-value1", "key2": "value2"},
			},
			expectedLabels: []types.Label{
				{
					Pairs: map[string]string{"key1": "new-value1", "key2": "value2"},
				},
			},
		},
		{
			name: "overwrite matching settings entry and preserve others",
			baseLabels: []types.Label{
				{
					Pairs: map[string]string{"key": "old-value"},
				},
				{
					IncludeTemplates: true,
					Pairs:            map[string]string{"key": "old-value"},
				},
			},
			options: setLabelOptions{
				labelsWithoutSelector: true,
				includeTemplates:      true,
				metadata:              map[string]string{"key": "new-value"},
			},
			expectedLabels: []types.Label{
				{
					Pairs: map[string]string{"key": "old-value"},
				},
				{
					IncludeTemplates: true,
					Pairs:            map[string]string{"key": "new-value"},
				},
			},
		},
		{
			name:             "moves key out of commonLabels when setting without selector",
			baseCommonLabels: map[string]string{"key": "old-value", "other": "keep"},
			options: setLabelOptions{
				labelsWithoutSelector: true,
				metadata:              map[string]string{"key": "new-value"},
			},
			expectedCommon: map[string]string{"other": "keep"},
			expectedLabels: []types.Label{
				{
					Pairs: map[string]string{"key": "new-value"},
				},
			},
		},
		{
			name: "moves key out of labels when setting with selector",
			baseLabels: []types.Label{
				{
					Pairs: map[string]string{"key": "old-value", "owner": "platform"},
				},
			},
			options: setLabelOptions{
				labelsWithoutSelector: false,
				metadata:              map[string]string{"key": "new-value"},
			},
			expectedCommon: map[string]string{"key": "new-value"},
			expectedLabels: []types.Label{
				{
					Pairs: map[string]string{"owner": "platform"},
				},
			},
		},
		{
			name: "drops empty labels entry when last key moves to commonLabels",
			baseLabels: []types.Label{
				{
					Pairs: map[string]string{"key": "old-value"},
				},
			},
			options: setLabelOptions{
				labelsWithoutSelector: false,
				metadata:              map[string]string{"key": "new-value"},
			},
			expectedCommon: map[string]string{"key": "new-value"},
			expectedLabels: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := makeKustomization(t)
			m.CommonLabels = tt.baseCommonLabels
			m.Labels = tt.baseLabels
			require.NoError(t, tt.options.setLabels(m))
			assert.Equal(t, tt.expectedCommon, m.CommonLabels)
			assert.Equal(t, tt.expectedLabels, m.Labels)
		})
	}
}

func TestSetLabelWithoutSelectorCommand(t *testing.T) {
	fSys := filesys.MakeFsInMemory()
	testutils_test.WriteTestKustomization(fSys)
	v := valtest_test.MakeHappyMapValidator(t)
	cmd := newCmdSetLabel(fSys, v.Validator)
	require.NoError(t, cmd.Flag("without-selector").Value.Set("true"))
	require.NoError(t, cmd.Flag("include-templates").Value.Set("true"))
	require.NoError(t, cmd.RunE(cmd, []string{"app:web", "env:prod"}))
	v.VerifyCall()

	kf, err := kustfile.NewKustomizationFile(fSys)
	require.NoError(t, err)
	m, err := kf.Read()
	require.NoError(t, err)
	assert.Equal(t, []types.Label{
		{
			Pairs:            map[string]string{"app": "web", "env": "prod"},
			IncludeTemplates: true,
		},
	}, m.Labels)
}

func TestSetLabelSelectorToggleOrderAndFix(t *testing.T) {
	runSetLabel := func(t *testing.T, fSys filesys.FileSystem, args []string, withoutSelector bool) {
		t.Helper()
		v := valtest_test.MakeHappyMapValidator(t)
		cmd := newCmdSetLabel(fSys, v.Validator)
		if withoutSelector {
			require.NoError(t, cmd.Flag("without-selector").Value.Set("true"))
		}
		require.NoError(t, cmd.RunE(cmd, args))
		v.VerifyCall()
	}

	t.Run("without-selector then default then fix", func(t *testing.T) {
		fSys := filesys.MakeFsInMemory()
		testutils_test.WriteTestKustomization(fSys)

		runSetLabel(t, fSys, []string{"owner:platform"}, true)
		runSetLabel(t, fSys, []string{"environment:dev"}, true)
		runSetLabel(t, fSys, []string{"environment:prod"}, false)

		fixCmd := fix.NewCmdFix(fSys, io.Discard)
		require.NoError(t, fixCmd.RunE(fixCmd, nil))

		kf, err := kustfile.NewKustomizationFile(fSys)
		require.NoError(t, err)
		m, err := kf.Read()
		require.NoError(t, err)
		assert.Nil(t, m.CommonLabels)
		assert.Equal(t, []types.Label{
			{
				Pairs: map[string]string{"owner": "platform"},
			},
			{
				Pairs:            map[string]string{"app": "helloworld", "environment": "prod"},
				IncludeSelectors: true,
			},
		}, m.Labels)
	})

	t.Run("default then without-selector then fix", func(t *testing.T) {
		fSys := filesys.MakeFsInMemory()
		testutils_test.WriteTestKustomization(fSys)

		runSetLabel(t, fSys, []string{"owner:platform"}, true)
		runSetLabel(t, fSys, []string{"environment:prod"}, false)
		runSetLabel(t, fSys, []string{"environment:dev"}, true)

		fixCmd := fix.NewCmdFix(fSys, io.Discard)
		require.NoError(t, fixCmd.RunE(fixCmd, nil))

		kf, err := kustfile.NewKustomizationFile(fSys)
		require.NoError(t, err)
		m, err := kf.Read()
		require.NoError(t, err)
		assert.Nil(t, m.CommonLabels)
		assert.Equal(t, []types.Label{
			{
				Pairs: map[string]string{"owner": "platform", "environment": "dev"},
			},
			{
				Pairs:            map[string]string{"app": "helloworld"},
				IncludeSelectors: true,
			},
		}, m.Labels)
	})

	t.Run("minimal kustomization without-selector then default then fix", func(t *testing.T) {
		fSys := filesys.MakeFsInMemory()
		testutils_test.WriteTestKustomizationWith(fSys, []byte("apiVersion: kustomize.config.k8s.io/v1beta1\nkind: Kustomization\n"))

		runSetLabel(t, fSys, []string{"environment:dev"}, true)
		runSetLabel(t, fSys, []string{"environment:prod"}, false)

		fixCmd := fix.NewCmdFix(fSys, io.Discard)
		require.NoError(t, fixCmd.RunE(fixCmd, nil))

		kf, err := kustfile.NewKustomizationFile(fSys)
		require.NoError(t, err)
		m, err := kf.Read()
		require.NoError(t, err)
		assert.Nil(t, m.CommonLabels)
		assert.Equal(t, []types.Label{
			{
				Pairs:            map[string]string{"environment": "prod"},
				IncludeSelectors: true,
			},
		}, m.Labels)
	})
}

func TestSetLabelRejectsMovingProtectedLabelEntry(t *testing.T) {
	tests := []struct {
		name     string
		kustYAML string
		args     []string
	}{
		{
			name: "rejects moving key from labels entry with custom fields",
			kustYAML: `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
labels:
- pairs:
    app: foo
  fields:
  - path: spec/markers
    kind: Widget
    create: true
`,
			args: []string{"app:bar"},
		},
		{
			name: "rejects moving key from labels entry with includeTemplates",
			kustYAML: `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
labels:
- pairs:
    app: foo
  includeTemplates: true
`,
			args: []string{"app:bar"},
		},
		{
			name: "rejects moving key from labels entry with includeVolumeClaimTemplates",
			kustYAML: `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
labels:
- pairs:
    app: foo
  includeVolumeClaimTemplates: true
`,
			args: []string{"app:bar"},
		},
		{
			name: "rejects before mutating earlier labels entry or commonLabels",
			kustYAML: `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
commonLabels:
  tier: backend
labels:
- pairs:
    owner: platform
- pairs:
    app: foo
  fields:
  - path: spec/markers
    kind: Widget
    create: true
`,
			args: []string{"owner:infra", "app:bar"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fSys := filesys.MakeFsInMemory()
			testutils_test.WriteTestKustomizationWith(fSys, []byte(tt.kustYAML))
			before, err := testutils_test.ReadTestKustomization(fSys)
			require.NoError(t, err)

			v := valtest_test.MakeHappyMapValidator(t)
			cmd := newCmdSetLabel(fSys, v.Validator)
			err = cmd.RunE(cmd, tt.args)
			v.VerifyCall()
			require.Error(t, err)

			after, readErr := testutils_test.ReadTestKustomization(fSys)
			require.NoError(t, readErr)
			assert.Equal(t, string(before), string(after))
		})
	}
}
