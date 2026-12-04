// Copyright 2026 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package version

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateOutputFormat(t *testing.T) {
	tests := []struct {
		name    string
		output  string
		short   bool
		wantErr string
	}{
		{name: "no output flag", output: ""},
		{name: "yaml", output: "yaml"},
		{name: "json", output: "json"},
		{name: "short without output", short: true},
		{name: "short with output", output: "yaml", short: true, wantErr: "--short and --output are mutually exclusive"},
		{name: "yaml typo", output: "yml", wantErr: "--output must be 'yaml' or 'json'"},
		{name: "unknown format", output: "xml", wantErr: "--output must be 'yaml' or 'json'"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			o := &Options{Output: tc.output, Short: tc.short}
			err := o.Validate(nil)
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestVersionCommandRejectsInvalidOutput(t *testing.T) {
	buf := &bytes.Buffer{}
	cmd := NewCmdVersion(buf)
	cmd.SetArgs([]string{"--output=yml"})

	err := cmd.Execute()

	require.EqualError(t, err, "--output must be 'yaml' or 'json'")
	require.Empty(t, buf.String(), "an invalid --output must not print a version")
}

func TestVersionCommandFormatsOutput(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		buf := &bytes.Buffer{}
		cmd := NewCmdVersion(buf)
		cmd.SetArgs(nil)

		require.NoError(t, cmd.Execute())
		require.NotEmpty(t, buf.String())
	})

	t.Run("json", func(t *testing.T) {
		buf := &bytes.Buffer{}
		cmd := NewCmdVersion(buf)
		cmd.SetArgs([]string{"--output=json"})

		require.NoError(t, cmd.Execute())

		var parsed map[string]any
		require.NoError(t, json.Unmarshal(buf.Bytes(), &parsed), "the json output must be valid json")
		require.NotEmpty(t, parsed)
	})

	t.Run("yaml", func(t *testing.T) {
		buf := &bytes.Buffer{}
		cmd := NewCmdVersion(buf)
		cmd.SetArgs([]string{"--output=yaml"})

		require.NoError(t, cmd.Execute())
		require.NotEmpty(t, buf.String())
	})
}
